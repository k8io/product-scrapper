// Package config reads the service settings from environment variables.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort              int
	ProxyListURI         string
	ProxyCooldown        time.Duration
	ProxyRefreshInterval time.Duration
	ProviderHTTPTimeout  time.Duration
	ProviderFetchTimeout time.Duration
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	cfg := Config{
		ProxyListURI: os.Getenv("API_LIST_URI"),
	}

	var err error

	cfg.AppPort, err = getEnvInt("APP_PORT", 8080)
	if err != nil {
		return Config{}, err
	}

	cfg.ProxyCooldown, err = getEnvDuration("PROXY_COOLDOWN", 5*time.Minute)
	if err != nil {
		return Config{}, err
	}

	cfg.ProxyRefreshInterval, err = getEnvDuration("PROXY_REFRESH_INTERVAL", time.Minute)
	if err != nil {
		return Config{}, err
	}

	cfg.ProviderHTTPTimeout, err = getEnvDuration("PROVIDER_HTTP_TIMEOUT", 15*time.Second)
	if err != nil {
		return Config{}, err
	}

	cfg.ProviderFetchTimeout, err = getEnvDuration("PROVIDER_FETCH_TIMEOUT", time.Minute)
	if err != nil {
		return Config{}, err
	}

	if cfg.AppPort < 1 || cfg.AppPort > 65535 {
		return Config{}, errors.New("invalid APP_PORT")
	}

	// The provider URL is required and must use https.
	endpoint, err := url.Parse(cfg.ProxyListURI)
	if err != nil || endpoint.Hostname() == "" || endpoint.Scheme != "https" {
		return Config{}, errors.New("API_LIST_URI must be a valid HTTPS URL")
	}

	return cfg, nil
}

func getEnvInt(key string, def int) (int, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return def, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}

	return value, nil
}

func getEnvDuration(key string, def time.Duration) (time.Duration, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return def, nil
	}

	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}

	if value <= 0 {
		return 0, fmt.Errorf("%s must be positive", key)
	}

	return value, nil
}
