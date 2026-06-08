package domain_test

import (
	"errors"
	"testing"

	"github.com/afwilto/computer-science-mngr/internal/graphalgo/domain"
)

// ── Graph validation ──────────────────────────────────────────────────────────

func TestNewGraph_EmptyVertexCount(t *testing.T) {
	_, err := domain.NewGraph(0, nil)
	if !errors.Is(err, domain.ErrEmptyGraph) {
		t.Errorf("expected ErrEmptyGraph, got %v", err)
	}
}

func TestNewGraph_NegativeWeight(t *testing.T) {
	_, err := domain.NewGraph(2, []domain.Edge{{From: 0, To: 1, Weight: -1}})
	if !errors.Is(err, domain.ErrInvalidWeight) {
		t.Errorf("expected ErrInvalidWeight, got %v", err)
	}
}

func TestNewGraph_ZeroWeight(t *testing.T) {
	_, err := domain.NewGraph(2, []domain.Edge{{From: 0, To: 1, Weight: 0}})
	if !errors.Is(err, domain.ErrInvalidWeight) {
		t.Errorf("expected ErrInvalidWeight, got %v", err)
	}
}

func TestNewGraph_VertexOutOfRange(t *testing.T) {
	_, err := domain.NewGraph(3, []domain.Edge{{From: 0, To: 5, Weight: 1}})
	if !errors.Is(err, domain.ErrVertexOutOfRange) {
		t.Errorf("expected ErrVertexOutOfRange, got %v", err)
	}
}

// ── Dijkstra ──────────────────────────────────────────────────────────────────

// Triangle regression: legacy FIFO gives distance 10 to vertex 1;
// correct priority-queue Dijkstra gives 3 via vertex 2.
func TestDijkstra_TriangleRegression(t *testing.T) {
	g, err := domain.NewGraph(3, []domain.Edge{
		{From: 0, To: 1, Weight: 10},
		{From: 0, To: 2, Weight: 1},
		{From: 2, To: 1, Weight: 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := domain.ShortestPath(g, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Distances[1] != 3 {
		t.Errorf("distance to vertex 1: got %d, want 3", res.Distances[1])
	}
	if res.Distances[2] != 1 {
		t.Errorf("distance to vertex 2: got %d, want 1", res.Distances[2])
	}
	if res.Parents[1] != 2 {
		t.Errorf("parent of vertex 1: got %d, want 2", res.Parents[1])
	}
}

func TestDijkstra_SingleVertex(t *testing.T) {
	g, _ := domain.NewGraph(1, nil)
	res, err := domain.ShortestPath(g, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Distances[0] != 0 {
		t.Errorf("distance to source: got %d, want 0", res.Distances[0])
	}
}

func TestDijkstra_LinearChain(t *testing.T) {
	g, _ := domain.NewGraph(4, []domain.Edge{
		{From: 0, To: 1, Weight: 2},
		{From: 1, To: 2, Weight: 3},
		{From: 2, To: 3, Weight: 4},
	})
	res, _ := domain.ShortestPath(g, 0)
	want := map[int]int{0: 0, 1: 2, 2: 5, 3: 9}
	for v, d := range want {
		if res.Distances[v] != d {
			t.Errorf("vertex %d: got distance %d, want %d", v, res.Distances[v], d)
		}
	}
}

func TestDijkstra_SourceOutOfRange(t *testing.T) {
	g, _ := domain.NewGraph(3, nil)
	_, err := domain.ShortestPath(g, 5)
	if !errors.Is(err, domain.ErrSourceOutOfRange) {
		t.Errorf("expected ErrSourceOutOfRange, got %v", err)
	}
}

// ── Prim ──────────────────────────────────────────────────────────────────────

func TestPrim_K4Complete(t *testing.T) {
	g, _ := domain.NewGraph(4, []domain.Edge{
		{From: 0, To: 1, Weight: 1},
		{From: 0, To: 2, Weight: 4},
		{From: 0, To: 3, Weight: 3},
		{From: 1, To: 2, Weight: 2},
		{From: 1, To: 3, Weight: 5},
		{From: 2, To: 3, Weight: 6},
	})
	res, err := domain.MinimumSpanningTree(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Edges) != 3 {
		t.Errorf("K4 MST: got %d edges, want 3", len(res.Edges))
	}
	if res.TotalWeight != 6 {
		t.Errorf("K4 MST total weight: got %d, want 6", res.TotalWeight)
	}
}

func TestPrim_TextbookExample(t *testing.T) {
	g, _ := domain.NewGraph(5, []domain.Edge{
		{From: 0, To: 1, Weight: 2},
		{From: 0, To: 3, Weight: 6},
		{From: 1, To: 2, Weight: 3},
		{From: 1, To: 3, Weight: 8},
		{From: 1, To: 4, Weight: 5},
		{From: 2, To: 4, Weight: 7},
		{From: 3, To: 4, Weight: 9},
	})
	res, err := domain.MinimumSpanningTree(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Edges) != 4 {
		t.Errorf("got %d MST edges, want 4", len(res.Edges))
	}
	if res.TotalWeight != 16 {
		t.Errorf("MST total weight: got %d, want 16", res.TotalWeight)
	}
}

func TestPrim_DisconnectedGraph(t *testing.T) {
	g, _ := domain.NewGraph(4, []domain.Edge{
		{From: 0, To: 1, Weight: 1},
		{From: 2, To: 3, Weight: 2},
	})
	_, err := domain.MinimumSpanningTree(g)
	if !errors.Is(err, domain.ErrDisconnectedGraph) {
		t.Errorf("expected ErrDisconnectedGraph, got %v", err)
	}
}
