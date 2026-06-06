package domain

// HuffmanNode is a node in the Huffman binary tree.
// Symbol is nil for internal nodes. Leaves have Symbol set.
// MinSymbol is the smallest rune in the subtree; used only for deterministic
// tie-breaking during tree construction and not part of the public result.
type HuffmanNode struct {
	Symbol    *rune
	Frequency int
	MinSymbol rune // smallest symbol in subtree; for deterministic tie-breaking
	Left      *HuffmanNode
	Right     *HuffmanNode
}

// IsLeaf reports whether this node is a leaf (has a symbol).
func (n *HuffmanNode) IsLeaf() bool { return n != nil && n.Symbol != nil }
