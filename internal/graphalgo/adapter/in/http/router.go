package http

import "net/http"

// Register mounts all graph algorithm routes onto the provided mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/graph/shortest-path", h.ShortestPath)
	mux.HandleFunc("POST /api/v1/graph/mst",           h.MST)
	mux.HandleFunc("POST /api/v1/graph/kruskal",       h.Kruskal)
}
