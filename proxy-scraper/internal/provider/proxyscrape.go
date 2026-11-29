package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

const (
	maxResponseSize = 8 << 20
	pageSize        = 500
	maxPages        = 5
)

type ProxyScrape struct {
	client *http.Client
	url    string
}

type proxyScrapeResponse struct {
	Limit    int                `json:"limit"`
	Skip     int                `json:"skip"`
	NextPage bool               `json:"nextpage"`
	Proxies  []proxyScrapeEntry `json:"proxies"`
}

type proxyScrapeEntry struct {
	Alive    bool   `json:"alive"`
	Protocol string `json:"protocol"`
	IP       string `json:"ip"`
	Port     int    `json:"port"`
	SSL      bool   `json:"ssl"`
}

func NewProxyScrape(client *http.Client, url string) *ProxyScrape {
	return &ProxyScrape{
		client: client,
		url:    url,
	}
}

// Fetch reads the provider pages one by one and returns checked proxy
// URLs without duplicates. If a page fails, it returns an error and no
// proxies. If the page limit is reached, it returns the proxies found so far
func (p *ProxyScrape) Fetch(ctx context.Context) ([]string, error) {
	var addresses []string

	seen := make(map[string]struct{})
	skip := 0

	for page := 0; page < maxPages; page++ {
		result, err := p.fetchPage(ctx, skip)
		if err != nil {
			return nil, err
		}

		for _, item := range result.Proxies {
			address, ok := parseProxy(item)
			if !ok {
				continue
			}

			if _, exists := seen[address]; exists {
				continue
			}

			seen[address] = struct{}{}
			addresses = append(addresses, address)
		}

		if !result.NextPage {
			return addresses, nil
		}

		// Stop if the pages look wrong, so we do not loop or skip pages
		if result.Limit <= 0 || result.Skip != skip || len(result.Proxies) == 0 {
			return nil, fmt.Errorf("invalid provider pagination")
		}

		skip += result.Limit
	}

	slog.Warn("provider page limit reached, using partial proxy list",
		"max_pages", maxPages,
		"count", len(addresses),
	)

	return addresses, nil
}

func (p *ProxyScrape) fetchPage(ctx context.Context, skip int) (proxyScrapeResponse, error) {
	var result proxyScrapeResponse

	endpoint, err := url.Parse(p.url)
	if err != nil {
		return result, fmt.Errorf("parse provider URL: %w", err)
	}

	query := endpoint.Query()
	query.Set("skip", strconv.Itoa(skip))
	query.Set("limit", strconv.Itoa(pageSize))
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return result, fmt.Errorf("create provider request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return result, fmt.Errorf("execute provider request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("provider returned HTTP %d", resp.StatusCode)
	}

	// Read one extra byte to know if the body is bigger than the limit
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil {
		return result, fmt.Errorf("read provider response: %w", err)
	}

	if len(body) > maxResponseSize {
		return result, fmt.Errorf("provider response exceeds size limit")
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return result, fmt.Errorf("decode provider response: %w", err)
	}

	if result.Proxies == nil {
		return result, fmt.Errorf("provider response is missing proxies")
	}

	return result, nil
}

// parseProxy turns a provider entry into a proxy URL. It keeps only
// working HTTP proxies that support SSL (needed for HTTPS sites) and
// have a public IP address
func parseProxy(item proxyScrapeEntry) (string, bool) {
	if !item.Alive || !item.SSL {
		return "", false
	}

	if !strings.EqualFold(item.Protocol, "http") {
		return "", false
	}

	if item.Port < 1 || item.Port > 65535 {
		return "", false
	}

	ip, err := netip.ParseAddr(item.IP)
	if err != nil {
		return "", false
	}

	// Turn IPv6 forms like ::ffff:1.2.3.4 into plain IPv4, so the checks
	// and duplicate detection work
	ip = ip.Unmap()
	if !isAllowedIP(ip) {
		return "", false
	}

	address := netip.AddrPortFrom(ip, uint16(item.Port))

	return "http://" + address.String(), true
}

func isAllowedIP(ip netip.Addr) bool {
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" {
		return false
	}

	return true
}
