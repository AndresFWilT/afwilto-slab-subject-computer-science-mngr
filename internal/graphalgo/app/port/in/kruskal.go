package in

import "github.com/afwilto/computer-science-mngr/internal/graphalgo/domain"

// ComputeKruskalMSTUseCase is the inbound port for Kruskal's MST algorithm.
type ComputeKruskalMSTUseCase interface {
	Execute(graph domain.Graph) (domain.MSTResult, error)
}
