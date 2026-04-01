package balancer

import (
	"math"

	"github.com/suiren/goad-balancer/internal/backend"
	"github.com/suiren/goad-balancer/internal/pool"
)

// LeastConnections selects the alive backend with the fewest active connections.
type LeastConnections struct {
	pool *pool.ServerPool
}

func NewLeastConnections(p *pool.ServerPool) *LeastConnections {
	return &LeastConnections{pool: p}
}

func (lc *LeastConnections) Next() *backend.Backend {
	backends := lc.pool.Backends()
	var best *backend.Backend
	minConns := int64(math.MaxInt64)

	for _, b := range backends {
		if !b.IsAlive() {
			continue
		}
		if conns := b.ActiveConnections(); conns < minConns {
			minConns = conns
			best = b
		}
	}
	return best
}
