package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/trie/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/trie/domain"
)

type insertWordService struct{}

func NewInsertWordService() in.InsertWordUseCase { return insertWordService{} }

func (s insertWordService) Execute(trie domain.Trie, word domain.Word, translation string) (domain.Trie, []string, error) {
	return trie.Insert(word, translation)
}
