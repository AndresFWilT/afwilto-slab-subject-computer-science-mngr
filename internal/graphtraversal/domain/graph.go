package domain

import "fmt"

// MaxVertices caps input size for educational use.
const MaxVertices = 30

// DirectedGraph is an immutable directed unweighted graph backed by an adjacency list.
// 0-indexed vertices. Each adj[u] holds the list of vertices u points to.
type DirectedGraph struct {
	vertexCount int
	adj         [][]int
}

// NewDirectedGraph constructs and validates a DirectedGraph from a vertex count
// and adjacency map (vertex → list of neighbor vertex IDs, all 0-indexed).
func NewDirectedGraph(vertexCount int, adjacency map[int][]int) (DirectedGraph, error) {
	if vertexCount == 0 {
		return DirectedGraph{}, ErrEmptyGraph
	}
	if vertexCount > MaxVertices {
		return DirectedGraph{}, fmt.Errorf("%w: got %d, max %d", ErrInvalidAdjacency, vertexCount, MaxVertices)
	}

	adj := make([][]int, vertexCount)
	for u, neighbors := range adjacency {
		if u < 0 || u >= vertexCount {
			return DirectedGraph{}, fmt.Errorf("%w: vertex %d is out of range", ErrInvalidAdjacency, u)
		}
		for _, v := range neighbors {
			if v < 0 || v >= vertexCount {
				return DirectedGraph{}, fmt.Errorf("%w: neighbor %d of vertex %d is out of range", ErrInvalidAdjacency, v, u)
			}
			if v == u {
				return DirectedGraph{}, fmt.Errorf("%w: self-loop at vertex %d", ErrInvalidAdjacency, u)
			}
		}
		cp := make([]int, len(neighbors))
		copy(cp, neighbors)
		adj[u] = cp
	}

	return DirectedGraph{vertexCount: vertexCount, adj: adj}, nil
}

func (g DirectedGraph) VertexCount() int      { return g.vertexCount }
func (g DirectedGraph) Neighbors(u int) []int { return g.adj[u] }
