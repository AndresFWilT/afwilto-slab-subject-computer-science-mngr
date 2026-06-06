package domain

import "fmt"

// MaxVertices caps input size: well above any educational use case,
// low enough to prevent abuse of the O(V²) algorithm.
const MaxVertices = 64

// AdjacencyMatrix is an immutable, validated n×n symmetric 0/1 matrix
// representing an undirected simple graph (no self-loops).
type AdjacencyMatrix struct {
	n    int
	data [][]int
}

// NewAdjacencyMatrix validates and constructs an AdjacencyMatrix.
func NewAdjacencyMatrix(raw [][]int) (AdjacencyMatrix, error) {
	n := len(raw)
	if n == 0 {
		return AdjacencyMatrix{}, ErrEmptyGraph
	}
	if n > MaxVertices {
		return AdjacencyMatrix{}, fmt.Errorf("%w: got %d, max is %d", ErrInvalidMatrix, n, MaxVertices)
	}

	for i, row := range raw {
		if len(row) != n {
			return AdjacencyMatrix{}, fmt.Errorf("%w: row %d has length %d, expected %d", ErrInvalidMatrix, i, len(row), n)
		}
		for j, v := range row {
			if v != 0 && v != 1 {
				return AdjacencyMatrix{}, fmt.Errorf("%w: value at [%d][%d] is %d", ErrInvalidMatrix, i, j, v)
			}
			if i == j && v != 0 {
				return AdjacencyMatrix{}, fmt.Errorf("%w: diagonal [%d][%d] must be 0", ErrInvalidMatrix, i, j)
			}
		}
	}

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if raw[i][j] != raw[j][i] {
				return AdjacencyMatrix{}, fmt.Errorf("%w: [%d][%d]=%d but [%d][%d]=%d",
					ErrAsymmetricMatrix, i, j, raw[i][j], j, i, raw[j][i])
			}
		}
	}

	data := make([][]int, n)
	for i, row := range raw {
		cp := make([]int, n)
		copy(cp, row)
		data[i] = cp
	}
	return AdjacencyMatrix{n: n, data: data}, nil
}

func (m AdjacencyMatrix) Size() int       { return m.n }
func (m AdjacencyMatrix) At(i, j int) int { return m.data[i][j] }

// Graph is a vertex set (0…n-1) backed by an AdjacencyMatrix.
type Graph struct {
	matrix AdjacencyMatrix
}

func NewGraph(matrix AdjacencyMatrix) Graph { return Graph{matrix: matrix} }

func (g Graph) VertexCount() int { return g.matrix.Size() }

// Neighbors returns the ids of all vertices adjacent to vertexID.
func (g Graph) Neighbors(vertexID int) []int {
	n := g.matrix.Size()
	out := make([]int, 0, n)
	for j := 0; j < n; j++ {
		if g.matrix.At(vertexID, j) == 1 {
			out = append(out, j)
		}
	}
	return out
}
