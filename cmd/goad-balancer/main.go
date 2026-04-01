package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/suiren/goad-balancer/internal/backend"
	"github.com/suiren/goad-balancer/internal/balancer"
	"github.com/suiren/goad-balancer/internal/config"
	"github.com/suiren/goad-balancer/internal/health"
	"github.com/suiren/goad-balancer/internal/pool"
	"github.com/suiren/goad-balancer/internal/proxy"
	"github.com/suiren/goad-balancer/internal/server"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(),
		syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, logger); err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("fatal", slog.Any("error", err))
		os.Exit(1)
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := config.Parse()
	if err != nil {
		return fmt.Errorf("config parse: %w", err)
	}

	sp := pool.New()

	onProxyError := func(b *backend.Backend, err error) {
		b.RecordFailure()
		if b.ConsecutiveFails() >= cfg.HealthCheck.FailThreshold && b.IsAlive() {
			b.SetAlive(false)
			logger.Warn("backend marked down by passive health check",
				slog.String("backend", b.URL().Host),
			)
		}
	}

	for _, entry := range cfg.Backends {
		b, err := backend.New(entry.URL, entry.Weight)
		if err != nil {
			return fmt.Errorf("backend %s init: %w", entry.URL, err)
		}
		proxy.SetupBackendProxy(b, logger, onProxyError)
		sp.AddBackend(b)
	}

	var bal balancer.Balancer
	switch cfg.Algorithm {
	case config.RoundRobin:
		bal = balancer.NewRoundRobin(sp)
	case config.WeightedRoundRobin:
		bal = balancer.NewWeightedRoundRobin(sp)
	case config.LeastConnections:
		bal = balancer.NewLeastConnections(sp)
	default:
		return fmt.Errorf("unsupported algorithm: %s", cfg.Algorithm)
	}

	handler := server.NewHandler(bal, logger)
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           handler,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	checker := health.New(
		sp, logger,
		cfg.HealthCheck.Path,
		time.Duration(cfg.HealthCheck.IntervalSeconds)*time.Second,
		cfg.HealthCheck.FailThreshold,
		cfg.HealthCheck.RecoverThreshold,
	)

	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		checker.Run(ctx)
		return nil
	})

	g.Go(func() error {
		logger.Info("goad-balancer started",
			slog.String("addr", srv.Addr),
			slog.String("algorithm", string(cfg.Algorithm)),
			slog.Int("backends", sp.Size()),
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		<-ctx.Done()
		logger.Info("shutting down gracefully...")

		// Derive from Background, not from the already-cancelled ctx
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		return srv.Shutdown(shutdownCtx)
	})

	return g.Wait()
}
