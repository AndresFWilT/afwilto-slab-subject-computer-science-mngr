package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/trie/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/trie/domain"
)

type traverseService struct{}

func NewTraverseService() in.TraverseUseCase { return traverseService{} }

func (s traverseService) Execute(trie domain.Trie, order domain.TraversalOrder) (domain.TraversalResult, error) {
	return trie.Traverse(order)
}
