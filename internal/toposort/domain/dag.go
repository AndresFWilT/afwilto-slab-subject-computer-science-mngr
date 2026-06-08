package domain

import "fmt"

const MaxVertices = 30

// DAG is an immutable directed graph used for topological sorting.
// Acyclicity is NOT validated here — KahnsSort detects cycles during sorting.
type DAG struct {
	vertexCount int
	adj         [][]int
}

// NewDAG constructs and validates a DAG from a vertex count and adjacency map.
// Validates: vertices in range, no self-loops. Does not validate acyclicity.
func NewDAG(vertexCount int, adjacency map[int][]int) (DAG, error) {
	if vertexCount == 0 {
		return DAG{}, ErrEmptyGraph
	}
	if vertexCount > MaxVertices {
		return DAG{}, fmt.Errorf("%w: vertex count %d exceeds maximum %d", ErrInvalidAdjacency, vertexCount, MaxVertices)
	}

	adj := make([][]int, vertexCount)
	for u, neighbors := range adjacency {
		if u < 0 || u >= vertexCount {
			return DAG{}, fmt.Errorf("%w: vertex %d is out of range", ErrInvalidAdjacency, u)
		}
		for _, v := range neighbors {
			if v < 0 || v >= vertexCount {
				return DAG{}, fmt.Errorf("%w: neighbor %d of vertex %d is out of range", ErrInvalidAdjacency, v, u)
			}
			if v == u {
				return DAG{}, fmt.Errorf("%w: self-loop at vertex %d", ErrInvalidAdjacency, u)
			}
		}
		cp := make([]int, len(neighbors))
		copy(cp, neighbors)
		adj[u] = cp
	}

	return DAG{vertexCount: vertexCount, adj: adj}, nil
}

func (g DAG) VertexCount() int      { return g.vertexCount }
func (g DAG) Neighbors(u int) []int { return g.adj[u] }
