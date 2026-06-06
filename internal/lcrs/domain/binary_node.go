package domain

// BinaryNode is a node in the LCRS binary tree.
// Left = first child in the original N-ary tree.
// Right = next sibling in the original N-ary tree.
// Weight = cost of the edge from the N-ary parent to this node.
type BinaryNode struct {
	Label  rune
	Weight int
	Left   *BinaryNode
	Right  *BinaryNode
}

// IsNaryLeaf returns true when this node had no children in the original N-ary tree
// (i.e. no Left pointer). A node may still have a Right sibling.
func (n *BinaryNode) IsNaryLeaf() bool {
	return n != nil && n.Left == nil
}
