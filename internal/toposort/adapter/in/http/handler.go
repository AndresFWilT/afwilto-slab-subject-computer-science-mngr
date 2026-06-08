package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/afwilto/computer-science-mngr/internal/toposort/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/toposort/domain"
)

// Handler wires HTTP requests to the TopologicalSortUseCase inbound port.
type Handler struct {
	uc in.TopologicalSortUseCase
}

func NewHandler(uc in.TopologicalSortUseCase) *Handler { return &Handler{uc: uc} }

func (h *Handler) Compute(w http.ResponseWriter, r *http.Request) {
	var req sortRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}

	adj, err := parseAdjacency(req.AdjacencyList)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ADJACENCY", err.Error())
		return
	}

	dag, err := domain.NewDAG(req.VertexCount, adj)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	result, err := h.uc.Execute(dag)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	inDegrees := make([]inDegreeDTO, len(result.InDegrees))
	for i, step := range result.InDegrees {
		inDegrees[i] = inDegreeDTO{Vertex: step.Vertex, InitialInDegree: step.InitialInDegree}
	}

	order := result.Order
	if order == nil {
		order = []int{}
	}

	writeJSON(w, http.StatusOK, sortResponse{
		Data: sortData{
			TopologicalOrder: order,
			InDegrees:        inDegrees,
			HasCycle:         result.HasCycle,
		},
	})
}

func parseAdjacency(raw map[string][]int) (map[int][]int, error) {
	result := make(map[int][]int, len(raw))
	for k, v := range raw {
		i, err := strconv.Atoi(k)
		if err != nil {
			return nil, fmt.Errorf("invalid vertex key %q in adjacency list", k)
		}
		result[i] = v
	}
	return result, nil
}

func domainErrToHTTP(err error) (string, int) {
	switch {
	case errors.Is(err, domain.ErrEmptyGraph):
		return "EMPTY_GRAPH", http.StatusBadRequest
	case errors.Is(err, domain.ErrCyclicGraph):
		return "CYCLIC_GRAPH", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidAdjacency):
		return "INVALID_ADJACENCY", http.StatusBadRequest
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
