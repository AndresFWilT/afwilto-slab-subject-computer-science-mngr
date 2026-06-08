package domain

// InDegreeStep records a vertex's initial in-degree for educational display.
type InDegreeStep struct {
	Vertex          int
	InitialInDegree int
}

// TopologicalResult is the output of Kahn's algorithm.
type TopologicalResult struct {
	Order     []int
	InDegrees []InDegreeStep
	HasCycle  bool
}

// KahnsSort computes a topological ordering of the DAG using Kahn's BFS-based
// algorithm. O(V+E). Returns ErrCyclicGraph if the graph has a cycle (i.e., not
// all vertices appear in the output). Correctly named — the legacy misleadingly
// called this "DFSTopologico".
func KahnsSort(dag DAG) (TopologicalResult, error) {
	n := dag.VertexCount()
	if n == 0 {
		return TopologicalResult{}, ErrEmptyGraph
	}

	// Step 1: compute in-degrees.
	inDeg := make([]int, n)
	for u := 0; u < n; u++ {
		for _, v := range dag.Neighbors(u) {
			inDeg[v]++
		}
	}

	// Record initial in-degrees for display before they are modified.
	inDegSteps := make([]InDegreeStep, n)
	for i := range inDegSteps {
		inDegSteps[i] = InDegreeStep{Vertex: i, InitialInDegree: inDeg[i]}
	}

	// Step 2: enqueue all sources (in-degree 0).
	var queue []int
	for i, d := range inDeg {
		if d == 0 {
			queue = append(queue, i)
		}
	}

	// Step 3: process queue.
	var order []int
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		order = append(order, u)

		for _, v := range dag.Neighbors(u) {
			inDeg[v]--
			if inDeg[v] == 0 {
				queue = append(queue, v)
			}
		}
	}

	// Step 4: cycle detection — not all vertices were processed.
	if len(order) < n {
		return TopologicalResult{}, ErrCyclicGraph
	}

	return TopologicalResult{
		Order:     order,
		InDegrees: inDegSteps,
		HasCycle:  false,
	}, nil
}
