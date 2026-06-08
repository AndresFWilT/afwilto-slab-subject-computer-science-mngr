package in

import "github.com/afwilto/computer-science-mngr/internal/graphalgo/domain"

// ComputeMSTUseCase is the inbound port for Prim's MST algorithm.
type ComputeMSTUseCase interface {
	Execute(graph domain.Graph) (domain.MSTResult, error)
}
