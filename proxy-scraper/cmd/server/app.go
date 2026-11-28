package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/k8io/proxy-scraper/internal/config"
	"github.com/k8io/proxy-scraper/internal/provider"
	"github.com/k8io/proxy-scraper/internal/proxy"
	httptransport "github.com/k8io/proxy-scraper/internal/transport/http"
)

// run builds all parts of the app, starts the background refresh
// and waits until the HTTP server stops
func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	client := &http.Client{
		Timeout: cfg.ProviderHTTPTimeout,
	}
	defer client.CloseIdleConnections()

	source := provider.NewProxyScrape(client, cfg.ProxyListURI)
	pool := proxy.NewPool(cfg.ProxyCooldown)
	service := proxy.NewService(pool, source, cfg.ProviderFetchTimeout)

	if err := service.Refresh(ctx); err != nil {
		return fmt.Errorf("initialize proxy pool: %w", err)
	}

	workerDone := make(chan struct{})

	go func() {
		defer close(workerDone)
		service.Run(ctx, cfg.ProxyRefreshInterval)
	}()

	defer func() {
		cancel()
		<-workerDone
	}()

	handler := httptransport.NewHandler(pool)
	router := httptransport.NewRouter(handler)
	server := newServer(cfg.AppPort, router)

	return runServer(ctx, server)
}
