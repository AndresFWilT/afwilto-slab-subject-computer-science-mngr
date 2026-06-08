package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/truthtable/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/truthtable/domain"
)

type generateService struct{}

func NewGenerateService() in.GenerateTruthTableUseCase { return generateService{} }

func (generateService) Execute(formula string) (domain.TruthTable, error) {
	return domain.Generate(formula)
}
