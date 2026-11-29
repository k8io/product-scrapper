<?php

namespace App\Services\Scraping;

use App\DTOs\ProductData;
use App\DTOs\ProxyData;
use App\Services\Proxy\ProxyClient;
use Exception;
use GuzzleHttp\Client;
use GuzzleHttp\Exception\NetworkException;
use GuzzleHttp\Exception\ResponseTransferException;
use Illuminate\Container\Attributes\Config;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Str;
use Psr\Http\Message\RequestInterface;
use Psr\Http\Message\ResponseInterface;
use Psr\Http\Message\UriInterface;
use RuntimeException;

class ProductScraper
{
    public function __construct(
        private readonly Client $client,
        private readonly ProxyClient $proxyClient,
        private readonly UserAgentRotator $userAgents,
        private readonly ProductParser $parser,

        #[Config('scraping.connect_timeout')] private readonly int $connectTimeout,
        #[Config('scraping.timeout')] private readonly int $timeout,
        #[Config('scraping.max_attempts')] private readonly int $maxAttempts,
    ) {}

    public function scrape(string $url): ProductData
    {
        for ($attempt = 1; $attempt <= $this->maxAttempts; $attempt++) {
            $proxy = $this->proxyClient->acquire();

            try {
                $response = $this->client->get($url, [
                    'proxy' => $proxy->url,
                    'connect_timeout' => $this->connectTimeout,
                    'timeout' => $this->timeout,
                    'http_errors' => false,
                    'headers' => [
                        'User-Agent' => $this->userAgents->random(),
                        'Accept-Language' => 'en-US,en;q=0.9',
                        'Cookie' => 'i18n-prefs=USD',
                    ],
                    'allow_redirects' => [
                        'on_redirect' => function (RequestInterface $request, ResponseInterface $response, UriInterface $uri) use ($url) {
                            if (! $this->isSameSite($uri->getHost(), parse_url($url, PHP_URL_HOST))) {
                                throw new RuntimeException("Redirect to another site is not allowed: {$uri->getHost()}.");
                            }
                        },
                    ],
                ]);
            } catch (NetworkException|ResponseTransferException $exception) {
                $this->reportFailedProxy($proxy, $exception);

                continue;
            }

            if ($response->getStatusCode() !== 200) {
                throw new RuntimeException("Product page responded with HTTP {$response->getStatusCode()}.");
            }

            $html = (string) $response->getBody();

            if (str_contains($html, 'validateCaptcha')) {
                throw new RuntimeException('Amazon returned a CAPTCHA page for this proxy.');
            }

            return $this->parser->parse($html);
        }

        throw new RuntimeException("Failed to fetch the product page after {$this->maxAttempts} attempts.");
    }

    private function reportFailedProxy(ProxyData $proxy, Exception $exception): void
    {
        Log::warning('Proxy request failed.', [
            'proxy_id' => $proxy->id,
            'error' => $exception->getMessage(),
        ]);

        try {
            $this->proxyClient->report($proxy->id, 'connection_error');
        } catch (Exception $reportException) {
            Log::error('Failed to report proxy failure.', [
                'proxy_id' => $proxy->id,
                'error' => $reportException->getMessage(),
            ]);
        }
    }

    private function isSameSite(string $host, string $originalHost): bool
    {
        return Str::chopStart(strtolower($host), 'www.') === Str::chopStart(strtolower($originalHost), 'www.');
    }
}
