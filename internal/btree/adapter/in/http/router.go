package http

import "net/http"

// Register mounts all B-Tree routes onto an existing mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/btree/insert", h.Insert)
	mux.HandleFunc("POST /api/v1/btree/delete", h.Delete)
	mux.HandleFunc("POST /api/v1/btree/find",   h.Find)
}
