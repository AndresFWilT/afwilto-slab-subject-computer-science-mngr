package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/afwilto/computer-science-mngr/internal/truthtable/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/truthtable/domain"
)

// Handler exposes the truth table use case over HTTP.
type Handler struct {
	generateUC in.GenerateTruthTableUseCase
}

func NewHandler(uc in.GenerateTruthTableUseCase) *Handler {
	return &Handler{generateUC: uc}
}

// Generate handles POST /api/v1/truth-table/generate.
func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	var req generateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}

	tbl, err := h.generateUC.Execute(req.Formula)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{Data: toResponseData(tbl)})
}

func writeDomainError(w http.ResponseWriter, err error) {
	code, status := mapError(err)
	writeError(w, status, code, err.Error())
}

func mapError(err error) (string, int) {
	switch {
	case errors.Is(err, domain.ErrEmptyFormula):
		return "EMPTY_FORMULA", http.StatusBadRequest
	case errors.Is(err, domain.ErrUnmatchedParenthesis):
		return "UNMATCHED_PARENTHESIS", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidToken):
		return "INVALID_TOKEN", http.StatusBadRequest
	case errors.Is(err, domain.ErrTooManyVariables):
		return "TOO_MANY_VARIABLES", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidExpression):
		return "INVALID_EXPRESSION", http.StatusBadRequest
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
