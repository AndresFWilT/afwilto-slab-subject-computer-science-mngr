package domain

import "container/heap"

// ShortestPathResult is the output of Dijkstra's algorithm.
type ShortestPathResult struct {
	Source           int
	Distances        map[int]int // vertex → shortest distance; maxInt means unreachable
	Parents          map[int]int // vertex → parent vertex in shortest-path tree
	ShortestPathTree []Edge
}

// ShortestPath computes single-source shortest paths using Dijkstra with a
// min-priority queue. O((V+E) log V). Fixes the legacy FIFO-queue bug.
func ShortestPath(graph Graph, source int) (ShortestPathResult, error) {
	n := graph.VertexCount()
	if n == 0 {
		return ShortestPathResult{}, ErrEmptyGraph
	}
	if source < 0 || source >= n {
		return ShortestPathResult{}, ErrSourceOutOfRange
	}

	dist := make([]int, n)
	parent := make([]int, n)
	for i := range dist {
		dist[i] = maxInt
		parent[i] = -1
	}
	dist[source] = 0

	pq := &dijkstraHeap{{dist: 0, vertex: source}}
	heap.Init(pq)

	for pq.Len() > 0 {
		curr := heap.Pop(pq).(*dijkstraItem)
		u := curr.vertex
		if curr.dist > dist[u] {
			continue // stale entry
		}
		for _, e := range graph.Neighbors(u) {
			v := e.To
			if nd := dist[u] + e.Weight; nd < dist[v] {
				dist[v] = nd
				parent[v] = u
				heap.Push(pq, &dijkstraItem{dist: nd, vertex: v})
			}
		}
	}

	distances := make(map[int]int, n)
	parents := make(map[int]int)
	for i := 0; i < n; i++ {
		distances[i] = dist[i]
		if parent[i] != -1 {
			parents[i] = parent[i]
		}
	}

	var tree []Edge
	for v := 0; v < n; v++ {
		if parent[v] != -1 {
			u := parent[v]
			tree = append(tree, Edge{From: u, To: v, Weight: graph.Weight(u, v)})
		}
	}

	return ShortestPathResult{
		Source:           source,
		Distances:        distances,
		Parents:          parents,
		ShortestPathTree: tree,
	}, nil
}

type dijkstraItem struct {
	dist   int
	vertex int
}

type dijkstraHeap []*dijkstraItem

func (h dijkstraHeap) Len() int            { return len(h) }
func (h dijkstraHeap) Less(i, j int) bool  { return h[i].dist < h[j].dist }
func (h dijkstraHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *dijkstraHeap) Push(x any)         { *h = append(*h, x.(*dijkstraItem)) }
func (h *dijkstraHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*h = old[:n-1]
	return item
}
