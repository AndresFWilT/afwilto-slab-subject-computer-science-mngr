package http

import "net/http"

// Register mounts the topological sort route onto the provided mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/topological-sort/compute", h.Compute)
}
