package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/chromatic/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/chromatic/domain"
)

type greedyChromaticEstimator struct{}

// NewGreedyChromaticEstimator returns the use case as the inbound port.
func NewGreedyChromaticEstimator() in.EstimateChromaticNumberUseCase {
	return greedyChromaticEstimator{}
}

// Execute runs BFS-order greedy coloring starting at startVertex.
//
// Each vertex receives the lowest color index not used by any already-colored
// neighbor — faithful translation of the legacy darColor logic, replacing the
// i=-1 restart trick with an explicit neighbor-color map.
//
// TODO(chromatic): only vertices reachable from startVertex are colored.
// Disconnected components are not visited (known limitation, matches legacy).
func (e greedyChromaticEstimator) Execute(graph domain.Graph, startVertex int) (domain.ChromaticEstimate, error) {
	n := graph.VertexCount()
	if n == 0 {
		return domain.ChromaticEstimate{}, domain.ErrEmptyGraph
	}
	if startVertex < 0 || startVertex >= n {
		return domain.ChromaticEstimate{}, domain.ErrVertexOutOfRange
	}

	colors := make([]int, n)
	for i := range colors {
		colors[i] = -1
	}
	colorsUsed := 0

	assignColor := func(v int) {
		if colors[v] != -1 {
			return
		}
		neighborColors := make(map[int]bool)
		for _, nb := range graph.Neighbors(v) {
			if colors[nb] != -1 {
				neighborColors[colors[nb]] = true
			}
		}
		for c := 0; ; c++ {
			if !neighborColors[c] {
				colors[v] = c
				if c+1 > colorsUsed {
					colorsUsed = c + 1
				}
				break
			}
		}
	}

	traversalOrder := make([]int, 0, n)
	inQueue := make([]bool, n)
	candidates := make([]int, 0, n)

	assignColor(startVertex)
	traversalOrder = append(traversalOrder, startVertex)
	inQueue[startVertex] = true

	enqueueNeighbors := func(v int) {
		for _, nb := range graph.Neighbors(v) {
			if !inQueue[nb] {
				candidates = append(candidates, nb)
				inQueue[nb] = true
			}
		}
	}

	enqueueNeighbors(startVertex)

	for len(candidates) > 0 {
		current := candidates[0]
		candidates = candidates[1:]
		assignColor(current)
		traversalOrder = append(traversalOrder, current)
		enqueueNeighbors(current)
	}

	vertexColors := make([]domain.VertexColor, len(traversalOrder))
	for i, v := range traversalOrder {
		vertexColors[i] = domain.VertexColor{VertexID: v, ColorIndex: colors[v]}
	}

	return domain.ChromaticEstimate{
		ColorsUsed:     colorsUsed,
		VertexColors:   vertexColors,
		TraversalOrder: traversalOrder,
	}, nil
}
