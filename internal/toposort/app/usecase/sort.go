package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/toposort/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/toposort/domain"
)

type sortService struct{}

func NewSortService() in.TopologicalSortUseCase { return sortService{} }

func (s sortService) Execute(dag domain.DAG) (domain.TopologicalResult, error) {
	return domain.KahnsSort(dag)
}
