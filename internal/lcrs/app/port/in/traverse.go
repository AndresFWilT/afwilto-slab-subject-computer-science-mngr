package in

import "github.com/afwilto/computer-science-mngr/internal/lcrs/domain"

// TraverseBinaryTreeUseCase traverses the LCRS binary tree in the specified order.
type TraverseBinaryTreeUseCase interface {
	Execute(tree domain.BinaryTree, order domain.TraversalOrder) (domain.TraversalResult, error)
}
