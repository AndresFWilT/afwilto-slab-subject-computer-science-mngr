package domain

import "fmt"

// BucketData is a sparse wire-format bucket used when constructing a table.
type BucketData struct {
	BucketIndex int
	Entries     []Entry
}

// HashTable is the aggregate: a prime modulus plus a dense slice of Chains
// (one Chain per bucket). All mutating methods return a new HashTable.
type HashTable struct {
	modulus PrimeModulus
	chains  []Chain // len == modulus.Value()
}

// NewHashTable creates an empty table with the given modulus.
func NewHashTable(m PrimeModulus) HashTable {
	return HashTable{
		modulus: m,
		chains:  make([]Chain, m.Value()),
	}
}

// NewHashTableFromBuckets populates a table from a sparse bucket list.
// Returns ErrInvalidTable if any bucketIndex is out of range or an entry
// is in the wrong bucket.
func NewHashTableFromBuckets(m PrimeModulus, buckets []BucketData) (HashTable, error) {
	chains := make([]Chain, m.Value())
	for _, b := range buckets {
		if b.BucketIndex < 0 || b.BucketIndex >= m.Value() {
			return HashTable{}, fmt.Errorf("%w: bucketIndex %d out of range for modulus %d",
				ErrInvalidTable, b.BucketIndex, m.Value())
		}
		for _, e := range b.Entries {
			if e.Key < 0 {
				return HashTable{}, ErrInvalidKey
			}
			if e.Key%m.Value() != b.BucketIndex {
				return HashTable{}, fmt.Errorf("%w: key %d belongs in bucket %d, not %d",
					ErrInvalidTable, e.Key, e.Key%m.Value(), b.BucketIndex)
			}
		}
		chains[b.BucketIndex] = Chain{entries: b.Entries}
	}
	return HashTable{modulus: m, chains: chains}, nil
}

func (t HashTable) Modulus() int     { return t.modulus.Value() }
func (t HashTable) Chains() []Chain  { return t.chains }
func (t HashTable) BucketOf(key int) int { return key % t.modulus.Value() }

// Insert adds the entry to its hashed bucket. Returns the updated table and location.
func (t HashTable) Insert(e Entry) (HashTable, Location, error) {
	if e.Key < 0 {
		return t, Location{}, ErrInvalidKey
	}
	idx := t.BucketOf(e.Key)
	updated, err := t.chains[idx].Add(e)
	if err != nil {
		return t, Location{}, err
	}
	loc := Location{BucketIndex: idx, ChainIndex: updated.Len() - 1}
	return t.withChain(idx, updated), loc, nil
}

// Delete removes the entry with the given key. Returns the updated table and the freed location.
func (t HashTable) Delete(key int) (HashTable, Location, error) {
	if key < 0 {
		return t, Location{}, ErrInvalidKey
	}
	idx := t.BucketOf(key)
	updated, chainIdx, err := t.chains[idx].Remove(key)
	if err != nil {
		return t, Location{}, err
	}
	return t.withChain(idx, updated), Location{BucketIndex: idx, ChainIndex: chainIdx}, nil
}

// Find returns the location of the entry without modifying the table.
func (t HashTable) Find(key int) (Location, error) {
	if key < 0 {
		return Location{}, ErrInvalidKey
	}
	idx := t.BucketOf(key)
	chainIdx, found := t.chains[idx].Find(key)
	if !found {
		return Location{}, ErrKeyNotFound
	}
	return Location{BucketIndex: idx, ChainIndex: chainIdx}, nil
}

// withChain returns a new HashTable with the chain at index i replaced.
func (t HashTable) withChain(i int, c Chain) HashTable {
	next := make([]Chain, len(t.chains))
	copy(next, t.chains)
	next[i] = c
	return HashTable{modulus: t.modulus, chains: next}
}
