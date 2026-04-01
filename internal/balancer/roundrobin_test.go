package balancer

import (
	"testing"

	"github.com/suiren/goad-balancer/internal/backend"
	"github.com/suiren/goad-balancer/internal/pool"
)

type backendCfg struct {
	url    string
	weight int
	alive  bool
}

func setupPool(t *testing.T, configs ...backendCfg) *pool.ServerPool {
	t.Helper()
	sp := pool.New()
	for _, cfg := range configs {
		b, err := backend.New(cfg.url, cfg.weight)
		if err != nil {
			t.Fatalf("backend.New(%q): %v", cfg.url, err)
		}
		b.SetAlive(cfg.alive)
		sp.AddBackend(b)
	}
	return sp
}

func TestRoundRobin_EvenDistribution(t *testing.T) {
	t.Parallel()

	sp := setupPool(t,
		backendCfg{"http://b0", 1, true},
		backendCfg{"http://b1", 1, true},
		backendCfg{"http://b2", 1, true},
	)

	rr := NewRoundRobin(sp)
	dist := make(map[string]int)

	for range 9 {
		b := rr.Next()
		if b == nil {
			t.Fatal("unexpected nil backend")
		}
		dist[b.URL().Host]++
	}

	for host, count := range dist {
		if count != 3 {
			t.Errorf("backend %s: got %d requests, want 3", host, count)
		}
	}
}

func TestRoundRobin_SkipsDown(t *testing.T) {
	t.Parallel()

	sp := setupPool(t,
		backendCfg{"http://b0", 1, true},
		backendCfg{"http://b1", 1, false},
		backendCfg{"http://b2", 1, true},
	)

	rr := NewRoundRobin(sp)
	dist := make(map[string]int)

	for range 4 {
		b := rr.Next()
		if b == nil {
			t.Fatal("unexpected nil backend")
		}
		dist[b.URL().Host]++
	}

	if dist["b1"] != 0 {
		t.Errorf("down backend b1 received %d requests, want 0", dist["b1"])
	}
}

func TestRoundRobin_AllDown(t *testing.T) {
	t.Parallel()

	sp := setupPool(t,
		backendCfg{"http://b0", 1, false},
		backendCfg{"http://b1", 1, false},
	)

	rr := NewRoundRobin(sp)
	if b := rr.Next(); b != nil {
		t.Errorf("expected nil, got %s", b.URL().Host)
	}
}

func TestRoundRobin_EmptyPool(t *testing.T) {
	t.Parallel()

	sp := pool.New()
	rr := NewRoundRobin(sp)
	if b := rr.Next(); b != nil {
		t.Errorf("expected nil for empty pool, got %s", b.URL().Host)
	}
}
