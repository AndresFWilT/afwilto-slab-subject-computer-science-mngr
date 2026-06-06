package domain

// TraversalOrder enumerates the supported traversal strategies for the binary tree.
type TraversalOrder string

const (
	TraversalPreorder  TraversalOrder = "PREORDER"
	TraversalInorder   TraversalOrder = "INORDER"
	TraversalPostorder TraversalOrder = "POSTORDER"
	TraversalBFS       TraversalOrder = "BFS"
)

// TraversalStep is one node visit in a traversal sequence.
type TraversalStep struct {
	Label  rune
	Weight int
}

// TraversalResult is the output of a traversal operation.
type TraversalResult struct {
	Order    TraversalOrder
	Sequence []TraversalStep
}

// TraverseBinaryTree traverses the LCRS binary tree in the specified order.
func TraverseBinaryTree(tree BinaryTree, order TraversalOrder) (TraversalResult, error) {
	var seq []TraversalStep
	switch order {
	case TraversalPreorder:
		preorder(tree.Root, &seq)
	case TraversalInorder:
		inorder(tree.Root, &seq)
	case TraversalPostorder:
		postorder(tree.Root, &seq)
	case TraversalBFS:
		bfs(tree.Root, &seq)
	default:
		return TraversalResult{}, ErrInvalidTreeStructure
	}
	return TraversalResult{Order: order, Sequence: seq}, nil
}

func preorder(n *BinaryNode, seq *[]TraversalStep) {
	if n == nil {
		return
	}
	*seq = append(*seq, TraversalStep{Label: n.Label, Weight: n.Weight})
	preorder(n.Left, seq)
	preorder(n.Right, seq)
}

func inorder(n *BinaryNode, seq *[]TraversalStep) {
	if n == nil {
		return
	}
	inorder(n.Left, seq)
	*seq = append(*seq, TraversalStep{Label: n.Label, Weight: n.Weight})
	inorder(n.Right, seq)
}

func postorder(n *BinaryNode, seq *[]TraversalStep) {
	if n == nil {
		return
	}
	postorder(n.Left, seq)
	postorder(n.Right, seq)
	*seq = append(*seq, TraversalStep{Label: n.Label, Weight: n.Weight})
}

func bfs(root *BinaryNode, seq *[]TraversalStep) {
	if root == nil {
		return
	}
	queue := []*BinaryNode{root}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		*seq = append(*seq, TraversalStep{Label: node.Label, Weight: node.Weight})
		if node.Left != nil {
			queue = append(queue, node.Left)
		}
		if node.Right != nil {
			queue = append(queue, node.Right)
		}
	}
}
