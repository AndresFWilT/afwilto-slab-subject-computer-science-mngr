package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/afwilto/computer-science-mngr/internal/criticalpath/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/criticalpath/domain"
)

// Handler exposes the CPM use case over HTTP.
type Handler struct {
	computeUC in.ComputeCriticalPathUseCase
}

func NewHandler(uc in.ComputeCriticalPathUseCase) *Handler {
	return &Handler{computeUC: uc}
}

// Compute handles POST /api/v1/critical-path/compute.
func (h *Handler) Compute(w http.ResponseWriter, r *http.Request) {
	var req computeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}

	activities := toDomainActivities(req.Activities)
	proj, err := h.computeUC.Execute(activities)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, responseEnvelope{Data: toResponseData(proj)})
}

func writeDomainError(w http.ResponseWriter, err error) {
	code, status := mapError(err)
	writeError(w, status, code, err.Error())
}

func mapError(err error) (string, int) {
	switch {
	case errors.Is(err, domain.ErrEmptyProject):
		return "EMPTY_PROJECT", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidDuration):
		return "INVALID_DURATION", http.StatusBadRequest
	case errors.Is(err, domain.ErrMissingPredecessor):
		return "MISSING_PREDECESSOR", http.StatusBadRequest
	case errors.Is(err, domain.ErrCyclicDependency):
		return "CYCLIC_DEPENDENCY", http.StatusBadRequest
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
