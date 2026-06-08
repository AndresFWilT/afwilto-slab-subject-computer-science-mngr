package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/afwilto/computer-science-mngr/internal/graphtraversal/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/graphtraversal/domain"
)

// Handler wires HTTP requests to the BFS and DFS inbound ports.
type Handler struct {
	bfs in.BFSUseCase
	dfs in.DFSUseCase
}

func NewHandler(bfs in.BFSUseCase, dfs in.DFSUseCase) *Handler {
	return &Handler{bfs: bfs, dfs: dfs}
}

func (h *Handler) BFS(w http.ResponseWriter, r *http.Request) {
	h.handle(w, r, h.bfs.Execute)
}

func (h *Handler) DFS(w http.ResponseWriter, r *http.Request) {
	h.handle(w, r, h.dfs.Execute)
}

func (h *Handler) handle(
	w http.ResponseWriter,
	r *http.Request,
	fn func(domain.DirectedGraph, int) (domain.TraversalResult, error),
) {
	var req traversalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}

	adj, err := parseAdjacency(req.AdjacencyList)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ADJACENCY", err.Error())
		return
	}

	graph, err := domain.NewDirectedGraph(req.VertexCount, adj)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	result, err := fn(graph, req.Source)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	edges := make([]traversalEdgeDTO, len(result.SpanningTreeEdges))
	for i, e := range result.SpanningTreeEdges {
		edges[i] = traversalEdgeDTO{From: e.From, To: e.To}
	}

	writeJSON(w, http.StatusOK, traversalResponse{
		Data: traversalData{
			Algorithm:         result.Algorithm,
			Source:            result.Source,
			TraversalOrder:    result.TraversalOrder,
			SpanningTree:      toTreeDTO(result.SpanningTree),
			SpanningTreeEdges: edges,
		},
	})
}

func toTreeDTO(node domain.SpanningTreeNode) spanningTreeNodeDTO {
	children := make([]spanningTreeNodeDTO, len(node.Children))
	for i, c := range node.Children {
		children[i] = toTreeDTO(c)
	}
	return spanningTreeNodeDTO{Vertex: node.Vertex, Children: children}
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
	case errors.Is(err, domain.ErrSourceOutOfRange):
		return "SOURCE_OUT_OF_RANGE", http.StatusBadRequest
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
