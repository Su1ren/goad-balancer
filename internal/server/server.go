package server

import (
	"log/slog"
	"net/http"

	"github.com/suiren/goad-balancer/internal/balancer"
)

// Handler is the HTTP request handler for the load balancer.
type Handler struct {
	balancer balancer.Balancer
	logger   *slog.Logger
}

func NewHandler(b balancer.Balancer, logger *slog.Logger) *Handler {
	return &Handler{
		balancer: b,
		logger:   logger,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	peer := h.balancer.Next()
	if peer == nil {
		h.logger.ErrorContext(r.Context(), "all backends unavailable")
		http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
		return
	}

	h.logger.InfoContext(r.Context(), "forwarding request",
		slog.String("backend", peer.URL().Host),
		slog.String("path", r.URL.Path),
		slog.String("method", r.Method),
	)

	peer.Acquire()
	defer peer.Release()

	peer.Proxy().ServeHTTP(w, r)
}
