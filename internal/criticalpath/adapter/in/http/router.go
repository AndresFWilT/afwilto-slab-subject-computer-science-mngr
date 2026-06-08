package http

import "net/http"

// Register mounts the critical-path route onto an existing mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/critical-path/compute", h.Compute)
}
