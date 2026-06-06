package domain

import (
	"errors"
	"math/rand"
	"sort"
	"testing"
)

func mustOrder(t *testing.T, v int) Order {
	t.Helper()
	o, err := NewOrder(v)
	if err != nil {
		t.Fatalf("NewOrder(%d): %v", v, err)
	}
	return o
}

// inOrder collects all keys in the tree via in-order traversal.
func inOrder(n BTreeNode) []string {
	var out []string
	if n.IsLeaf() {
		return append(out, n.Keys...)
	}
	for i := range n.Keys {
		out = append(out, inOrder(n.Children[i])...)
		out = append(out, n.Keys[i])
	}
	out = append(out, inOrder(n.Children[len(n.Keys)])...)
	return out
}

// checkInvariants asserts the structural B-Tree invariants recursively.
func checkInvariants(t *testing.T, n BTreeNode, o Order, isRoot bool, depths map[int]bool, depth int) {
	t.Helper()
	if len(n.Keys) == 0 && len(n.Children) == 0 {
		return
	}
	if len(n.Keys) > o.MaxKeys() {
		t.Fatalf("node %v exceeds max keys %d", n.Keys, o.MaxKeys())
	}
	if !isRoot && len(n.Keys) < o.MinKeys() {
		t.Fatalf("non-root node %v under min keys %d", n.Keys, o.MinKeys())
	}
	for i := 1; i < len(n.Keys); i++ {
		if n.Keys[i] <= n.Keys[i-1] {
			t.Fatalf("keys not sorted: %v", n.Keys)
		}
	}
	if n.IsLeaf() {
		depths[depth] = true
		return
	}
	if len(n.Children) != len(n.Keys)+1 {
		t.Fatalf("node %v has %d children, want %d", n.Keys, len(n.Children), len(n.Keys)+1)
	}
	for _, c := range n.Children {
		checkInvariants(t, c, o, false, depths, depth+1)
	}
}

func assertValid(t *testing.T, tree BTree) {
	t.Helper()
	depths := map[int]bool{}
	checkInvariants(t, tree.Root, tree.Order, true, depths, 0)
	if len(depths) > 1 {
		t.Fatalf("leaves at differing depths: %v", depths)
	}
}

func TestOrder(t *testing.T) {
	for _, bad := range []int{0, -1, MaxOrder + 1} {
		if _, err := NewOrder(bad); !errors.Is(err, ErrInvalidOrder) {
			t.Errorf("NewOrder(%d) expected ErrInvalidOrder, got %v", bad, err)
		}
	}
	for _, good := range []int{1, 2, 3, 8} {
		if _, err := NewOrder(good); err != nil {
			t.Errorf("NewOrder(%d) unexpected error: %v", good, err)
		}
	}
}

func TestInsertAndFind(t *testing.T) {
	tree := NewBTree(mustOrder(t, 1))
	keys := []string{"F", "S", "Q", "K", "C", "L", "H", "T", "V"}
	for _, k := range keys {
		var err error
		tree, _, err = tree.Insert(k)
		if err != nil {
			t.Fatalf("Insert(%q): %v", k, err)
		}
		assertValid(t, tree)
	}
	for _, k := range keys {
		if _, err := tree.Find(k); err != nil {
			t.Errorf("Find(%q) after insert: %v", k, err)
		}
	}
	if _, err := tree.Find("Z"); !errors.Is(err, ErrKeyNotFound) {
		t.Errorf("Find(Z) expected ErrKeyNotFound, got %v", err)
	}
}

func TestInsertDuplicate(t *testing.T) {
	tree := NewBTree(mustOrder(t, 2))
	tree, _, _ = tree.Insert("M")
	if _, _, err := tree.Insert("M"); !errors.Is(err, ErrKeyExists) {
		t.Errorf("expected ErrKeyExists, got %v", err)
	}
}

func TestInsertEmptyKey(t *testing.T) {
	tree := NewBTree(mustOrder(t, 1))
	if _, _, err := tree.Insert(""); !errors.Is(err, ErrEmptyKey) {
		t.Errorf("expected ErrEmptyKey, got %v", err)
	}
}

func TestInsertSortedOrder(t *testing.T) {
	tree := NewBTree(mustOrder(t, 2))
	keys := []string{"D", "A", "C", "B", "F", "E", "G", "J", "H", "I"}
	for _, k := range keys {
		tree, _, _ = tree.Insert(k)
	}
	got := inOrder(tree.Root)
	want := append([]string(nil), keys...)
	sort.Strings(want)
	if len(got) != len(want) {
		t.Fatalf("got %d keys, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("in-order mismatch at %d: got %v want %v", i, got, want)
		}
	}
}

func TestDeleteLeaf(t *testing.T) {
	tree := NewBTree(mustOrder(t, 2))
	for _, k := range []string{"A", "B", "C"} {
		tree, _, _ = tree.Insert(k)
	}
	tree, _, err := tree.Delete("B")
	if err != nil {
		t.Fatalf("Delete(B): %v", err)
	}
	assertValid(t, tree)
	if _, err := tree.Find("B"); !errors.Is(err, ErrKeyNotFound) {
		t.Errorf("B should be gone, got %v", err)
	}
}

