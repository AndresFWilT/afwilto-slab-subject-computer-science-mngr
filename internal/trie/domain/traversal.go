package domain

// TraversalOrder enumerates the supported traversal strategies for the trie.
type TraversalOrder string

const (
	Preorder  TraversalOrder = "PREORDER"
	Inorder   TraversalOrder = "INORDER"
	Postorder TraversalOrder = "POSTORDER"
)

// TraversalResult is the output of a traversal operation.
type TraversalResult struct {
	Order    TraversalOrder
	Sequence []string
}
