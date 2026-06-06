package domain

// Entry is an immutable value object: an integer key paired with a human-readable label.
type Entry struct {
	Key   int
	Label string
}
