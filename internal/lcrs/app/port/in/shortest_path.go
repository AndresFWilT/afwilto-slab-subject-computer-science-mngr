package in

import "github.com/afwilto/computer-science-mngr/internal/lcrs/domain"

// FindShortestLeafPathUseCase finds the leaf with minimum root-to-leaf weight sum.
type FindShortestLeafPathUseCase interface {
	Execute(nary domain.NaryTree) (domain.PathResult, error)
}
