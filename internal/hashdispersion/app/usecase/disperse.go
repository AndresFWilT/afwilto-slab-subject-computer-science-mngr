package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/hashdispersion/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/hashdispersion/domain"
)

type disperseService struct{}

func NewDisperseService() in.DisperseUseCase { return disperseService{} }

func (s disperseService) Execute(modulus int, entries []domain.Entry) (domain.DispersionTable, error) {
	return domain.Disperse(modulus, entries)
}
