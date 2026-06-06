package domain

// NodeSnapshot is an immutable, serialisable view of a single tree node.
// It is a value object — no identity, no behaviour.
type NodeSnapshot struct {
	Key   int           `json:"key"`
	Color string        `json:"color"` // "red" | "black"
	Left  *NodeSnapshot `json:"left,omitempty"`
	Right *NodeSnapshot `json:"right,omitempty"`
}
