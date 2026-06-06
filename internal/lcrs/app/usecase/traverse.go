package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/lcrs/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/lcrs/domain"
)

type traverseService struct{}

func NewTraverseService() in.TraverseBinaryTreeUseCase { return traverseService{} }

func (s traverseService) Execute(tree domain.BinaryTree, order domain.TraversalOrder) (domain.TraversalResult, error) {
	return domain.TraverseBinaryTree(tree, order)
}
