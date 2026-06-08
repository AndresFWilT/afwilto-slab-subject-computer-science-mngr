package http

import "net/http"

// Register mounts the truth-table route onto an existing mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/truth-table/generate", h.Generate)
}
