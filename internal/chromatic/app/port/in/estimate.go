package in

import "github.com/afwilto/computer-science-mngr/internal/chromatic/domain"

// EstimateChromaticNumberUseCase is the inbound port for the greedy chromatic estimator.
type EstimateChromaticNumberUseCase interface {
	Execute(graph domain.Graph, startVertex int) (domain.ChromaticEstimate, error)
}
