package domain

// DFS performs depth-first search from source using an explicit stack (iterative
// to avoid stack overflow on deep graphs). Builds the spanning tree inline via
// nodeMap. O(V+E). Neighbors are pushed in reverse order so the first neighbor
// in the adjacency list is explored first, matching recursive DFS order.
func DFS(graph DirectedGraph, source int) (TraversalResult, error) {
	n := graph.VertexCount()
	if n == 0 {
		return TraversalResult{}, ErrEmptyGraph
	}
	if source < 0 || source >= n {
		return TraversalResult{}, ErrSourceOutOfRange
	}

	type stackItem struct {
		vertex int
		parent int // -1 for root
	}

	visited := make([]bool, n)
	nodeMap := make(map[int]*treeBuilder, n)

	root := &treeBuilder{vertex: source}
	nodeMap[source] = root

	stack := []stackItem{{vertex: source, parent: -1}}
	var order []int
	var edges []TraversalEdge

	for len(stack) > 0 {
		item := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		u, parent := item.vertex, item.parent

		if visited[u] {
			continue
		}
		visited[u] = true
		order = append(order, u)

		if parent != -1 {
			// Create tree node and attach to parent. nodeMap[parent] always exists
			// because we pop and mark parent before pushing its children.
			child := &treeBuilder{vertex: u}
			nodeMap[u] = child
			nodeMap[parent].children = append(nodeMap[parent].children, child)
			edges = append(edges, TraversalEdge{From: parent, To: u})
		}

		neighbors := graph.Neighbors(u)
		for i := len(neighbors) - 1; i >= 0; i-- {
			if !visited[neighbors[i]] {
				stack = append(stack, stackItem{vertex: neighbors[i], parent: u})
			}
		}
	}

	return TraversalResult{
		Algorithm:         "DFS",
		Source:            source,
		TraversalOrder:    order,
		SpanningTree:      root.toSpanningTree(),
		SpanningTreeEdges: edges,
	}, nil
}
