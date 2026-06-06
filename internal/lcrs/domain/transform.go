package domain

// NaryToBinary converts an N-ary tree to its LCRS binary representation.
// Rule: first child → left pointer; subsequent children → right chain of first child.
// O(n) single-pass recursive transformation.
func NaryToBinary(nary NaryTree) BinaryTree {
	nodeMap := nary.NodeMap()
	root := convertNode(nary.Root, 0, nodeMap)
	return BinaryTree{Root: root}
}

func convertNode(label rune, weight int, nodeMap map[rune]NaryNode) *BinaryNode {
	node := &BinaryNode{Label: label, Weight: weight}
	naryNode := nodeMap[label]
	if len(naryNode.Children) == 0 {
		return node
	}

	// First child becomes left.
	first := naryNode.Children[0]
	node.Left = convertNode(first.Label, first.Weight, nodeMap)

	// Remaining children form the right chain of the first child.
	current := node.Left
	for _, child := range naryNode.Children[1:] {
		sibling := convertNode(child.Label, child.Weight, nodeMap)
		current.Right = sibling
		current = sibling
	}

	return node
}
