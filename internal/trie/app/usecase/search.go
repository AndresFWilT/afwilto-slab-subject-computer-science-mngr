package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/trie/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/trie/domain"
)

type searchPrefixService struct{}

func NewSearchPrefixService() in.SearchPrefixUseCase { return searchPrefixService{} }

func (s searchPrefixService) Execute(trie domain.Trie, prefix string) (domain.SearchResult, error) {
	return trie.SearchPrefix(prefix), nil
}
