package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/graphalgo/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/graphalgo/domain"
)

type shortestPathService struct{}

// NewShortestPathService returns the Dijkstra use case as its inbound port.
func NewShortestPathService() in.ComputeShortestPathUseCase {
	return shortestPathService{}
}

func (s shortestPathService) Execute(graph domain.Graph, source int) (domain.ShortestPathResult, error) {
	return domain.ShortestPath(graph, source)
}
