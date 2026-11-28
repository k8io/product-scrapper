package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

func newServer(port int, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func runServer(ctx context.Context, srv *http.Server) error {
	// Buffered, so the goroutine can always send and exit
	serverErr := make(chan error, 1)

	go func() {
		slog.Info("starting HTTP server", "addr", srv.Addr)

		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server: %w", err)
		}

		return nil

	case <-ctx.Done():
		return shutdownServer(srv)
	}
}

func shutdownServer(srv *http.Server) error {
	slog.Info("shutting down HTTP server")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		return errors.Join(
			fmt.Errorf("server shutdown: %w", err),
			srv.Close(),
		)
	}

	slog.Info("HTTP server stopped")

	return nil
}
