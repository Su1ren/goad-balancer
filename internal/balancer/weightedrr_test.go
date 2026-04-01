package balancer

import (
	"testing"
)

func TestWeightedRR_WeightedDistribution(t *testing.T) {
	t.Parallel()

	sp := setupPool(t,
		backendCfg{"http://b0", 3, true},
		backendCfg{"http://b1", 1, true},
	)

	wrr := NewWeightedRoundRobin(sp)
	dist := make(map[string]int)

	for range 40 {
		b := wrr.Next()
		if b == nil {
			t.Fatal("unexpected nil backend")
		}
		dist[b.URL().Host]++
	}

	if dist["b0"] != 30 {
		t.Errorf("b0: got %d, want 30", dist["b0"])
	}
	if dist["b1"] != 10 {
		t.Errorf("b1: got %d, want 10", dist["b1"])
	}
}

func TestWeightedRR_Smoothness(t *testing.T) {
	t.Parallel()

	sp := setupPool(t,
		backendCfg{"http://b0", 3, true},
		backendCfg{"http://b1", 1, true},
	)

	wrr := NewWeightedRoundRobin(sp)

	results := make([]string, 4)
	for i := range 4 {
		b := wrr.Next()
		if b == nil {
			t.Fatal("unexpected nil backend")
		}
		results[i] = b.URL().Host
	}

	b1Found := false
	for i, host := range results {
		if host == "b1" {
			b1Found = true
			t.Logf("distribution: %v (b1 at index %d)", results, i)
			break
		}
	}

	if !b1Found {
		t.Fatalf("b1 not found in first 4 requests: %v", results)
	}
}

func TestWeightedRR_AllDown(t *testing.T) {
	t.Parallel()

	sp := setupPool(t,
		backendCfg{"http://b0", 3, false},
		backendCfg{"http://b1", 1, false},
	)

	wrr := NewWeightedRoundRobin(sp)
	if b := wrr.Next(); b != nil {
		t.Errorf("expected nil, got %s", b.URL().Host)
	}
}

func TestWeightedRR_SkipsDown(t *testing.T) {
	t.Parallel()

	sp := setupPool(t,
		backendCfg{"http://b0", 3, true},
		backendCfg{"http://b1", 2, false},
		backendCfg{"http://b2", 1, true},
	)

	wrr := NewWeightedRoundRobin(sp)
	dist := make(map[string]int)

	for range 20 {
		b := wrr.Next()
		if b == nil {
			t.Fatal("unexpected nil backend")
		}
		dist[b.URL().Host]++
	}

	if dist["b1"] != 0 {
		t.Errorf("down backend b1 got %d requests, want 0", dist["b1"])
	}
	if dist["b0"] != 15 {
		t.Errorf("b0: got %d, want 15 (3:1 ratio over 20)", dist["b0"])
	}
	if dist["b2"] != 5 {
		t.Errorf("b2: got %d, want 5 (3:1 ratio over 20)", dist["b2"])
	}
}
