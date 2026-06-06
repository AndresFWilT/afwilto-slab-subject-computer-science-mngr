package http

import "net/http"

// Register mounts all chromatic routes onto the provided mux.
// Called from the composition root to share a single mux with other bounded contexts.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/chromatic/estimate", h.Estimate)
	mux.HandleFunc("GET /api/v1/health",              h.Health)
}
