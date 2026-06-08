package in

import "github.com/afwilto/computer-science-mngr/internal/criticalpath/domain"

// ComputeCriticalPathUseCase is the single use case for this bounded context.
type ComputeCriticalPathUseCase interface {
	Execute(activities []domain.Activity) (domain.Project, error)
}
