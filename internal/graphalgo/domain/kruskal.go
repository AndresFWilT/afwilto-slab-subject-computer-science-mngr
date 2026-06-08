package domain

import "sort"

// KruskalMST computes the MST using Kruskal's algorithm with Union-Find.
// Sorts all edges by weight once, then greedily adds edges that join two
// different components. O(E log E) for sorting; union-find steps are near O(1).
//
// Returns ErrDisconnectedGraph if the graph has more than one vertex and not
// all vertices can be connected. Returns the same MSTResult shape as Prim.
func KruskalMST(graph Graph) (MSTResult, error) {
	n := graph.VertexCount()
	if n == 0 {
		return MSTResult{}, ErrEmptyGraph
	}

	// Collect unique undirected edges from the upper triangle of the adjacency matrix.
	var allEdges []Edge
	for u := 0; u < n; u++ {
		for _, e := range graph.Neighbors(u) {
			if e.To > u {
				allEdges = append(allEdges, e)
			}
		}
	}

	sort.Slice(allEdges, func(i, j int) bool {
		return allEdges[i].Weight < allEdges[j].Weight
	})

	uf := NewUnionFind(n)
	var mstEdges []Edge
	totalWeight := 0

	for _, e := range allEdges {
		if uf.Union(e.From, e.To) {
			mstEdges = append(mstEdges, e)
			totalWeight += e.Weight
			if len(mstEdges) == n-1 {
				break // MST complete — early exit
			}
		}
	}

	if n > 1 && len(mstEdges) < n-1 {
		return MSTResult{}, ErrDisconnectedGraph
	}

	return MSTResult{Edges: mstEdges, TotalWeight: totalWeight}, nil
}
