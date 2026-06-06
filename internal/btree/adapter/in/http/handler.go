package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/afwilto/computer-science-mngr/internal/btree/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/btree/domain"
)

// Handler exposes the three B-Tree use cases over HTTP.
// Each use case is injected individually (Interface Segregation).
type Handler struct {
	insertUC in.InsertKeyUseCase
	deleteUC in.DeleteKeyUseCase
	findUC   in.FindKeyUseCase
}

func NewHandler(ins in.InsertKeyUseCase, del in.DeleteKeyUseCase, fin in.FindKeyUseCase) *Handler {
	return &Handler{insertUC: ins, deleteUC: del, findUC: fin}
}

// Insert handles POST /api/v1/btree/insert.
func (h *Handler) Insert(w http.ResponseWriter, r *http.Request) {
	req, tree, ok := decodeAndBuild(w, r)
	if !ok {
		return
	}
	updated, path, err := h.insertUC.Execute(tree, req.Key)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeResult(w, http.StatusOK, updated, "INSERT", req.Key, path)
}

// Delete handles POST /api/v1/btree/delete.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	req, tree, ok := decodeAndBuild(w, r)
	if !ok {
		return
	}
	updated, path, err := h.deleteUC.Execute(tree, req.Key)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeResult(w, http.StatusOK, updated, "DELETE", req.Key, path)
}

// Find handles POST /api/v1/btree/find.
func (h *Handler) Find(w http.ResponseWriter, r *http.Request) {
	req, tree, ok := decodeAndBuild(w, r)
	if !ok {
		return
	}
	path, err := h.findUC.Execute(tree, req.Key)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeResult(w, http.StatusOK, tree, "FIND", req.Key, path)
}

// decodeAndBuild parses the request body, validates the order and the tree
// structure, and returns the reconstructed domain tree. On any failure it writes
// the error response and returns ok=false.
func decodeAndBuild(w http.ResponseWriter, r *http.Request) (keyRequest, domain.BTree, bool) {
	var req keyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return req, domain.BTree{}, false
	}

	order, err := domain.NewOrder(req.Tree.Order)
	if err != nil {
		writeDomainError(w, err)
		return req, domain.BTree{}, false
	}

	root := toDomainNode(req.Tree.Root)
	if err := domain.ValidateNode(root, order, true); err != nil {
		writeDomainError(w, err)
		return req, domain.BTree{}, false
	}

	return req, domain.BTree{Order: order, Root: root}, true
}

func writeResult(w http.ResponseWriter, status int, tree domain.BTree, opType, key string, path domain.Path) {
	writeJSON(w, status, responseEnvelope{Data: operationResultDTO{
		Tree: toTreeDTO(tree),
		Operation: operationDTO{
			Type:         opType,
			Key:          key,
			AffectedPath: toPathDTO(path),
		},
	}})
}

func writeDomainError(w http.ResponseWriter, err error) {
	code, status := mapError(err)
	writeError(w, status, code, err.Error())
}

func mapError(err error) (code string, status int) {
	switch {
	case errors.Is(err, domain.ErrInvalidOrder):
		return "INVALID_ORDER", http.StatusBadRequest
	case errors.Is(err, domain.ErrEmptyKey):
		return "EMPTY_KEY", http.StatusBadRequest
	case errors.Is(err, domain.ErrKeyExists):
		return "KEY_EXISTS", http.StatusConflict
	case errors.Is(err, domain.ErrKeyNotFound):
		return "KEY_NOT_FOUND", http.StatusNotFound
	case errors.Is(err, domain.ErrInvalidTree):
		return "INVALID_TREE", http.StatusBadRequest
	default:
		return "INTERNAL_ERROR", http.StatusInternalServerError
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorEnvelope{Error: errorBody{Code: code, Message: message}})
}
