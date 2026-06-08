package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/graphalgo/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/graphalgo/domain"
)

type kruskalMSTService struct{}

// NewKruskalMSTService returns the Kruskal use case as its inbound port.
func NewKruskalMSTService() in.ComputeKruskalMSTUseCase {
	return kruskalMSTService{}
}

func (s kruskalMSTService) Execute(graph domain.Graph) (domain.MSTResult, error) {
	return domain.KruskalMST(graph)
}
