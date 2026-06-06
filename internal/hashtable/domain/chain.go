package domain

// Chain is an immutable ordered list of entries that hashed to the same bucket.
// All mutating methods return a new Chain — the receiver is never modified.
type Chain struct {
	entries []Entry
}

// Add appends e to the chain. Returns ErrKeyExists if the key is already present.
func (c Chain) Add(e Entry) (Chain, error) {
	for _, existing := range c.entries {
		if existing.Key == e.Key {
			return Chain{}, ErrKeyExists
		}
	}
	next := make([]Entry, len(c.entries)+1)
	copy(next, c.entries)
	next[len(c.entries)] = e
	return Chain{entries: next}, nil
}

// Remove deletes the entry with the given key and returns the updated chain and
// its former chain index. Returns ErrKeyNotFound if absent.
func (c Chain) Remove(key int) (Chain, int, error) {
	for i, e := range c.entries {
		if e.Key == key {
			next := make([]Entry, 0, len(c.entries)-1)
			next = append(next, c.entries[:i]...)
			next = append(next, c.entries[i+1:]...)
			return Chain{entries: next}, i, nil
		}
	}
	return c, -1, ErrKeyNotFound
}

// Find returns the chain index of the entry with the given key, or -1 and false.
func (c Chain) Find(key int) (int, bool) {
	for i, e := range c.entries {
		if e.Key == key {
			return i, true
		}
	}
	return -1, false
}

func (c Chain) Len() int         { return len(c.entries) }
func (c Chain) Entries() []Entry { return c.entries }
