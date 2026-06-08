package domain_test

import (
	"errors"
	"testing"

	"github.com/afwilto/computer-science-mngr/internal/toposort/domain"
)

// isValidOrder verifies that every edge u→v in the dag has u before v in order.
func isValidOrder(dag domain.DAG, order []int) bool {
	pos := make(map[int]int, len(order))
	for i, v := range order {
		pos[v] = i
	}
	for u := 0; u < dag.VertexCount(); u++ {
		for _, v := range dag.Neighbors(u) {
			if pos[u] >= pos[v] {
				return false
			}
		}
	}
	return true
}

// ── DAG validation ────────────────────────────────────────────────────────────

func TestNewDAG_Empty(t *testing.T) {
	_, err := domain.NewDAG(0, nil)
	if !errors.Is(err, domain.ErrEmptyGraph) {
		t.Errorf("expected ErrEmptyGraph, got %v", err)
	}
}

func TestNewDAG_SelfLoop(t *testing.T) {
	_, err := domain.NewDAG(3, map[int][]int{0: {0}})
	if !errors.Is(err, domain.ErrInvalidAdjacency) {
		t.Errorf("expected ErrInvalidAdjacency for self-loop, got %v", err)
	}
}

func TestNewDAG_OutOfRange(t *testing.T) {
	_, err := domain.NewDAG(3, map[int][]int{0: {5}})
	if !errors.Is(err, domain.ErrInvalidAdjacency) {
		t.Errorf("expected ErrInvalidAdjacency for out-of-range neighbor, got %v", err)
	}
}

// ── Kahn's algorithm ──────────────────────────────────────────────────────────

func TestKahns_SingleVertex(t *testing.T) {
	g, _ := domain.NewDAG(1, nil)
	res, err := domain.KahnsSort(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Order) != 1 || res.Order[0] != 0 {
		t.Errorf("single vertex: order = %v, want [0]", res.Order)
	}
}

func TestKahns_LinearChain(t *testing.T) {
	// 0→1→2→3
	g, _ := domain.NewDAG(4, map[int][]int{0: {1}, 1: {2}, 2: {3}, 3: {}})
	res, err := domain.KahnsSort(g)
	if err != nil {
		t.Fatal(err)
	}
	want := []int{0, 1, 2, 3}
	for i, v := range want {
		if res.Order[i] != v {
			t.Errorf("linear chain order[%d]: got %d, want %d", i, res.Order[i], v)
		}
	}
}

func TestKahns_Diamond(t *testing.T) {
	// 0→{1,2}, 1→3, 2→3
	g, _ := domain.NewDAG(4, map[int][]int{0: {1, 2}, 1: {3}, 2: {3}, 3: {}})
	res, err := domain.KahnsSort(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Order) != 4 {
		t.Errorf("diamond: order length = %d, want 4", len(res.Order))
	}
	if res.Order[0] != 0 {
		t.Errorf("diamond: first vertex must be 0 (only source), got %d", res.Order[0])
	}
	if res.Order[3] != 3 {
		t.Errorf("diamond: last vertex must be 3 (only sink), got %d", res.Order[3])
	}
	if !isValidOrder(g, res.Order) {
		t.Errorf("diamond: order %v is not a valid topological order", res.Order)
	}
}

func TestKahns_Diamond_InDegrees(t *testing.T) {
	g, _ := domain.NewDAG(4, map[int][]int{0: {1, 2}, 1: {3}, 2: {3}, 3: {}})
	res, _ := domain.KahnsSort(g)
	for _, step := range res.InDegrees {
		switch step.Vertex {
		case 0:
			if step.InitialInDegree != 0 {
				t.Errorf("vertex 0 in-degree: got %d, want 0", step.InitialInDegree)
			}
		case 3:
			if step.InitialInDegree != 2 {
				t.Errorf("vertex 3 in-degree: got %d, want 2", step.InitialInDegree)
			}
		}
	}
}

func TestKahns_CycleDetection(t *testing.T) {
	// 0→1→2→0
	g, _ := domain.NewDAG(3, map[int][]int{0: {1}, 1: {2}, 2: {0}})
	_, err := domain.KahnsSort(g)
	if !errors.Is(err, domain.ErrCyclicGraph) {
		t.Errorf("expected ErrCyclicGraph, got %v", err)
	}
}

func TestKahns_DisconnectedDAG(t *testing.T) {
	// 0→1, 2→3 (two independent chains)
	g, _ := domain.NewDAG(4, map[int][]int{0: {1}, 1: {}, 2: {3}, 3: {}})
	res, err := domain.KahnsSort(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Order) != 4 {
		t.Errorf("disconnected DAG: order length = %d, want 4", len(res.Order))
	}
	if !isValidOrder(g, res.Order) {
		t.Errorf("disconnected DAG: order %v is not valid", res.Order)
	}
}

func TestKahns_MultipleSourcesAndSinks(t *testing.T) {
	// 0→2, 1→2, 0→3, 1→3 (two sources, two sinks)
	g, _ := domain.NewDAG(4, map[int][]int{0: {2, 3}, 1: {2, 3}, 2: {}, 3: {}})
	res, err := domain.KahnsSort(g)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Order) != 4 {
		t.Fatalf("order length: got %d, want 4", len(res.Order))
	}
	if !isValidOrder(g, res.Order) {
		t.Errorf("order %v is not valid", res.Order)
	}
}
