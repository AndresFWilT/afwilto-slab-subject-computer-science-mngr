package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/btree/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/btree/domain"
)

type insertKeyService struct{}

// NewInsertKeyService returns the insert use case as its inbound port.
func NewInsertKeyService() in.InsertKeyUseCase { return insertKeyService{} }

func (s insertKeyService) Execute(tree domain.BTree, key string) (domain.BTree, domain.Path, error) {
	return tree.Insert(key)
}
