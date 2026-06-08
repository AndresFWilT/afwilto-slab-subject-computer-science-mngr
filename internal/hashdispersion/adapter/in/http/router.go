package http

import "net/http"

// Register mounts all hash dispersion routes onto the provided mux.
func Register(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("POST /api/v1/hash-dispersion/disperse", h.Disperse)
	mux.HandleFunc("POST /api/v1/hash-dispersion/remove",   h.Remove)
	mux.HandleFunc("POST /api/v1/hash-dispersion/search",   h.Search)
}
