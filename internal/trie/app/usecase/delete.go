package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/trie/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/trie/domain"
)

type deleteWordService struct{}

func NewDeleteWordService() in.DeleteWordUseCase { return deleteWordService{} }

func (s deleteWordService) Execute(trie domain.Trie, word domain.Word) (domain.Trie, []string, error) {
	return trie.Delete(word)
}
