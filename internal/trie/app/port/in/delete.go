package in

import "github.com/afwilto/computer-science-mngr/internal/trie/domain"

// DeleteWordUseCase removes a word from the trie.
type DeleteWordUseCase interface {
	Execute(trie domain.Trie, word domain.Word) (domain.Trie, []string, error)
}
