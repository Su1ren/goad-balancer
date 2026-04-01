package health

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/suiren/goad-balancer/internal/backend"
	"github.com/suiren/goad-balancer/internal/pool"
)

func TestChecker_MarksDownAfterThreshold(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	sp := pool.New()
	b, _ := backend.New(srv.URL, 1)
	b.SetAlive(true)
	sp.AddBackend(b)

	checker := New(sp, slog.Default(), "/", 50*time.Millisecond, 3, 2)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	go checker.Run(ctx)

	time.Sleep(300 * time.Millisecond)

	if b.IsAlive() {
		t.Error("backend should be marked down after 3 consecutive failures")
	}
}

func TestChecker_RecoversAfterThreshold(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	sp := pool.New()
	b, _ := backend.New(srv.URL, 1)
	b.SetAlive(false)
	sp.AddBackend(b)

	checker := New(sp, slog.Default(), "/", 50*time.Millisecond, 3, 2)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	go checker.Run(ctx)

	time.Sleep(200 * time.Millisecond)

	if !b.IsAlive() {
		t.Error("backend should recover after 2 consecutive successes")
	}
}

func TestChecker_StopsOnContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	sp := pool.New()
	b, _ := backend.New(srv.URL, 1)
	sp.AddBackend(b)

	checker := New(sp, slog.Default(), "/", 10*time.Second, 3, 2)

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		checker.Run(ctx)
		close(done)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Error("checker.Run did not stop after context cancellation")
	}
}
