package health

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/suiren/goad-balancer/internal/backend"
	"github.com/suiren/goad-balancer/internal/pool"
)

// Checker performs periodic active health checks against all backends.
// It uses threshold-based hysteresis to avoid flapping:
//   - failThreshold consecutive failures → mark backend down
//   - recoverThreshold consecutive successes → mark backend up
type Checker struct {
	pool             *pool.ServerPool
	logger           *slog.Logger
	client           *http.Client
	path             string
	interval         time.Duration
	failThreshold    int
	recoverThreshold int
}

func New(
	p *pool.ServerPool,
	logger *slog.Logger,
	path string,
	interval time.Duration,
	failThreshold int,
	recoverThreshold int,
) *Checker {
	return &Checker{
		pool:   p,
		logger: logger,
		client: &http.Client{
			Timeout: 3 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		path:             path,
		interval:         interval,
		failThreshold:    failThreshold,
		recoverThreshold: recoverThreshold,
	}
}

// Run starts the health check loop until ctx is cancelled.
func (c *Checker) Run(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	c.checkAll(ctx)

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("health checker stopped")
			return
		case <-ticker.C:
			c.checkAll(ctx)
		}
	}
}

func (c *Checker) checkAll(ctx context.Context) {
	for _, b := range c.pool.Backends() {
		select {
		case <-ctx.Done():
			return
		default:
			c.checkOne(ctx, b)
		}
	}
}

func (c *Checker) checkOne(ctx context.Context, b *backend.Backend) {
	checkURL := b.URL().JoinPath(c.path).String()

	checkCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(checkCtx, http.MethodGet, checkURL, nil)
	if err != nil {
		c.logger.Error("failed to create health check request",
			slog.String("backend", b.URL().Host),
			slog.Any("error", err),
		)
		return
	}
	req.Header.Set("User-Agent", "goad-balancer/healthcheck")

	resp, err := c.client.Do(req)
	if err != nil {
		c.onCheckFail(b)
		return
	}
	resp.Body.Close()

	if resp.StatusCode >= 500 {
		c.onCheckFail(b)
		return
	}

	c.onCheckSuccess(b)
}

func (c *Checker) onCheckFail(b *backend.Backend) {
	b.RecordFailure()
	if b.ConsecutiveFails() >= c.failThreshold && b.IsAlive() {
		b.SetAlive(false)
		c.logger.Warn("backend marked down",
			slog.String("backend", b.URL().Host),
			slog.Int("consecutive_fails", b.ConsecutiveFails()),
		)
	}
}

func (c *Checker) onCheckSuccess(b *backend.Backend) {
	b.RecordSuccess()
	if b.ConsecutiveSuccesses() >= c.recoverThreshold && !b.IsAlive() {
		b.SetAlive(true)
		c.logger.Info("backend recovered",
			slog.String("backend", b.URL().Host),
			slog.Int("consecutive_successes", b.ConsecutiveSuccesses()),
		)
	}
}
