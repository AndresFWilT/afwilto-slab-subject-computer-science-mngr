package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/graphalgo/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/graphalgo/domain"
)

type mstService struct{}

// NewMSTService returns the Prim MST use case as its inbound port.
func NewMSTService() in.ComputeMSTUseCase {
	return mstService{}
}

func (s mstService) Execute(graph domain.Graph) (domain.MSTResult, error) {
	return domain.MinimumSpanningTree(graph)
}
