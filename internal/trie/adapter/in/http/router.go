package http

import "net/http"

// Register mounts all Trie routes onto an existing mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/trie/insert",   h.Insert)
	mux.HandleFunc("POST /api/v1/trie/delete",   h.Delete)
	mux.HandleFunc("POST /api/v1/trie/search",   h.Search)
	mux.HandleFunc("POST /api/v1/trie/traverse", h.Traverse)
}
