package http

import "net/http"

// Register mounts all LCRS routes onto an existing mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/lcrs/transform",      h.Transform)
	mux.HandleFunc("POST /api/v1/lcrs/shortest-path",  h.ShortestPath)
	mux.HandleFunc("POST /api/v1/lcrs/traverse",       h.Traverse)
}
