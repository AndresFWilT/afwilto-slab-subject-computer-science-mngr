package in

import "github.com/afwilto/computer-science-mngr/internal/trie/domain"

// InsertWordUseCase inserts a word and its translation into the trie.
type InsertWordUseCase interface {
	Execute(trie domain.Trie, word domain.Word, translation string) (domain.Trie, []string, error)
}
