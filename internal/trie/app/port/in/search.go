package in

import "github.com/afwilto/computer-science-mngr/internal/trie/domain"

// SearchPrefixUseCase finds all words with the given prefix.
type SearchPrefixUseCase interface {
	Execute(trie domain.Trie, prefix string) (domain.SearchResult, error)
}
