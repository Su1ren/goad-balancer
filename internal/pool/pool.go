package pool

import (
	"net/url"
	"sync"

	"github.com/suiren/goad-balancer/internal/backend"
)

// ServerPool 管理所有后端服务器
type ServerPool struct {
	mu       sync.RWMutex
	backends []*backend.Backend
}

// New 创建一个空的 ServerPool
func New() *ServerPool {
	return &ServerPool{}
}

// AddBackend 添加一个后端到池中（仅在初始化阶段调用，但仍加锁以确保安全）
func (sp *ServerPool) AddBackend(b *backend.Backend) {
	sp.mu.Lock()
	defer sp.mu.Unlock()
	sp.backends = append(sp.backends, b)
}

// Backends 返回所有后端的快照切片（读锁保护）
func (sp *ServerPool) Backends() []*backend.Backend {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	// 返回切片的浅拷贝，防止外部修改内部结构
	result := make([]*backend.Backend, len(sp.backends))
	copy(result, sp.backends)
	return result
}

// Size 返回后端数量
func (sp *ServerPool) Size() int {
	sp.mu.RLock()
	defer sp.mu.RUnlock()
	return len(sp.backends)
}

// MarkBackendStatus 根据 URL 更新对应后端的存活状态
func (sp *ServerPool) MarkBackendStatus(backendURL *url.URL, alive bool) {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	for _, b := range sp.backends {
		if b.URL().String() == backendURL.String() {
			b.SetAlive(alive)
			return
		}
	}
}

// AliveCount 返回当前存活的后端数量
func (sp *ServerPool) AliveCount() int {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	count := 0
	for _, b := range sp.backends {
		if b.IsAlive() {
			count++
		}
	}
	return count
}
