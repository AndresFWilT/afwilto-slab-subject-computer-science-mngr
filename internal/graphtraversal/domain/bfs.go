package domain

// BFS performs breadth-first search from source using a FIFO queue.
// Builds the spanning tree inline: each discovered vertex becomes a child of
// its discoverer in O(1) via nodeMap lookup. O(V+E).
func BFS(graph DirectedGraph, source int) (TraversalResult, error) {
	n := graph.VertexCount()
	if n == 0 {
		return TraversalResult{}, ErrEmptyGraph
	}
	if source < 0 || source >= n {
		return TraversalResult{}, ErrSourceOutOfRange
	}

	visited := make([]bool, n)
	nodeMap := make(map[int]*treeBuilder, n)

	root := &treeBuilder{vertex: source}
	nodeMap[source] = root
	visited[source] = true

	queue := []int{source}
	var order []int
	var edges []TraversalEdge

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		order = append(order, u)

		for _, v := range graph.Neighbors(u) {
			if !visited[v] {
				visited[v] = true
				child := &treeBuilder{vertex: v}
				nodeMap[v] = child
				nodeMap[u].children = append(nodeMap[u].children, child)
				edges = append(edges, TraversalEdge{From: u, To: v})
				queue = append(queue, v)
			}
		}
	}

	return TraversalResult{
		Algorithm:         "BFS",
		Source:            source,
		TraversalOrder:    order,
		SpanningTree:      root.toSpanningTree(),
		SpanningTreeEdges: edges,
	}, nil
}
