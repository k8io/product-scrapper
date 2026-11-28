package proxy

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type Source interface {
	Fetch(ctx context.Context) ([]string, error)
}

type Service struct {
	pool         *Pool
	source       Source
	fetchTimeout time.Duration
}

func NewService(pool *Pool, source Source, fetchTimeout time.Duration) *Service {
	return &Service{
		pool:         pool,
		source:       source,
		fetchTimeout: fetchTimeout,
	}
}

func (s *Service) Refresh(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, s.fetchTimeout)
	defer cancel()

	addresses, err := s.source.Fetch(ctx)
	if err != nil {
		return fmt.Errorf("fetch proxies: %w", err)
	}

	// Do not use the result if we are shutting down or the time limit has passed
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := s.pool.Replace(addresses); err != nil {
		return fmt.Errorf("replace proxy pool: %w", err)
	}

	slog.Info("proxy pool refreshed",
		"count", s.pool.Size(),
	)

	return nil
}

// Run refreshes the pool every interval until ctx is cancelled. If a
// refresh fails, it is logged and tried again on the next tick
func (s *Service) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			if err := s.Refresh(ctx); err != nil {
				if ctx.Err() != nil {
					return
				}

				slog.Error("proxy refresh failed", "error", err)
			}
		}
	}
}
