package http

import "net/http"

// Register mounts the hash function route onto the provided mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/hash-function/compute", h.Compute)
}
