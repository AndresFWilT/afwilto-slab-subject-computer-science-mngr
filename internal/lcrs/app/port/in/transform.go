package in

import "github.com/afwilto/computer-science-mngr/internal/lcrs/domain"

// TransformUseCase converts a validated N-ary tree to its LCRS binary representation.
type TransformUseCase interface {
	Execute(nary domain.NaryTree) (domain.BinaryTree, error)
}
