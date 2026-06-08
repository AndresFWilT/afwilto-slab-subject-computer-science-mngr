package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/hashdispersion/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/hashdispersion/domain"
)

type searchService struct{}

func NewSearchService() in.SearchUseCase { return searchService{} }

func (s searchService) Execute(table domain.DispersionTable, key int) domain.SearchResult {
	return domain.Search(table, key)
}
