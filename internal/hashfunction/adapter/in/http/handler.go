package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/afwilto/computer-science-mngr/internal/hashfunction/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/hashfunction/domain"
)

// Handler wires HTTP requests to the ComputeHashUseCase inbound port.
type Handler struct {
	uc in.ComputeHashUseCase
}

func NewHandler(uc in.ComputeHashUseCase) *Handler { return &Handler{uc: uc} }

func (h *Handler) Compute(w http.ResponseWriter, r *http.Request) {
	var req computeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}

	result, err := h.uc.Execute(in.HashComputeRequest{
		Method:    req.Method,
		Key:       req.Key,
		Prime:     req.Prime,
		BitWidth:  req.BitWidth,
		Base:      req.Base,
		ArraySize: req.ArraySize,
	})
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, computeResponse{
		Data: computeData{
			Method:    result.Method,
			HashIndex: result.HashIndex,
			Steps:     result.Steps,
		},
	})
}

func domainErrToHTTP(err error) (string, int) {
	switch {
	case errors.Is(err, domain.ErrNotPrime):
		return "NOT_PRIME", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidBitWidth):
		return "INVALID_BIT_WIDTH", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidBase):
		return "INVALID_BASE", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidArraySize):
		return "INVALID_ARRAY_SIZE", http.StatusBadRequest
	case errors.Is(err, domain.ErrNegativeKey):
		return "NEGATIVE_KEY", http.StatusBadRequest
	case errors.Is(err, domain.ErrUnknownMethod):
		return "UNKNOWN_METHOD", http.StatusBadRequest
	default:
		return "INTERNAL_ERROR", http.StatusInternalServerError
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, errorResponse{Error: errorDetail{Code: code, Message: msg}})
}
