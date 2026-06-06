package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/afwilto/computer-science-mngr/internal/rbt/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/rbt/domain"
)

// Handler wires HTTP requests to the in.RBTUseCase inbound port.
// It is the only adapter that knows about HTTP — the use case never sees net/http.
type Handler struct {
	uc in.RBTUseCase
}

func NewHandler(uc in.RBTUseCase) *Handler {
	return &Handler{uc: uc}
}

// ── POST /api/v1/rbt/nodes ────────────────────────────────────────────────────

func (h *Handler) Insert(w http.ResponseWriter, r *http.Request) {
	var req insertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.uc.Insert(r.Context(), req.Key); err != nil {
		if errors.Is(err, domain.ErrDuplicateKey) {
			writeErr(w, http.StatusConflict, err.Error())
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, response{Data: map[string]any{"key": req.Key, "inserted": true}})
}

// ── DELETE /api/v1/rbt/nodes/{key} ───────────────────────────────────────────

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	key, ok := pathKeyInt(w, r)
	if !ok {
		return
	}

	if err := h.uc.Delete(r.Context(), key); err != nil {
		if errors.Is(err, domain.ErrKeyNotFound) {
			writeErr(w, http.StatusNotFound, err.Error())
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, response{Data: map[string]any{"key": key, "deleted": true}})
}

// ── GET /api/v1/rbt/nodes/{key} ──────────────────────────────────────────────

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	key, ok := pathKeyInt(w, r)
	if !ok {
		return
	}

	found, err := h.uc.Search(r.Context(), key)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, response{Data: searchResponse{Key: key, Found: found}})
}

// ── GET /api/v1/rbt/traversal?order=inorder|preorder|postorder ───────────────

func (h *Handler) Traversal(w http.ResponseWriter, r *http.Request) {
	order := in.TraversalOrder(r.URL.Query().Get("order"))
	if order == "" {
		order = in.InOrder
	}

	keys, err := h.uc.Traversal(r.Context(), order)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, response{Data: traversalResponse{Order: string(order), Keys: keys}})
}

// ── GET /api/v1/rbt/tree ─────────────────────────────────────────────────────

func (h *Handler) Snapshot(w http.ResponseWriter, r *http.Request) {
	snap, size, err := h.uc.Snapshot(r.Context())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, response{Data: snapshotResponse{Root: snap, Size: size}})
}

// ── GET /api/v1/rbt/extremes ─────────────────────────────────────────────────

func (h *Handler) Extremes(w http.ResponseWriter, r *http.Request) {
	min, max, err := h.uc.Extremes(r.Context())
	if err != nil {
		if errors.Is(err, domain.ErrEmptyTree) {
			writeErr(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, response{Data: extremesResponse{Min: min, Max: max}})
}

// ── helpers ───────────────────────────────────────────────────────────────────

func pathKeyInt(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := r.PathValue("key")
	key, err := strconv.Atoi(raw)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "key must be an integer")
		return 0, false
	}
	return key, true
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, response{Err: msg})
}
