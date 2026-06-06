package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/hashtable/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/hashtable/domain"
)

type insertEntryService struct{}

func NewInsertEntryService() in.InsertEntryUseCase { return insertEntryService{} }

func (s insertEntryService) Execute(t domain.HashTable, e domain.Entry) (domain.HashTable, domain.Location, error) {
	return t.Insert(e)
}
