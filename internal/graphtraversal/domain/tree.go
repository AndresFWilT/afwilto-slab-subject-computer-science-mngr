package domain

// SpanningTreeNode is a node in the BFS/DFS spanning tree.
// Children are ordered by discovery time.
type SpanningTreeNode struct {
	Vertex   int
	Children []SpanningTreeNode
}

// TraversalEdge is a directed discovery edge in the spanning tree.
type TraversalEdge struct {
	From int
	To   int
}

// TraversalResult is the output of BFS or DFS.
type TraversalResult struct {
	Algorithm         string
	Source            int
	TraversalOrder    []int
	SpanningTree      SpanningTreeNode
	SpanningTreeEdges []TraversalEdge
}

// treeBuilder is an internal mutable tree used during traversal.
// Converted to the immutable SpanningTreeNode at the end of each traversal.
type treeBuilder struct {
	vertex   int
	children []*treeBuilder
}

func (b *treeBuilder) toSpanningTree() SpanningTreeNode {
	children := make([]SpanningTreeNode, len(b.children))
	for i, c := range b.children {
		children[i] = c.toSpanningTree()
	}
	return SpanningTreeNode{Vertex: b.vertex, Children: children}
}
