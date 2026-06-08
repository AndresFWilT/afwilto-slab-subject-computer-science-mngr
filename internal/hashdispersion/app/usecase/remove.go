package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/hashdispersion/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/hashdispersion/domain"
)

type removeService struct{}

func NewRemoveService() in.RemoveUseCase { return removeService{} }

func (s removeService) Execute(table domain.DispersionTable, key int) (domain.DispersionTable, error) {
	return domain.Remove(table, key)
}
