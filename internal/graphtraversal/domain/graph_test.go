package domain_test

import (
	"errors"
	"testing"

	"github.com/afwilto/computer-science-mngr/internal/graphtraversal/domain"
)

// ── Graph validation ──────────────────────────────────────────────────────────

func TestNewDirectedGraph_Empty(t *testing.T) {
	_, err := domain.NewDirectedGraph(0, nil)
	if !errors.Is(err, domain.ErrEmptyGraph) {
		t.Errorf("expected ErrEmptyGraph, got %v", err)
	}
}

func TestNewDirectedGraph_NeighborOutOfRange(t *testing.T) {
	_, err := domain.NewDirectedGraph(3, map[int][]int{0: {5}})
	if !errors.Is(err, domain.ErrInvalidAdjacency) {
		t.Errorf("expected ErrInvalidAdjacency, got %v", err)
	}
}

// ── BFS ───────────────────────────────────────────────────────────────────────

func TestBFS_LinearChain(t *testing.T) {
	g, _ := domain.NewDirectedGraph(4, map[int][]int{
		0: {1}, 1: {2}, 2: {3}, 3: {},
	})
	res, err := domain.BFS(g, 0)
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []int{0, 1, 2, 3}
	assertOrder(t, res.TraversalOrder, wantOrder)
	assertTreeEdges(t, len(res.TraversalOrder), res.SpanningTreeEdges)
}

// Diamond graph proves BFS differs from DFS:
//   0 → [1, 2]; 1 → [3]; 2 → [3]
// BFS visits level by level: order = [0, 1, 2, 3]
// 3 is discovered via 1 (first to offer it).
func TestBFS_Diamond(t *testing.T) {
	g, _ := domain.NewDirectedGraph(4, map[int][]int{
		0: {1, 2}, 1: {3}, 2: {3}, 3: {},
	})
	res, err := domain.BFS(g, 0)
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []int{0, 1, 2, 3}
	assertOrder(t, res.TraversalOrder, wantOrder)
	assertTreeEdges(t, len(res.TraversalOrder), res.SpanningTreeEdges)

	// 3 must be a child of 1 in the spanning tree (BFS processes 1 before 2)
	childOf1 := treeChildren(res.SpanningTree, 1)
	if !contains(childOf1, 3) {
		t.Errorf("BFS: expected vertex 3 to be a child of vertex 1, tree children of 1: %v", childOf1)
	}
}

func TestBFS_DisconnectedVertex(t *testing.T) {
	// Vertex 3 has no incoming or outgoing edges reachable from 0
	g, _ := domain.NewDirectedGraph(4, map[int][]int{
		0: {1}, 1: {2}, 2: {}, 3: {},
	})
	res, _ := domain.BFS(g, 0)
	for _, v := range res.TraversalOrder {
		if v == 3 {
			t.Errorf("expected vertex 3 to be unreachable from 0")
		}
	}
}

func TestBFS_SourceOutOfRange(t *testing.T) {
	g, _ := domain.NewDirectedGraph(3, nil)
	_, err := domain.BFS(g, 5)
	if !errors.Is(err, domain.ErrSourceOutOfRange) {
		t.Errorf("expected ErrSourceOutOfRange, got %v", err)
	}
}

// ── DFS ───────────────────────────────────────────────────────────────────────

func TestDFS_LinearChain(t *testing.T) {
	g, _ := domain.NewDirectedGraph(4, map[int][]int{
		0: {1}, 1: {2}, 2: {3}, 3: {},
	})
	res, err := domain.DFS(g, 0)
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []int{0, 1, 2, 3}
	assertOrder(t, res.TraversalOrder, wantOrder)
	assertTreeEdges(t, len(res.TraversalOrder), res.SpanningTreeEdges)
}

// Diamond graph: DFS produces a different traversal order than BFS.
// DFS follows the deep path 0→1→3 before backtracking to 2.
// order = [0, 1, 3, 2] — different from BFS [0, 1, 2, 3].
func TestDFS_Diamond_DifferentOrderThanBFS(t *testing.T) {
	g, _ := domain.NewDirectedGraph(4, map[int][]int{
		0: {1, 2}, 1: {3}, 2: {3}, 3: {},
	})
	res, err := domain.DFS(g, 0)
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []int{0, 1, 3, 2}
	assertOrder(t, res.TraversalOrder, wantOrder)
	assertTreeEdges(t, len(res.TraversalOrder), res.SpanningTreeEdges)
}

// Cycle: visited check prevents infinite loop.
func TestDFS_Cycle_NoInfiniteLoop(t *testing.T) {
	g, _ := domain.NewDirectedGraph(3, map[int][]int{
		0: {1}, 1: {2}, 2: {0},
	})
	res, err := domain.DFS(g, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.TraversalOrder) != 3 {
		t.Errorf("expected 3 vertices in order, got %d", len(res.TraversalOrder))
	}
	assertTreeEdges(t, len(res.TraversalOrder), res.SpanningTreeEdges)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func assertOrder(t *testing.T, got, want []int) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("traversal order length: got %d, want %d (%v vs %v)", len(got), len(want), got, want)
		return
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("traversal order[%d]: got %d, want %d (full: %v)", i, got[i], want[i], got)
			return
		}
	}
}

// Structural invariant: the spanning tree has exactly len(order)-1 edges.
func assertTreeEdges(t *testing.T, orderLen int, edges []domain.TraversalEdge) {
	t.Helper()
	want := orderLen - 1
	if want < 0 {
		want = 0
	}
	if len(edges) != want {
		t.Errorf("spanning tree edges: got %d, want %d", len(edges), want)
	}
}

// treeChildren returns the vertex IDs of direct children of a given vertex in the tree.
func treeChildren(node domain.SpanningTreeNode, vertex int) []int {
	if node.Vertex == vertex {
		ids := make([]int, len(node.Children))
		for i, c := range node.Children {
			ids[i] = c.Vertex
		}
		return ids
	}
	for _, c := range node.Children {
		if result := treeChildren(c, vertex); result != nil {
			return result
		}
	}
	return nil
}

func contains(slice []int, val int) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}
