package domain

// Location identifies where within the table an operation touched an entry.
type Location struct {
	BucketIndex int
	ChainIndex  int
}
