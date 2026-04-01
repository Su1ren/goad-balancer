package balancer

import (
	"sync/atomic"

	"github.com/suiren/goad-balancer/internal/backend"
	"github.com/suiren/goad-balancer/internal/pool"
)

// RoundRobin implements round-robin load balancing using an atomic counter.
type RoundRobin struct {
	pool    *pool.ServerPool
	counter atomic.Uint64
}

func NewRoundRobin(p *pool.ServerPool) *RoundRobin {
	return &RoundRobin{pool: p}
}

func (rr *RoundRobin) Next() *backend.Backend {
	backends := rr.pool.Backends()
	n := uint64(len(backends))
	if n == 0 {
		return nil
	}

	for range n {
		idx := rr.counter.Add(1) % n
		if b := backends[idx]; b.IsAlive() {
			return b
		}
	}
	return nil
}
