package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/hashtable/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/hashtable/domain"
)

type findEntryService struct{}

func NewFindEntryService() in.FindEntryUseCase { return findEntryService{} }

func (s findEntryService) Execute(t domain.HashTable, key int) (domain.Location, error) {
	return t.Find(key)
}
