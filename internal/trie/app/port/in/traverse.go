package in

import "github.com/afwilto/computer-science-mngr/internal/trie/domain"

// TraverseUseCase traverses the trie in the specified order.
type TraverseUseCase interface {
	Execute(trie domain.Trie, order domain.TraversalOrder) (domain.TraversalResult, error)
}
