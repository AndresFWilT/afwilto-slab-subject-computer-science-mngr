package http

import "net/http"

// Register mounts all hash-table routes onto an existing mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/hash-table/insert", h.Insert)
	mux.HandleFunc("POST /api/v1/hash-table/delete", h.Delete)
	mux.HandleFunc("POST /api/v1/hash-table/find",   h.Find)
}
