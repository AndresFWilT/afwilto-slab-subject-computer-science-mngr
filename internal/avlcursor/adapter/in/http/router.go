package http

import "net/http"

// Register mounts all AVL Cursor routes onto an existing mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/avl-cursor/initialize", h.Initialize)
	mux.HandleFunc("POST /api/v1/avl-cursor/insert",     h.Insert)
	mux.HandleFunc("POST /api/v1/avl-cursor/delete",     h.Delete)
}
