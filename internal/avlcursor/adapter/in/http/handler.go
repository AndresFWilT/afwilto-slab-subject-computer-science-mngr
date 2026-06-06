package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/afwilto/computer-science-mngr/internal/avlcursor/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/avlcursor/domain"
)

// Handler exposes the three AVL cursor use cases over HTTP.
type Handler struct {
	initUC   in.InitializeCursorUseCase
	insertUC in.InsertIntoCursorUseCase
	deleteUC in.DeleteFromCursorUseCase
}

func NewHandler(init in.InitializeCursorUseCase, ins in.InsertIntoCursorUseCase, del in.DeleteFromCursorUseCase) *Handler {
	return &Handler{initUC: init, insertUC: ins, deleteUC: del}
}

// Initialize handles POST /api/v1/avl-cursor/initialize.
func (h *Handler) Initialize(w http.ResponseWriter, r *http.Request) {
	var req initializeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	tree, err := h.initUC.Execute(req.Name, req.Capacity)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, responseEnvelope{Data: struct {
		Cursor cursorStateDTO `json:"cursor"`
	}{Cursor: toCursorStateDTO(tree)}})
}

// Insert handles POST /api/v1/avl-cursor/insert.
func (h *Handler) Insert(w http.ResponseWriter, r *http.Request) {
	var req keyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	tree, err := toDomainTree(req.Cursor)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	newTree, result, err := h.insertUC.Execute(tree, req.Key)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	placed := result.PlacedAtIndex
	writeJSON(w, http.StatusOK, responseEnvelope{Data: operationResultDTO{
		Cursor: toCursorStateDTO(newTree),
		Operation: operationDTO{
			Type:               "INSERT",
			Key:                result.Key,
			LetterSumKey:       result.LetterSumKeyValue,
			PlacedAtIndex:      &placed,
			RotationsPerformed: toRotationStrings(result.RotationsPerformed),
		},
	}})
}

// Delete handles POST /api/v1/avl-cursor/delete.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	var req keyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	tree, err := toDomainTree(req.Cursor)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	newTree, result, err := h.deleteUC.Execute(tree, req.Key)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	freed := result.FreedIndex
	writeJSON(w, http.StatusOK, responseEnvelope{Data: operationResultDTO{
		Cursor: toCursorStateDTO(newTree),
		Operation: operationDTO{
			Type:               "DELETE",
			Key:                result.Key,
			LetterSumKey:       result.LetterSumKeyValue,
			FreedIndex:         &freed,
			RotationsPerformed: toRotationStrings(result.RotationsPerformed),
		},
	}})
}

func writeDomainError(w http.ResponseWriter, err error) {
	code, status := mapError(err)
	writeError(w, status, code, err.Error())
}

func mapError(err error) (code string, status int) {
	switch {
	case errors.Is(err, domain.ErrKeyExists):
		return "KEY_EXISTS", http.StatusConflict
	case errors.Is(err, domain.ErrKeyNotFound):
		return "KEY_NOT_FOUND", http.StatusNotFound
	case errors.Is(err, domain.ErrTableFull):
		return "TABLE_FULL", http.StatusBadRequest
	case errors.Is(err, domain.ErrEmptyKey):
		return "EMPTY_KEY", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidCursor):
		return "INVALID_CURSOR", http.StatusBadRequest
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
