package in

import "github.com/afwilto/computer-science-mngr/internal/truthtable/domain"

// GenerateTruthTableUseCase is the single use case for this bounded context.
type GenerateTruthTableUseCase interface {
	Execute(formula string) (domain.TruthTable, error)
}
