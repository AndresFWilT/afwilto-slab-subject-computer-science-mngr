package domain

import "container/heap"

// MSTResult is the output of Prim's algorithm.
type MSTResult struct {
	Edges       []Edge
	TotalWeight int
}

// MinimumSpanningTree computes the MST using Prim's algorithm with a min-priority
// queue. O((V+E) log V). Returns ErrDisconnectedGraph if any vertex is unreachable.
func MinimumSpanningTree(graph Graph) (MSTResult, error) {
	n := graph.VertexCount()
	if n == 0 {
		return MSTResult{}, ErrEmptyGraph
	}

	inMST := make([]bool, n)
	key := make([]int, n)
	parentV := make([]int, n)
	for i := range key {
		key[i] = maxInt
		parentV[i] = -1
	}
	key[0] = 0

	pq := &primHeap{{weight: 0, vertex: 0}}
	heap.Init(pq)

	var edges []Edge
	totalWeight := 0

	for pq.Len() > 0 {
		curr := heap.Pop(pq).(*primItem)
		u := curr.vertex
		if inMST[u] {
			continue
		}
		inMST[u] = true

		if parentV[u] != -1 {
			w := graph.Weight(parentV[u], u)
			edges = append(edges, Edge{From: parentV[u], To: u, Weight: w})
			totalWeight += w
		}

		for _, e := range graph.Neighbors(u) {
			v := e.To
			if !inMST[v] && e.Weight < key[v] {
				key[v] = e.Weight
				parentV[v] = u
				heap.Push(pq, &primItem{weight: e.Weight, vertex: v})
			}
		}
	}

	for i := 0; i < n; i++ {
		if !inMST[i] {
			return MSTResult{}, ErrDisconnectedGraph
		}
	}

	return MSTResult{Edges: edges, TotalWeight: totalWeight}, nil
}

type primItem struct {
	weight int
	vertex int
}

type primHeap []*primItem

func (h primHeap) Len() int            { return len(h) }
func (h primHeap) Less(i, j int) bool  { return h[i].weight < h[j].weight }
func (h primHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *primHeap) Push(x any)         { *h = append(*h, x.(*primItem)) }
func (h *primHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*h = old[:n-1]
	return item
}
