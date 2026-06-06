package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/btree/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/btree/domain"
)

type findKeyService struct{}

// NewFindKeyService returns the find use case as its inbound port.
func NewFindKeyService() in.FindKeyUseCase { return findKeyService{} }

func (s findKeyService) Execute(tree domain.BTree, key string) (domain.Path, error) {
	return tree.Find(key)
}
