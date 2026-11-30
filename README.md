# product-scrapper

Scrapes Amazon product pages (title, price, image) through rotating free proxies and shows them in a web UI.

![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![PHP](https://img.shields.io/badge/PHP-8.6-777BB4?logo=php&logoColor=white)
![Laravel](https://img.shields.io/badge/Laravel-13-FF2D20?logo=laravel&logoColor=white)
![Next.js](https://img.shields.io/badge/Next.js-16-000000?logo=nextdotjs&logoColor=white)
![MySQL](https://img.shields.io/badge/MySQL-8.4-4479A1?logo=mysql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)

| Service | Stack | Port | Role |
|---|---|---|---|
| `proxy-scraper` | Go | 8080 | Keeps a pool of free proxies from ProxyScrape, hands them out round-robin, puts failed ones on cooldown |
| `backend` | Laravel 13, PHP 8.6, MySQL | 8000 | Scrapes product pages via proxies, stores products, serves `GET /api/products` |
| `frontend` | Next.js 16, React 19 | 3000 | Product list, auto-refreshes every 30 seconds |

## Architecture

![Architecture](docs/architecture.svg)

Responsibilities are split on purpose: **Go owns proxy health** (rotation, cooldown, refresh), **Laravel owns scraping and storage**, **Next.js only reads**. Laravel never tracks proxy state.

## How a scrape works

![How a scrape works](docs/scrape-sequence.svg)

Each attempt:

![Each attempt](docs/attempt-flow.svg)

## Proxy rotation

![Round robin](docs/round-robin.svg)

The Go pool keeps proxies in a list and a cursor that walks it in a circle, skipping proxies in cooldown:

```math
c_{t+1} = (c_t + 1) \bmod n
```

```math
\text{available}(p, t) \iff t \ge \text{cooldownUntil}(p), \qquad \text{cooldownUntil}(p) = t_{\text{report}} + 5\,\text{min}
```

| Operation | Complexity | Why |
|---|---|---|
| `acquire` | $O(1)$ typical, $O(n)$ worst | walks past proxies in cooldown, at most one full circle |
| `report` | $O(1)$ | map lookup by proxy ID |
| `refresh` | $O(n)$ | rebuilds the list, **keeps cooldown state** of proxies that are still listed, resets the cursor to 0 |

If every proxy is in cooldown, one full circle finds nothing and `acquire` returns **HTTP 503**.

Proxy lifecycle:

![Proxy lifecycle](docs/proxy-lifecycle.svg)

The pool is filled from ProxyScrape every minute: up to $500 \times 5 = 2500$ entries, filtered to alive HTTP proxies with SSL support and a public IP.

## Why retries matter

![Retry probability](docs/retry-probability.svg)

If a single free proxy works with probability $p$, the chance that at least one of $k$ attempts succeeds is:

```math
P_{\text{success}}(k) = 1 - (1 - p)^k
```

| $p$ | $k = 3$ | $k = 5$ | $k = 10$ |
|---|---|---|---|
| 0.1 | 27% | 41% | 65% |
| 0.2 | 49% | 67% | 89% |
| 0.3 | 66% | 83% | 97% |

In this app an attempt succeeds when the proxy connects, Amazon returns HTTP 200 without a CAPTCHA. Connection errors, non-200 responses and CAPTCHAs all move on to the next proxy, so they all count against $p$. A page that loads but has no price ends the scrape without a retry and is not covered by the formula.

The values of $p$ are **not measured**: they show how the attempt limit changes the outcome. Each attempt uses a different proxy, which is why attempts are treated as roughly independent. `SCRAPING_MAX_ATTEMPTS` defaults to 3.

## Data model

```mermaid
erDiagram
    PRODUCTS {
        bigint id PK
        varchar source_url "https://www.amazon.com/dp/ASIN"
        char source_hash UK "SHA-256 of canonical URL"
        varchar title
        decimal price "DECIMAL(12,2), USD"
        varchar image_url "nullable"
        timestamp created_at
        timestamp updated_at
    }
```

```math
\mathrm{source\_hash} = \operatorname{SHA256}(\mathrm{source\_url})
```

Product links are first reduced to `https://www.amazon.com/dp/<ASIN>`, so different links to the same product share one hash. Scraping it again hits the unique index, so `upsert` updates the row instead of creating a duplicate. Prices are stored as `DECIMAL`, never as floats.

## Run with Docker

```bash
cp backend/.env.example backend/.env
docker compose run --rm --no-deps backend php artisan key:generate --show
# paste the printed key into APP_KEY in backend/.env

docker compose up -d --build
```

Open http://localhost:3000/products. Migrations run automatically when the backend starts.

## Scrape products

Pass one or more Amazon product URLs (`https://www.amazon.com/.../dp/<ASIN>`):

```bash
docker compose exec backend php artisan products:scrape \
  "https://www.amazon.com/dp/B08WTMH87Z" \
  "https://www.amazon.com/dp/B0DSC8JF59"
```

```text
[01/15]  http://47.89.184.18:3128        Connection failed
[02/15]  http://130.110.103.245:3128     Unexpected HTTP status
[03/15]  http://109.111.179.214:10808    Successfully parsed
#1 Nike Men's Park Short Sleeve T Shirt — 22.55
```

## API

```http
GET http://localhost:8000/api/products
```

```json
{
  "data": [
    {
      "id": 1,
      "title": "Nike Men's Park Short Sleeve T Shirt",
      "price": "22.55",
      "image_url": "https://m.media-amazon.com/images/I/61Z2+gP-wML._AC_SL1500_.jpg",
      "created_at": "2026-11-29T12:59:19Z"
    }
  ]
}
```

## Configuration

`backend/.env`:

| Variable | Default | Description |
|---|---|---|
| `PROXY_SERVICE_URL` | `http://localhost:8080` | Go proxy service URL (`http://proxy:8080` in Docker) |
| `PROXY_SERVICE_TIMEOUT` | `2` | Proxy service request timeout, seconds |
| `SCRAPING_CONNECT_TIMEOUT` | `5` | Connection timeout per attempt, seconds |
| `SCRAPING_TIMEOUT` | `15` | Request timeout per attempt, seconds |
| `SCRAPING_MAX_ATTEMPTS` | `3` | Attempts per product, each with a new proxy |

The frontend reads the API URL from `NEXT_PUBLIC_API_URL` (default `http://localhost:8000`). It is baked in at build time.

## Run without Docker

Requires Go 1.27, PHP 8.6, Composer, Node.js 24 and MySQL.

```bash
# 1. Proxy service
cd proxy-scraper
API_LIST_URI="https://api.proxyscrape.com/v4/free-proxy-list/get?request=display_proxies&proxy_format=protocolipport&format=json" \
  go run ./cmd/server

# 2. Backend (set DB_* in .env)
cd backend
composer install
cp .env.example .env && php artisan key:generate
php artisan migrate
php artisan serve

# 3. Frontend
cd frontend
npm install
npm run dev
```

## Limitations

- Free proxies are unreliable: many attempts fail with connection errors, and Amazon often answers them with a CAPTCHA or an empty HTTP 202.
- Amazon localizes pages by proxy country. Prices are requested in USD via the `i18n-prefs=USD` cookie. Products that don't ship to the proxy's country have no price and fail to parse.
- Only single product pages are supported. Amazon search and catalog pages are protected by a bot challenge.
