package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/lcrs/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/lcrs/domain"
)

type shortestPathService struct{}

func NewShortestPathService() in.FindShortestLeafPathUseCase { return shortestPathService{} }

func (s shortestPathService) Execute(nary domain.NaryTree) (domain.PathResult, error) {
	if err := nary.Validate(); err != nil {
		return domain.PathResult{}, err
	}
	return domain.FindShortestLeafPath(nary)
}
