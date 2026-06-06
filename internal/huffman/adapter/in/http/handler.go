package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/afwilto/computer-science-mngr/internal/huffman/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/huffman/domain"
)

// Handler exposes the Huffman encoding use case over HTTP.
type Handler struct {
	encodeUC in.EncodeTextUseCase
}

func NewHandler(enc in.EncodeTextUseCase) *Handler {
	return &Handler{encodeUC: enc}
}

// Encode handles POST /api/v1/huffman/encode.
func (h *Handler) Encode(w http.ResponseWriter, r *http.Request) {
	var req encodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	result, err := h.encodeUC.Execute(req.Text)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, responseEnvelope{Data: toResponseData(result)})
}

func writeDomainError(w http.ResponseWriter, err error) {
	code, status := mapError(err)
	writeError(w, status, code, err.Error())
}

func mapError(err error) (code string, status int) {
	switch {
	case errors.Is(err, domain.ErrEmptyInput):
		return "EMPTY_INPUT", http.StatusBadRequest
	case errors.Is(err, domain.ErrSingleCharacter):
		return "SINGLE_CHARACTER", http.StatusBadRequest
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
