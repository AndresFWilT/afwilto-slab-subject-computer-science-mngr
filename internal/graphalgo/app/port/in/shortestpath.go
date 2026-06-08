package in

import "github.com/afwilto/computer-science-mngr/internal/graphalgo/domain"

// ComputeShortestPathUseCase is the inbound port for Dijkstra's algorithm.
type ComputeShortestPathUseCase interface {
	Execute(graph domain.Graph, source int) (domain.ShortestPathResult, error)
}
