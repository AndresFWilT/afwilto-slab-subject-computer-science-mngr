package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/afwilto/computer-science-mngr/internal/lcrs/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/lcrs/domain"
)

// Handler exposes the three LCRS use cases over HTTP.
type Handler struct {
	transformUC     in.TransformUseCase
	shortestPathUC  in.FindShortestLeafPathUseCase
	traverseUC      in.TraverseBinaryTreeUseCase
}

func NewHandler(t in.TransformUseCase, s in.FindShortestLeafPathUseCase, tr in.TraverseBinaryTreeUseCase) *Handler {
	return &Handler{transformUC: t, shortestPathUC: s, traverseUC: tr}
}

// Transform handles POST /api/v1/lcrs/transform.
func (h *Handler) Transform(w http.ResponseWriter, r *http.Request) {
	var req transformRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	nary, err := toDomainNaryTree(req.NaryTree)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	binary, err := h.transformUC.Execute(nary)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, responseEnvelope{Data: transformResponseData{
		NaryTree:   toNaryTreeDTO(nary),
		BinaryTree: toBinaryTreeDTO(binary),
	}})
}

// ShortestPath handles POST /api/v1/lcrs/shortest-path.
func (h *Handler) ShortestPath(w http.ResponseWriter, r *http.Request) {
	var req shortestPathRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	nary, err := toDomainNaryTree(req.NaryTree)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	pathResult, err := h.shortestPathUC.Execute(nary)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	binary, err := h.transformUC.Execute(nary)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, responseEnvelope{Data: shortestPathResponseData{
		NaryTree:     toNaryTreeDTO(nary),
		BinaryTree:   toBinaryTreeDTO(binary),
		ShortestPath: toPathResultDTO(pathResult),
	}})
}

// Traverse handles POST /api/v1/lcrs/traverse.
func (h *Handler) Traverse(w http.ResponseWriter, r *http.Request) {
	var req traverseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	tree := toDomainBinaryTree(req.BinaryTree)
	result, err := h.traverseUC.Execute(tree, domain.TraversalOrder(req.Order))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, responseEnvelope{Data: toTraversalResultDTO(result)})
}

func writeDomainError(w http.ResponseWriter, err error) {
	code, status := mapError(err)
	writeError(w, status, code, err.Error())
}

func mapError(err error) (code string, status int) {
	switch {
	case errors.Is(err, domain.ErrEmptyTree):
		return "EMPTY_TREE", http.StatusBadRequest
	case errors.Is(err, domain.ErrDuplicateLabel):
		return "DUPLICATE_LABEL", http.StatusBadRequest
	case errors.Is(err, domain.ErrOrphanNode):
		return "ORPHAN_NODE", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidWeight):
		return "INVALID_WEIGHT", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidTreeStructure):
		return "INVALID_TREE_STRUCTURE", http.StatusBadRequest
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