func TestDeleteInternalAndRebalance(t *testing.T) {
	tree := NewBTree(mustOrder(t, 1)) // 2-3 tree
	keys := []string{"F", "S", "Q", "K", "C", "L", "H", "T", "V", "W", "M", "R", "N", "P"}
	for _, k := range keys {
		tree, _, _ = tree.Insert(k)
	}
	assertValid(t, tree)
	// Delete in an order that forces borrow + merge + root collapse paths.
	for _, k := range []string{"F", "M", "C", "S", "Q", "K", "H"} {
		var err error
		tree, _, err = tree.Delete(k)
		if err != nil {
			t.Fatalf("Delete(%q): %v", k, err)
		}
		assertValid(t, tree)
		if _, err := tree.Find(k); !errors.Is(err, ErrKeyNotFound) {
			t.Errorf("%q should be gone after delete, got %v", k, err)
		}
	}
}

func TestDeleteMissing(t *testing.T) {
	tree := NewBTree(mustOrder(t, 1))
	tree, _, _ = tree.Insert("A")
	if _, _, err := tree.Delete("Z"); !errors.Is(err, ErrKeyNotFound) {
		t.Errorf("expected ErrKeyNotFound, got %v", err)
	}
}

// TestRoundTrip is the property test from spec §5 Phase 2:
// n random inserts followed by n deletes in random order → empty tree,
// with all invariants preserved at every step.
func TestRoundTrip(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	alphabet := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for _, order := range []int{1, 2, 3} {
		tree := NewBTree(mustOrder(t, order))
		keys := make([]string, len(alphabet))
		for i, c := range alphabet {
			keys[i] = string(c)
		}
		rng.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })

		for _, k := range keys {
			tree, _, _ = tree.Insert(k)
			assertValid(t, tree)
		}
		// every key present
		for _, k := range keys {
			if _, err := tree.Find(k); err != nil {
				t.Fatalf("order %d: Find(%q) after all inserts: %v", order, k, err)
			}
		}

		rng.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
		for idx, k := range keys {
			var err error
			tree, _, err = tree.Delete(k)
			if err != nil {
				t.Fatalf("order %d: Delete(%q): %v", order, k, err)
			}
			assertValid(t, tree)
			// remaining keys still findable
			for _, rem := range keys[idx+1:] {
				if _, err := tree.Find(rem); err != nil {
					t.Fatalf("order %d: %q vanished after deleting %q", order, rem, k)
				}
			}
		}
		if len(tree.Root.Keys) != 0 || len(tree.Root.Children) != 0 {
			t.Fatalf("order %d: tree not empty after deleting all: %v", order, tree.Root)
		}
	}
}

func TestImmutability(t *testing.T) {
	tree := NewBTree(mustOrder(t, 1))
	tree, _, _ = tree.Insert("A")
	tree, _, _ = tree.Insert("B")
	snapshot := tree
	tree, _, _ = tree.Insert("C")
	// snapshot must be unchanged
	if _, err := snapshot.Find("C"); !errors.Is(err, ErrKeyNotFound) {
		t.Errorf("mutating insert leaked into prior tree snapshot")
	}
}

func TestFindPath(t *testing.T) {
	tree := NewBTree(mustOrder(t, 1))
	for _, k := range []string{"M", "D", "H", "P", "T", "B"} {
		tree, _, _ = tree.Insert(k)
	}
	path, err := tree.Find("B")
	if err != nil {
		t.Fatalf("Find(B): %v", err)
	}
	if len(path) == 0 {
		t.Fatal("path should not be empty")
	}
	last := path[len(path)-1]
	if last.ChildIndex != -1 {
		t.Errorf("final path step should mark the found node with ChildIndex -1, got %d", last.ChildIndex)
	}
	found := false
	for _, k := range last.NodeKeys {
		if k == "B" {
			found = true
		}
	}
	if !found {
		t.Errorf("final path node %v should contain B", last.NodeKeys)
	}
}

func TestValidateNodeRejectsMalformed(t *testing.T) {
	o := mustOrder(t, 1)
	// internal node with wrong child count
	bad := BTreeNode{Keys: []string{"A", "B"}, Children: []BTreeNode{{Keys: []string{"x"}}}}
	if err := ValidateNode(bad, o, true); !errors.Is(err, ErrInvalidTree) {
		t.Errorf("expected ErrInvalidTree for bad child count, got %v", err)
	}
	// too many keys
	tooMany := BTreeNode{Keys: []string{"A", "B", "C"}}
	if err := ValidateNode(tooMany, o, true); !errors.Is(err, ErrInvalidTree) {
		t.Errorf("expected ErrInvalidTree for too many keys, got %v", err)
	}
	// unsorted
	unsorted := BTreeNode{Keys: []string{"B", "A"}}
	if err := ValidateNode(unsorted, o, true); !errors.Is(err, ErrInvalidTree) {
		t.Errorf("expected ErrInvalidTree for unsorted keys, got %v", err)
	}
}
