package http

import "net/http"

// Register mounts all Huffman routes onto an existing mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/huffman/encode", h.Encode)
}
