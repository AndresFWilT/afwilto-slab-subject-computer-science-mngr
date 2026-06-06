package in

import "github.com/afwilto/computer-science-mngr/internal/hashtable/domain"

// DeleteEntryUseCase is the inbound port for removing a key from a hash table.
type DeleteEntryUseCase interface {
	Execute(table domain.HashTable, key int) (domain.HashTable, domain.Location, error)
}
