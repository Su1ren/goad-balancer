package balancer

import (
	"github.com/suiren/goad-balancer/internal/backend"
)

// Balancer defines the interface for load balancing algorithms.
// Next returns the next available backend, or nil if all are down.
type Balancer interface {
	Next() *backend.Backend
}
