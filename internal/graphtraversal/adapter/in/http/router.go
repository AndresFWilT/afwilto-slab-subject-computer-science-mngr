package http

import "net/http"

// Register mounts all graph traversal routes onto the provided mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/graph-traversal/bfs", h.BFS)
	mux.HandleFunc("POST /api/v1/graph-traversal/dfs", h.DFS)
}
