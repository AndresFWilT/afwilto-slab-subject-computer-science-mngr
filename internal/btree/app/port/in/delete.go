package in

import "github.com/afwilto/computer-science-mngr/internal/btree/domain"

// DeleteKeyUseCase is the inbound port for removing a key from a B-Tree.
type DeleteKeyUseCase interface {
	Execute(tree domain.BTree, key string) (domain.BTree, domain.Path, error)
}
