package proxy

import (
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"time"

	"github.com/suiren/goad-balancer/internal/backend"
)

type contextKey struct{ name string }

func (k *contextKey) String() string { return "goad-balancer context key: " + k.name }

var (
	AttemptsKey = &contextKey{"attempts"}
	RetryKey    = &contextKey{"retry"}
)

func GetAttemptsFromContext(r *http.Request) int {
	if val, ok := r.Context().Value(AttemptsKey).(int); ok {
		return val
	}
	return 0
}

func GetRetryFromContext(r *http.Request) int {
	if val, ok := r.Context().Value(RetryKey).(int); ok {
		return val
	}
	return 0
}

// NewReverseProxy creates an httputil.ReverseProxy for the given backend.
//
// Uses the Rewrite API (replaces deprecated Director) to securely set the target URL
// and X-Forwarded-* headers via ProxyRequest, avoiding Director's hop-by-hop header
// ordering issues and X-Forwarded-For IP spoofing risks.
func NewReverseProxy(
	b *backend.Backend,
	logger *slog.Logger,
	onError func(b *backend.Backend, err error),
) *httputil.ReverseProxy {
	target := b.URL()

	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.SetXForwarded()
		},
		Transport: newTransport(),
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			logger.ErrorContext(r.Context(), "proxy error",
				slog.String("backend", target.Host),
				slog.Any("error", err),
			)
			if onError != nil {
				onError(b, err)
			}
			http.Error(w, "Bad Gateway", http.StatusBadGateway)
		},
	}
}

func newTransport() *http.Transport {
	return &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
	}
}

// SetupBackendProxy creates and injects a ReverseProxy into the Backend.
func SetupBackendProxy(
	b *backend.Backend,
	logger *slog.Logger,
	onError func(b *backend.Backend, err error),
) {
	p := NewReverseProxy(b, logger, onError)
	b.SetProxy(p)
}
