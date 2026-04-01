package balancer

import (
	"sync"

	"github.com/suiren/goad-balancer/internal/backend"
	"github.com/suiren/goad-balancer/internal/pool"
)

// WeightedRoundRobin implements the Nginx smooth weighted round-robin algorithm.
//
// On each selection:
//  1. For each alive backend: currentWeight += weight
//  2. Pick the backend with the highest currentWeight
//  3. Subtract totalWeight from the selected backend's currentWeight
//
// This guarantees smooth distribution proportional to the weight ratio,
// preventing request bursts to high-weight backends.
type WeightedRoundRobin struct {
	pool           *pool.ServerPool
	mu             sync.Mutex
	currentWeights []int
}

func NewWeightedRoundRobin(p *pool.ServerPool) *WeightedRoundRobin {
	backends := p.Backends()
	return &WeightedRoundRobin{
		pool:           p,
		currentWeights: make([]int, len(backends)),
	}
}

func (w *WeightedRoundRobin) Next() *backend.Backend {
	w.mu.Lock()
	defer w.mu.Unlock()

	backends := w.pool.Backends()
	if len(backends) == 0 {
		return nil
	}

	if len(w.currentWeights) != len(backends) {
		w.currentWeights = make([]int, len(backends))
	}

	total := 0
	bestIdx := -1

	for i, b := range backends {
		if !b.IsAlive() {
			w.currentWeights[i] = 0
			continue
		}
		w.currentWeights[i] += b.Weight()
		total += b.Weight()
		if bestIdx == -1 || w.currentWeights[i] > w.currentWeights[bestIdx] {
			bestIdx = i
		}
	}

	if bestIdx == -1 {
		return nil
	}

	w.currentWeights[bestIdx] -= total
	return backends[bestIdx]
}
