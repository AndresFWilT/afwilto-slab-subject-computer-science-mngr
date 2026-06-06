package in

import "github.com/afwilto/computer-science-mngr/internal/hashtable/domain"

// InsertEntryUseCase is the inbound port for inserting an entry into a hash table.
type InsertEntryUseCase interface {
	Execute(table domain.HashTable, entry domain.Entry) (domain.HashTable, domain.Location, error)
}
