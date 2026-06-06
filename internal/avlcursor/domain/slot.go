package domain

// CursorSlot is one row of the cursor table.
// Index 0 is the metadata row: LeftIndex = rootIndex, RightIndex = nextFreeSlot.
// Indices 1..capacity-1 are data slots (Key == "" means empty).
type CursorSlot struct {
	Index         int
	Key           string
	LeftIndex     int
	RightIndex    int
	BalanceFactor int
}

// RotationType identifies a rotation performed during an AVL operation.
type RotationType string

const (
	RotateRight        RotationType = "ROTATE_RIGHT"
	RotateLeft         RotationType = "ROTATE_LEFT"
	DoubleRotateRight  RotationType = "DOUBLE_ROTATE_RIGHT"
	DoubleRotateLeft   RotationType = "DOUBLE_ROTATE_LEFT"
)

// InsertResult carries metadata about a completed insert operation.
type InsertResult struct {
	Key                string
	LetterSumKeyValue  int
	PlacedAtIndex      int
	RotationsPerformed []RotationType
}

// DeleteResult carries metadata about a completed delete operation.
type DeleteResult struct {
	Key                string
	LetterSumKeyValue  int
	FreedIndex         int
	RotationsPerformed []RotationType
}
