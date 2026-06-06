package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/hashtable/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/hashtable/domain"
)

type deleteEntryService struct{}

func NewDeleteEntryService() in.DeleteEntryUseCase { return deleteEntryService{} }

func (s deleteEntryService) Execute(t domain.HashTable, key int) (domain.HashTable, domain.Location, error) {
	return t.Delete(key)
}
