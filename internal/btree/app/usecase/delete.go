package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/btree/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/btree/domain"
)

type deleteKeyService struct{}

// NewDeleteKeyService returns the delete use case as its inbound port.
func NewDeleteKeyService() in.DeleteKeyUseCase { return deleteKeyService{} }

func (s deleteKeyService) Execute(tree domain.BTree, key string) (domain.BTree, domain.Path, error) {
	return tree.Delete(key)
}
