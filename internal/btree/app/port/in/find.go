package in

import "github.com/afwilto/computer-science-mngr/internal/btree/domain"

// FindKeyUseCase is the inbound port for locating a key in a B-Tree.
type FindKeyUseCase interface {
	Execute(tree domain.BTree, key string) (domain.Path, error)
}
