package in

import "github.com/afwilto/computer-science-mngr/internal/btree/domain"

// InsertKeyUseCase is the inbound port for inserting a key into a B-Tree.
type InsertKeyUseCase interface {
	Execute(tree domain.BTree, key string) (domain.BTree, domain.Path, error)
}
