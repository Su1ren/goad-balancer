package balancer

import (
	"testing"
)

func TestLeastConn_SelectsLeast(t *testing.T) {
	t.Parallel()

	sp := setupPool(t,
		backendCfg{"http://b0", 1, true},
		backendCfg{"http://b1", 1, true},
		backendCfg{"http://b2", 1, true},
	)

	backends := sp.Backends()
	backends[0].Acquire()
	backends[0].Acquire()
	backends[1].Acquire()

	lc := NewLeastConnections(sp)
	b := lc.Next()
	if b == nil {
		t.Fatal("unexpected nil backend")
	}
	if b.URL().Host != "b2" {
		t.Errorf("expected b2 (0 conns), got %s", b.URL().Host)
	}
}

func TestLeastConn_SkipsDown(t *testing.T) {
	t.Parallel()

	sp := setupPool(t,
		backendCfg{"http://b0", 1, false},
		backendCfg{"http://b1", 1, true},
	)

	backends := sp.Backends()
	backends[1].Acquire()

	lc := NewLeastConnections(sp)
	b := lc.Next()
	if b == nil {
		t.Fatal("unexpected nil backend")
	}
	if b.URL().Host != "b1" {
		t.Errorf("expected b1 (only alive), got %s", b.URL().Host)
	}
}

func TestLeastConn_AllDown(t *testing.T) {
	t.Parallel()

	sp := setupPool(t,
		backendCfg{"http://b0", 1, false},
		backendCfg{"http://b1", 1, false},
	)

	lc := NewLeastConnections(sp)
	if b := lc.Next(); b != nil {
		t.Errorf("expected nil, got %s", b.URL().Host)
	}
}
