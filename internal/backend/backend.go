package backend

import (
	"net/http/httputil"
	"net/url"
	"sync/atomic"
)

// Backend 表示一个后端服务器
type Backend struct {
	url    *url.URL
	proxy  *httputil.ReverseProxy
	weight int

	alive              atomic.Bool
	activeConnections  atomic.Int64
	consecutiveFails   atomic.Int32
	consecutiveSuccess atomic.Int32
}

// New 创建一个 Backend 实例（proxy 后续通过 SetProxy 注入）
func New(rawURL string, weight int) (*Backend, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}

	b := &Backend{
		url:    u,
		weight: weight,
	}
	b.alive.Store(true) // 初始假定可用
	return b, nil
}

// --- Getters ---

func (b *Backend) URL() *url.URL            { return b.url }
func (b *Backend) Weight() int              { return b.weight }
func (b *Backend) IsAlive() bool            { return b.alive.Load() }
func (b *Backend) ActiveConnections() int64 { return b.activeConnections.Load() }

// --- Proxy ---

// SetProxy 注入反向代理（由 proxy 包在构建阶段调用）
func (b *Backend) SetProxy(p *httputil.ReverseProxy) { b.proxy = p }

// Proxy 返回关联的反向代理
func (b *Backend) Proxy() *httputil.ReverseProxy { return b.proxy }

// --- 状态修改 ---

// SetAlive 设置存活状态
func (b *Backend) SetAlive(alive bool) {
	b.alive.Store(alive)
}

// Acquire 增加活跃连接计数（请求开始时调用）
func (b *Backend) Acquire() { b.activeConnections.Add(1) }

// Release 减少活跃连接计数（请求结束时调用）
func (b *Backend) Release() { b.activeConnections.Add(-1) }

// --- 健康检查防抖 ---

// RecordFailure 记录一次健康检查失败，重置连续成功计数
func (b *Backend) RecordFailure() {
	b.consecutiveFails.Add(1)
	b.consecutiveSuccess.Store(0)
}

// RecordSuccess 记录一次健康检查成功，重置连续失败计数
func (b *Backend) RecordSuccess() {
	b.consecutiveSuccess.Add(1)
	b.consecutiveFails.Store(0)
}

// ConsecutiveFails 返回连续失败次数
func (b *Backend) ConsecutiveFails() int { return int(b.consecutiveFails.Load()) }

// ConsecutiveSuccesses 返回连续成功次数
func (b *Backend) ConsecutiveSuccesses() int { return int(b.consecutiveSuccess.Load()) }
