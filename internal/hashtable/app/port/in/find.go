package in

import "github.com/afwilto/computer-science-mngr/internal/hashtable/domain"

// FindEntryUseCase is the inbound port for locating a key in a hash table.
type FindEntryUseCase interface {
	Execute(table domain.HashTable, key int) (domain.Location, error)
}
