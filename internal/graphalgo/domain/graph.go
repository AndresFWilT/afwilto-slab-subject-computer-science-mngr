package domain

import "fmt"

// MaxVertices caps input size for educational use.
const MaxVertices = 50

// maxInt is the sentinel for "unreachable" distances in the algorithm outputs.
const maxInt = int(^uint(0) >> 1)

// Graph is an immutable weighted undirected graph backed by an adjacency matrix.
// Weight 0 means no edge. Built from an explicit edge list via NewGraph.
type Graph struct {
	vertexCount int
	adj         [][]int
}

// NewGraph constructs and validates a Graph from a vertex count and edge list.
func NewGraph(vertexCount int, edges []Edge) (Graph, error) {
	if vertexCount == 0 {
		return Graph{}, ErrEmptyGraph
	}
	if vertexCount > MaxVertices {
		return Graph{}, fmt.Errorf("%w: got %d, max %d", ErrVertexOutOfRange, vertexCount, MaxVertices)
	}

	adj := make([][]int, vertexCount)
	for i := range adj {
		adj[i] = make([]int, vertexCount)
	}

	for _, e := range edges {
		if e.From < 0 || e.From >= vertexCount || e.To < 0 || e.To >= vertexCount {
			return Graph{}, fmt.Errorf("%w: edge (%d→%d) references non-existent vertex", ErrVertexOutOfRange, e.From, e.To)
		}
		if e.Weight <= 0 {
			return Graph{}, fmt.Errorf("%w: edge (%d→%d) has weight %d", ErrInvalidWeight, e.From, e.To, e.Weight)
		}
		adj[e.From][e.To] = e.Weight
		adj[e.To][e.From] = e.Weight
	}

	return Graph{vertexCount: vertexCount, adj: adj}, nil
}

func (g Graph) VertexCount() int { return g.vertexCount }

// Weight returns the weight of the edge between u and v, or 0 if no edge.
func (g Graph) Weight(u, v int) int { return g.adj[u][v] }

// Neighbors returns all vertices adjacent to u with their edge weights.
func (g Graph) Neighbors(u int) []Edge {
	var out []Edge
	for v := 0; v < g.vertexCount; v++ {
		if g.adj[u][v] > 0 {
			out = append(out, Edge{From: u, To: v, Weight: g.adj[u][v]})
		}
	}
	return out
}
