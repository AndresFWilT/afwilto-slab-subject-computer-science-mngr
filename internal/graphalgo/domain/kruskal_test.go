package domain_test

import (
	"errors"
	"testing"

	"github.com/afwilto/computer-science-mngr/internal/graphalgo/domain"
)

// ── Union-Find ────────────────────────────────────────────────────────────────

func TestUnionFind_InitiallyDisconnected(t *testing.T) {
	uf := domain.NewUnionFind(3)
	for i := 0; i < 3; i++ {
		for j := i + 1; j < 3; j++ {
			if uf.Connected(i, j) {
				t.Errorf("vertices %d and %d should not be connected initially", i, j)
			}
		}
	}
}

func TestUnionFind_UnionConnects(t *testing.T) {
	uf := domain.NewUnionFind(3)
	if !uf.Union(0, 1) {
		t.Error("Union(0,1) on disjoint sets should return true")
	}
	if !uf.Connected(0, 1) {
		t.Error("0 and 1 should be connected after Union")
	}
}

func TestUnionFind_SameSetReturnsFalse(t *testing.T) {
	uf := domain.NewUnionFind(2)
	uf.Union(0, 1)
	if uf.Union(0, 1) {
		t.Error("Union on already-connected vertices should return false")
	}
}

func TestUnionFind_Transitivity(t *testing.T) {
	uf := domain.NewUnionFind(4)
	uf.Union(0, 1)
	uf.Union(1, 2)
	if !uf.Connected(0, 2) {
		t.Error("Union(0,1) + Union(1,2) should make 0 and 2 connected")
	}
	if uf.Connected(0, 3) {
		t.Error("vertex 3 should remain disconnected")
	}
}

// ── Kruskal ───────────────────────────────────────────────────────────────────

// Triangle graph: edges 0-1(3), 0-2(1), 1-2(2).
// Sorted: 0-2(1), 1-2(2), 0-1(3).
// Kruskal adds 0-2 and 1-2 (total=3); skips 0-1 (would form cycle).
func TestKruskal_Triangle(t *testing.T) {
	g, _ := domain.NewGraph(3, []domain.Edge{
		{From: 0, To: 1, Weight: 3},
		{From: 0, To: 2, Weight: 1},
		{From: 1, To: 2, Weight: 2},
	})
	res, err := domain.KruskalMST(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Edges) != 2 {
		t.Errorf("triangle MST: expected 2 edges, got %d", len(res.Edges))
	}
	if res.TotalWeight != 3 {
		t.Errorf("triangle MST total weight: got %d, want 3", res.TotalWeight)
	}
	for _, e := range res.Edges {
		if e.From == 0 && e.To == 1 && e.Weight == 3 {
			t.Error("edge 0-1(3) should have been rejected — it creates a cycle")
		}
	}
}

func TestKruskal_K4Complete(t *testing.T) {
	g, _ := domain.NewGraph(4, []domain.Edge{
		{From: 0, To: 1, Weight: 1},
		{From: 0, To: 2, Weight: 4},
		{From: 0, To: 3, Weight: 3},
		{From: 1, To: 2, Weight: 2},
		{From: 1, To: 3, Weight: 5},
		{From: 2, To: 3, Weight: 6},
	})
	res, err := domain.KruskalMST(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Edges) != 3 {
		t.Errorf("K4 MST: expected 3 edges, got %d", len(res.Edges))
	}
	if res.TotalWeight != 6 {
		t.Errorf("K4 MST total weight: got %d, want 6", res.TotalWeight)
	}
}

func TestKruskal_SingleVertex(t *testing.T) {
	g, _ := domain.NewGraph(1, nil)
	res, err := domain.KruskalMST(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Edges) != 0 {
		t.Errorf("single vertex: expected 0 MST edges, got %d", len(res.Edges))
	}
	if res.TotalWeight != 0 {
		t.Errorf("single vertex: expected total weight 0, got %d", res.TotalWeight)
	}
}

func TestKruskal_DisconnectedGraph(t *testing.T) {
	g, _ := domain.NewGraph(4, []domain.Edge{
		{From: 0, To: 1, Weight: 1},
		{From: 2, To: 3, Weight: 2},
	})
	_, err := domain.KruskalMST(g)
	if !errors.Is(err, domain.ErrDisconnectedGraph) {
		t.Errorf("expected ErrDisconnectedGraph, got %v", err)
	}
}

// Prim-Kruskal parity: both algorithms produce an MST — total weights must match.
func TestKruskal_ParityWithPrim(t *testing.T) {
	edges := []domain.Edge{
		{From: 0, To: 1, Weight: 2},
		{From: 0, To: 3, Weight: 6},
		{From: 1, To: 2, Weight: 3},
		{From: 1, To: 3, Weight: 8},
		{From: 1, To: 4, Weight: 5},
		{From: 2, To: 4, Weight: 7},
		{From: 3, To: 4, Weight: 9},
	}
	g, _ := domain.NewGraph(5, edges)

	primResult, err := domain.MinimumSpanningTree(g)
	if err != nil {
		t.Fatalf("Prim failed: %v", err)
	}
	kruskalResult, err := domain.KruskalMST(g)
	if err != nil {
		t.Fatalf("Kruskal failed: %v", err)
	}

	if primResult.TotalWeight != kruskalResult.TotalWeight {
		t.Errorf("Prim total=%d, Kruskal total=%d — MST totals must match",
			primResult.TotalWeight, kruskalResult.TotalWeight)
	}
	if len(primResult.Edges) != len(kruskalResult.Edges) {
		t.Errorf("Prim edges=%d, Kruskal edges=%d", len(primResult.Edges), len(kruskalResult.Edges))
	}
}
