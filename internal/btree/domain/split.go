package domain

// NodeSplit is the value object returned when a node overflows and must be split.
// PromotedKey is pushed up into the parent; Left and Right are the two halves.
type NodeSplit struct {
	PromotedKey string
	Left        BTreeNode
	Right       BTreeNode
}
