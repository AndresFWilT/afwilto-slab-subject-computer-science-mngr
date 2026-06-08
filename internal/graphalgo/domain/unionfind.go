package domain

// UnionFind is a disjoint-set forest with union-by-rank and path compression.
// Find and Union run in near O(1) amortized (inverse Ackermann time complexity).
type UnionFind struct {
	parent []int
	rank   []int
}

func NewUnionFind(n int) UnionFind {
	parent := make([]int, n)
	rank   := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	return UnionFind{parent: parent, rank: rank}
}

// Find returns the root representative of x's component using path compression.
func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x])
	}
	return uf.parent[x]
}

// Union merges the components of x and y. Returns true if they were in different
// components (a new edge was added to the MST), false if already connected (cycle).
func (uf *UnionFind) Union(x, y int) bool {
	rx, ry := uf.Find(x), uf.Find(y)
	if rx == ry {
		return false
	}
	switch {
	case uf.rank[rx] < uf.rank[ry]:
		uf.parent[rx] = ry
	case uf.rank[rx] > uf.rank[ry]:
		uf.parent[ry] = rx
	default:
		uf.parent[ry] = rx
		uf.rank[rx]++
	}
	return true
}

// Connected reports whether x and y belong to the same component.
func (uf *UnionFind) Connected(x, y int) bool {
	return uf.Find(x) == uf.Find(y)
}
