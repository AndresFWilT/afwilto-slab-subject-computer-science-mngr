package domain

// Entry is a key-value pair to insert into the hash table.
type Entry struct {
	Key   int
	Value string
}

// Slot is a single cell in the data array. Position is 1-indexed.
// NextCursor is overloaded: for occupied slots it is the next slot in the
// bucket's chain (0 = end); for empty slots it is the next free slot.
type Slot struct {
	Position   int
	Key        int
	Value      string
	NextCursor int
}

// BucketHead represents one active bucket in the hash table.
type BucketHead struct {
	Module       int   // key % modulus
	HeadPosition int   // 1-indexed position of first slot in chain
	Chain        []int // keys in chain order (display only)
}

// DispersionTable is the complete, self-contained hash table state.
// The full state is included in every request/response (stateless design).
type DispersionTable struct {
	Modulus       int
	BucketHeads   []BucketHead
	DataArray     []Slot
	NextAvailable int // 1-indexed position of first free slot (0 = full)
	Capacity      int
}

// SearchResult is the output of a search operation.
type SearchResult struct {
	Found         bool
	BucketModule  int
	TraversalPath []int // sequence of positions visited during chain walk
	SlotPosition  int   // position of found slot (0 if not found)
}
