package http

import "net/http"

// Register mounts all RBT routes onto an existing mux.
// Called from the composition root to share a single mux with other bounded contexts.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/rbt/nodes",          h.Insert)
	mux.HandleFunc("DELETE /api/v1/rbt/nodes/{key}",  h.Delete)
	mux.HandleFunc("GET /api/v1/rbt/nodes/{key}",     h.Search)
	mux.HandleFunc("GET /api/v1/rbt/traversal",       h.Traversal)
	mux.HandleFunc("GET /api/v1/rbt/tree",            h.Snapshot)
	mux.HandleFunc("GET /api/v1/rbt/extremes",        h.Extremes)
}

// NewRouter keeps the standalone router for backward compatibility.
func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()
	Register(mux, h)
	return corsMiddleware(mux)
}

// corsMiddleware allows the React frontend to call the API during development.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
