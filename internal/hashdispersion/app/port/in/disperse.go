package in

import "github.com/afwilto/computer-science-mngr/internal/hashdispersion/domain"

// DisperseUseCase builds a new DispersionTable from entries + modulus.
type DisperseUseCase interface {
	Execute(modulus int, entries []domain.Entry) (domain.DispersionTable, error)
}

// RemoveUseCase removes a key from an existing table.
type RemoveUseCase interface {
	Execute(table domain.DispersionTable, key int) (domain.DispersionTable, error)
}

// SearchUseCase searches for a key in an existing table.
type SearchUseCase interface {
	Execute(table domain.DispersionTable, key int) domain.SearchResult
}
