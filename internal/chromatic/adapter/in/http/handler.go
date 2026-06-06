package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/afwilto/computer-science-mngr/internal/chromatic/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/chromatic/domain"
)

// Handler wires HTTP requests to the EstimateChromaticNumberUseCase inbound port.
type Handler struct {
	uc in.EstimateChromaticNumberUseCase
}

func NewHandler(uc in.EstimateChromaticNumberUseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) Estimate(w http.ResponseWriter, r *http.Request) {
	var req estimateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}

	raw := req.AdjacencyMatrix
	if req.Symmetrize {
		raw = symmetrize(raw)
	}

	adjMatrix, err := domain.NewAdjacencyMatrix(raw)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	graph := domain.NewGraph(adjMatrix)
	estimate, err := h.uc.Execute(graph, req.StartVertex)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	vcDTOs := make([]vertexColorDTO, len(estimate.VertexColors))
	for i, vc := range estimate.VertexColors {
		vcDTOs[i] = vertexColorDTO{VertexID: vc.VertexID, ColorIndex: vc.ColorIndex}
	}

	writeJSON(w, http.StatusOK, successResponse{
		Data: estimateData{
			ColorsUsed:     estimate.ColorsUsed,
			VertexColors:   vcDTOs,
			TraversalOrder: estimate.TraversalOrder,
		},
	})
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "computer-science-mngr"})
}

// symmetrize mirrors upper-triangle values to lower so opt-in asymmetric client
// input is accepted. Any non-zero value in either direction becomes 1. Diagonal zeroed.
func symmetrize(raw [][]int) [][]int {
	n := len(raw)
	result := make([][]int, n)
	for i := range raw {
		row := make([]int, n)
		copy(row, raw[i])
		result[i] = row
	}
	for i := 0; i < n; i++ {
		result[i][i] = 0
		for j := i + 1; j < n; j++ {
			v := 0
			if result[i][j] != 0 || result[j][i] != 0 {
				v = 1
			}
			result[i][j] = v
			result[j][i] = v
		}
	}
	return result
}

func domainErrToHTTP(err error) (string, int) {
	switch {
	case errors.Is(err, domain.ErrEmptyGraph):
		return "EMPTY_GRAPH", http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrAsymmetricMatrix):
		return "ASYMMETRIC_MATRIX", http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrVertexOutOfRange):
		return "VERTEX_OUT_OF_RANGE", http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrInvalidMatrix):
		return "INVALID_MATRIX", http.StatusBadRequest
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
