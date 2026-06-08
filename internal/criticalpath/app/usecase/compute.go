package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/criticalpath/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/criticalpath/domain"
)

type computeService struct{}

func NewComputeService() in.ComputeCriticalPathUseCase { return computeService{} }

func (computeService) Execute(activities []domain.Activity) (domain.Project, error) {
	sorted, err := domain.Validate(activities)
	if err != nil {
		return domain.Project{}, err
	}
	return domain.Compute(sorted), nil
}
