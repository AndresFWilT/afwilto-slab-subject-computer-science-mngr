package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/afwilto/computer-science-mngr/internal/graphalgo/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/graphalgo/domain"
)

// Handler wires HTTP requests to the graph algorithm inbound ports.
type Handler struct {
	shortestPath in.ComputeShortestPathUseCase
	mst          in.ComputeMSTUseCase
	kruskal      in.ComputeKruskalMSTUseCase
}

func NewHandler(shortestPath in.ComputeShortestPathUseCase, mst in.ComputeMSTUseCase, kruskal in.ComputeKruskalMSTUseCase) *Handler {
	return &Handler{shortestPath: shortestPath, mst: mst, kruskal: kruskal}
}

func (h *Handler) ShortestPath(w http.ResponseWriter, r *http.Request) {
	var req shortestPathRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}

	graph, err := domain.NewGraph(req.VertexCount, dtosToEdges(req.Edges))
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	result, err := h.shortestPath.Execute(graph, req.Source)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	distances := make(map[string]int, len(result.Distances))
	for v, d := range result.Distances {
		val := d
		if d == int(^uint(0)>>1) {
			val = -1 // unreachable
		}
		distances[strconv.Itoa(v)] = val
	}

	parents := make(map[string]int, len(result.Parents))
	for v, p := range result.Parents {
		parents[strconv.Itoa(v)] = p
	}

	tree := edgesToDTOs(result.ShortestPathTree)

	writeJSON(w, http.StatusOK, shortestPathResponse{
		Data: shortestPathData{
			Source:           result.Source,
			Distances:        distances,
			Parents:          parents,
			ShortestPathTree: tree,
		},
	})
}

func (h *Handler) MST(w http.ResponseWriter, r *http.Request) {
	h.runMST(w, r, h.mst.Execute)
}

func (h *Handler) Kruskal(w http.ResponseWriter, r *http.Request) {
	h.runMST(w, r, h.kruskal.Execute)
}

func (h *Handler) runMST(
	w http.ResponseWriter,
	r *http.Request,
	fn func(domain.Graph) (domain.MSTResult, error),
) {
	var req mstRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}

	graph, err := domain.NewGraph(req.VertexCount, dtosToEdges(req.Edges))
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	result, err := fn(graph)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, mstResponse{
		Data: mstData{
			Edges:       edgesToDTOs(result.Edges),
			TotalWeight: result.TotalWeight,
		},
	})
}

func dtosToEdges(dtos []edgeDTO) []domain.Edge {
	edges := make([]domain.Edge, len(dtos))
	for i, d := range dtos {
		edges[i] = domain.Edge{From: d.From, To: d.To, Weight: d.Weight}
	}
	return edges
}

func edgesToDTOs(edges []domain.Edge) []edgeDTO {
	dtos := make([]edgeDTO, len(edges))
	for i, e := range edges {
		dtos[i] = edgeDTO{From: e.From, To: e.To, Weight: e.Weight}
	}
	return dtos
}

func domainErrToHTTP(err error) (string, int) {
	switch {
	case errors.Is(err, domain.ErrEmptyGraph):
		return "EMPTY_GRAPH", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidWeight):
		return "INVALID_WEIGHT", http.StatusBadRequest
	case errors.Is(err, domain.ErrSourceOutOfRange):
		return "SOURCE_OUT_OF_RANGE", http.StatusBadRequest
	case errors.Is(err, domain.ErrDisconnectedGraph):
		return "DISCONNECTED_GRAPH", http.StatusBadRequest
	case errors.Is(err, domain.ErrVertexOutOfRange):
		return "VERTEX_OUT_OF_RANGE", http.StatusBadRequest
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
