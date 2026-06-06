package domain

import "testing"

func TestLetterSumKey(t *testing.T) {
	cases := map[string]int{
		"abc":   6,  // 1+2+3
		"z":     26, // corrected: legacy gave 0
		"a":     1,
		"hello": 52, // 8+5+12+12+15
		"":      0,
	}
	for word, want := range cases {
		if got := LetterSumKey(word); got != want {
			t.Errorf("LetterSumKey(%q) = %d, want %d", word, got, want)
		}
	}
}

func TestInsertEmptyKey(t *testing.T) {
	tree := newTree(t, "CRS1", 11)
	if _, _, err := tree.Insert(""); err != ErrEmptyKey {
		t.Fatalf("expected ErrEmptyKey, got %v", err)
	}
}

func TestInsertSingleRootAtIndex1(t *testing.T) {
	tree := newTree(t, "CRS1", 11)
	tree, res, err := tree.Insert("hello")
	if err != nil {
		t.Fatalf("insert failed: %v", err)
	}
	if res.PlacedAtIndex != 1 {
		t.Errorf("expected placement at index 1, got %d", res.PlacedAtIndex)
	}
	if tree.Table.RootIndex != 1 {
		t.Errorf("expected root index 1, got %d", tree.Table.RootIndex)
	}
	if tree.Table.SlotAt(1).Key != "hello" {
		t.Errorf("expected slot 1 key 'hello', got %q", tree.Table.SlotAt(1).Key)
	}
}

func TestInsertDuplicateLetterSum(t *testing.T) {
	tree := newTree(t, "CRS1", 11)
	tree, _, _ = tree.Insert("abc") // sum 6
	if _, _, err := tree.Insert("abc"); err == nil {
		t.Fatal("expected ErrKeyExists for duplicate")
	}
}

func TestInsertTriggersLeftRotation(t *testing.T) {
	// Insert in ascending letter-sum order to force left rotations (right-heavy).
	// "a"=1, "b"=2, "c"=3 → classic RR case needing a left rotation at root.
	tree := newTree(t, "CRS1", 11)
	tree, _, _ = tree.Insert("a")
	tree, _, _ = tree.Insert("b")
	tree, res, err := tree.Insert("c")
	if err != nil {
		t.Fatalf("insert failed: %v", err)
	}
	if len(res.RotationsPerformed) == 0 {
		t.Fatal("expected a rotation when inserting a,b,c in order")
	}
	assertBalanced(t, tree)
}

func TestInsertManyStaysBalanced(t *testing.T) {
	tree := newTree(t, "CRS1", 30)
	words := []string{"m", "f", "t", "b", "h", "p", "z", "a", "d", "g"}
	for _, w := range words {
		var err error
		tree, _, err = tree.Insert(w)
		if err != nil {
			t.Fatalf("insert %q failed: %v", w, err)
		}
		assertBalanced(t, tree)
	}
}

func TestDeleteLeaf(t *testing.T) {
	tree := newTree(t, "CRS1", 11)
	tree, _, _ = tree.Insert("b") // 2
	tree, _, _ = tree.Insert("a") // 1
	tree, _, _ = tree.Insert("c") // 3
	tree, res, err := tree.Delete("a")
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if res.FreedIndex == 0 {
		t.Error("expected a freed index")
	}
	// "a" should be gone.
	if findKey(tree, "a") {
		t.Error("key 'a' still present after delete")
	}
	assertBalanced(t, tree)
}

func TestDeleteNotFound(t *testing.T) {
	tree := newTree(t, "CRS1", 11)
	tree, _, _ = tree.Insert("a")
	if _, _, err := tree.Delete("z"); err == nil {
		t.Fatal("expected ErrKeyNotFound")
	}
}

func TestDeleteNodeWithTwoChildren(t *testing.T) {
	tree := newTree(t, "CRS1", 15)
	for _, w := range []string{"d", "b", "f", "a", "c", "e", "g"} {
		tree, _, _ = tree.Insert(w)
	}
	tree, _, err := tree.Delete("d") // root with two children
	if err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if findKey(tree, "d") {
		t.Error("key 'd' still present after delete")
	}
	assertBalanced(t, tree)
	// All other keys must survive.
	for _, w := range []string{"b", "f", "a", "c", "e", "g"} {
		if !findKey(tree, w) {
			t.Errorf("key %q lost after deleting 'd'", w)
		}
	}
}

func TestTableFull(t *testing.T) {
	tree := newTree(t, "CRS1", 3) // capacity 3 → 2 data slots
	tree, _, _ = tree.Insert("a")
	tree, _, _ = tree.Insert("b")
	if _, _, err := tree.Insert("c"); err != ErrTableFull {
		t.Fatalf("expected ErrTableFull, got %v", err)
	}
}

// ── helpers ─────────────────────────────────────────────────────────────────

func newTree(t *testing.T, name string, capacity int) AVLCursorTree {
	t.Helper()
	table, err := NewCursorTable(name, capacity)
	if err != nil {
		t.Fatalf("NewCursorTable failed: %v", err)
	}
	return AVLCursorTree{Table: table}
}

func findKey(tree AVLCursorTree, key string) bool {
	sum := LetterSumKey(key)
	p := tree.Table.RootIndex
	for p != 0 {
		s := tree.Table.SlotAt(p)
		nodeSum := LetterSumKey(s.Key)
		if sum == nodeSum {
			return true
		} else if sum < nodeSum {
			p = s.LeftIndex
		} else {
			p = s.RightIndex
		}
	}
	return false
}

// assertBalanced verifies every non-empty node has |balanceFactor| ≤ 1 and that
// the actual subtree heights are consistent with AVL invariants.
func assertBalanced(t *testing.T, tree AVLCursorTree) {
	t.Helper()
	var height func(idx int) int
	height = func(idx int) int {
		if idx == 0 {
			return 0
		}
		s := tree.Table.SlotAt(idx)
		l := height(s.LeftIndex)
		r := height(s.RightIndex)
		if diff := l - r; diff < -1 || diff > 1 {
			t.Errorf("node %d (%q) violates AVL: leftH=%d rightH=%d", idx, s.Key, l, r)
		}
		if s.BalanceFactor < -1 || s.BalanceFactor > 1 {
			t.Errorf("node %d (%q) has invalid balance factor %d", idx, s.Key, s.BalanceFactor)
		}
		if l > r {
			return l + 1
		}
		return r + 1
	}
	height(tree.Table.RootIndex)
}
