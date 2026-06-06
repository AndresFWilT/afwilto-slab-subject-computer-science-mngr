package domain

// ChromaticEstimate is the aggregate result of a greedy graph-coloring run.
//
// ColorsUsed is an upper bound on χ(G) — the greedy algorithm is not guaranteed
// to find the minimum coloring.
type ChromaticEstimate struct {
	ColorsUsed     int
	VertexColors   []VertexColor
	TraversalOrder []int
}
