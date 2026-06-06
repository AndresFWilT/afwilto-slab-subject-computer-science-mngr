package domain

import (
	"fmt"
	"sort"
)

// BTreeNode is an immutable node: sorted string keys + optional children.
// All operations return new nodes; no in-place mutation.
type BTreeNode struct {
	Keys     []string
	Children []BTreeNode
}

func (n BTreeNode) IsLeaf() bool            { return len(n.Children) == 0 }
func (n BTreeNode) IsFull(o Order) bool     { return len(n.Keys) == o.MaxKeys() }
func (n BTreeNode) HasExtra(o Order) bool   { return len(n.Keys) > o.MinKeys() }

// BTree is the aggregate root: an order plus a root node.
// All operations return new BTree values — the receiver is never modified.
type BTree struct {
	Order Order
	Root  BTreeNode
}

// NewBTree creates an empty B-Tree with the given order.
func NewBTree(o Order) BTree {
	return BTree{Order: o, Root: BTreeNode{}}
}

// ── Insert ────────────────────────────────────────────────────────────────────

// Insert adds key to the tree and returns the updated tree + the path to the inserted key.
func (t BTree) Insert(key string) (BTree, Path, error) {
	if key == "" {
		return t, nil, ErrEmptyKey
	}
	if _, err := findPath(t.Root, key); err == nil {
		return t, nil, fmt.Errorf("%w: %q", ErrKeyExists, key)
	}

	newRoot, split := insertNode(t.Root, key, t.Order)
	if split != nil {
		newRoot = BTreeNode{
			Keys:     []string{split.PromotedKey},
			Children: []BTreeNode{split.Left, split.Right},
		}
	}

	path, _ := findPath(newRoot, key)
	return BTree{Order: t.Order, Root: newRoot}, path, nil
}

// insertNode recursively inserts key, returning (updatedNode, split or nil).
func insertNode(node BTreeNode, key string, o Order) (BTreeNode, *NodeSplit) {
	if node.IsLeaf() {
		i := sort.SearchStrings(node.Keys, key)
		newKeys := insertAt(node.Keys, i, key)
		newNode := BTreeNode{Keys: newKeys}
		if len(newKeys) > o.MaxKeys() {
			s := splitNode(newNode, o)
			return BTreeNode{}, &s
		}
		return newNode, nil
	}

	i := descend(node.Keys, key)
	updatedChild, split := insertNode(node.Children[i], key, o)

	newCh := cloneChildren(node.Children)
	newCh[i] = updatedChild
	newNode := BTreeNode{Keys: cloneKeys(node.Keys), Children: newCh}

	if split != nil {
		newNode.Keys = insertAt(newNode.Keys, i, split.PromotedKey)
		newNode.Children = replaceOneWithTwo(newNode.Children, i, split.Left, split.Right)
		if len(newNode.Keys) > o.MaxKeys() {
			s := splitNode(newNode, o)
			return BTreeNode{}, &s
		}
	}
	return newNode, nil
}

// splitNode splits an overflowing node at the middle key.
func splitNode(node BTreeNode, o Order) NodeSplit {
	mid := len(node.Keys) / 2
	promoted := node.Keys[mid]

	lKeys := cloneKeys(node.Keys[:mid])
	rKeys := cloneKeys(node.Keys[mid+1:])

	var lCh, rCh []BTreeNode
	if !node.IsLeaf() {
		lCh = cloneChildren(node.Children[:mid+1])
		rCh = cloneChildren(node.Children[mid+1:])
	}
	return NodeSplit{
		PromotedKey: promoted,
		Left:        BTreeNode{Keys: lKeys, Children: lCh},
		Right:       BTreeNode{Keys: rKeys, Children: rCh},
	}
}

// ── Delete ────────────────────────────────────────────────────────────────────

// Delete removes key from the tree.
// Implements canonical B-Tree deletion with borrow-from-sibling and merge-with-sibling,
// replacing the legacy O(n·log n) rebuild that reset the tree's shape.
func (t BTree) Delete(key string) (BTree, Path, error) {
	if key == "" {
		return t, nil, ErrEmptyKey
	}
	path, err := findPath(t.Root, key)
	if err != nil {
		return t, nil, fmt.Errorf("%w: %q", ErrKeyNotFound, key)
	}

	newRoot := deleteFromNode(t.Root, key, t.Order)

	// Root collapse: if root has no keys but has one child, that child becomes the new root.
	if len(newRoot.Keys) == 0 && len(newRoot.Children) == 1 {
		newRoot = newRoot.Children[0]
	}
	return BTree{Order: t.Order, Root: newRoot}, path, nil
}

// deleteFromNode removes key using the fix-after strategy: descend and delete
// first, then repair a child only if it became deficient (fewer than MinKeys=t
// keys). A repair merge combines a deficient child (t-1) + separator (1) +
// minimal sibling (t) = 2t keys, which never exceeds MaxKeys. This is why the
// legacy convention (MinKeys=t, MaxKeys=2t) supports canonical deletion only
// with fix-after, never with the proactive "fill before descending" variant.
func deleteFromNode(node BTreeNode, key string, o Order) BTreeNode {
	i := descend(node.Keys, key)

	if i < len(node.Keys) && node.Keys[i] == key {
		// Key is in this node.
		if node.IsLeaf() {
			return BTreeNode{Keys: removeAt(node.Keys, i)}
		}
		// Internal node: replace with in-order predecessor (rightmost of left child),
		// then delete that predecessor from the left subtree.
		pred := rightmost(node.Children[i])
		newCh := cloneChildren(node.Children)
		newCh[i] = deleteFromNode(node.Children[i], pred, o)
		newKeys := cloneKeys(node.Keys)
		newKeys[i] = pred
		return repairChild(BTreeNode{Keys: newKeys, Children: newCh}, i, o)
	}

	if node.IsLeaf() {
		return node // not found (pre-checked by Delete)
	}

	newCh := cloneChildren(node.Children)
	newCh[i] = deleteFromNode(node.Children[i], key, o)
	return repairChild(BTreeNode{Keys: cloneKeys(node.Keys), Children: newCh}, i, o)
}

// repairChild rebalances node.Children[i] when it dropped below MinKeys (=t)
// after a deletion, restoring the B-Tree invariant by borrowing or merging.
func repairChild(node BTreeNode, i int, o Order) BTreeNode {
	if i >= len(node.Children) || len(node.Children[i].Keys) >= o.MinKeys() {
		return node
	}
	return ensureChild(node, i, o)
}

// ensureChild restores a deficient node.Children[i] (t-1 keys) to at least
// MinKeys by borrowing from a sibling that has extra, or merging with a sibling.
func ensureChild(node BTreeNode, i int, o Order) BTreeNode {
	hasLeft  := i > 0
	hasRight := i < len(node.Children)-1

	if hasLeft && node.Children[i-1].HasExtra(o) {
		return borrowFromLeft(node, i)
	}
	if hasRight && node.Children[i+1].HasExtra(o) {
		return borrowFromRight(node, i)
	}
	if hasLeft {
		return mergeChildren(node, i-1) // merge [i-1] and [i]
	}
	return mergeChildren(node, i) // merge [i] and [i+1]
}

// borrowFromLeft: child[i] gains a key from its left sibling via the parent separator.
func borrowFromLeft(node BTreeNode, i int) BTreeNode {
	child  := cloneNode(node.Children[i])
	lSib   := cloneNode(node.Children[i-1])
	sep    := node.Keys[i-1]

	// Parent separator comes down to the front of child.
	child.Keys = prependStr(sep, child.Keys)
	// Last key of left sibling rises to parent.
	newSep := lSib.Keys[len(lSib.Keys)-1]
	lSib.Keys = lSib.Keys[:len(lSib.Keys)-1]

	if !lSib.IsLeaf() {
		// Last child of left sibling moves to front of child.
		child.Children = prependNode(lSib.Children[len(lSib.Children)-1], child.Children)
		lSib.Children = lSib.Children[:len(lSib.Children)-1]
	}

	newKeys := cloneKeys(node.Keys)
	newKeys[i-1] = newSep
	newCh := cloneChildren(node.Children)
	newCh[i-1] = lSib
	newCh[i] = child
	return BTreeNode{Keys: newKeys, Children: newCh}
}

// borrowFromRight: child[i] gains a key from its right sibling via the parent separator.
func borrowFromRight(node BTreeNode, i int) BTreeNode {
	child := cloneNode(node.Children[i])
	rSib  := cloneNode(node.Children[i+1])
	sep   := node.Keys[i]

	// Parent separator goes to the end of child.
	child.Keys = append(cloneKeys(child.Keys), sep)
	// First key of right sibling rises to parent.
	newSep := rSib.Keys[0]
	rSib.Keys = rSib.Keys[1:]

	if !rSib.IsLeaf() {
		child.Children = append(cloneChildren(child.Children), rSib.Children[0])
		rSib.Children = rSib.Children[1:]
	}

	newKeys := cloneKeys(node.Keys)
	newKeys[i] = newSep
	newCh := cloneChildren(node.Children)
	newCh[i] = child
	newCh[i+1] = rSib
	return BTreeNode{Keys: newKeys, Children: newCh}
}

// mergeChildren merges node.Children[leftIdx] and node.Children[leftIdx+1],
// pulling the separator key from the parent down into the merged node.
func mergeChildren(node BTreeNode, leftIdx int) BTreeNode {
	left  := node.Children[leftIdx]
	right := node.Children[leftIdx+1]
	sep   := node.Keys[leftIdx]

	merged := BTreeNode{
		Keys: append(append(cloneKeys(left.Keys), sep), right.Keys...),
	}
	if !left.IsLeaf() {
		merged.Children = append(cloneChildren(left.Children), right.Children...)
	}

	newKeys := removeAt(node.Keys, leftIdx)
	newCh := make([]BTreeNode, 0, len(node.Children)-1)
	newCh = append(newCh, node.Children[:leftIdx]...)
	newCh = append(newCh, merged)
	newCh = append(newCh, node.Children[leftIdx+2:]...)
	return BTreeNode{Keys: newKeys, Children: newCh}
}

// ── Find ──────────────────────────────────────────────────────────────────────

// Find returns the path from root to the node containing key.
func (t BTree) Find(key string) (Path, error) {
	if key == "" {
		return nil, ErrEmptyKey
	}
	path, err := findPath(t.Root, key)
	if err != nil {
		return nil, fmt.Errorf("%w: %q", ErrKeyNotFound, key)
	}
	return path, nil
}

// ── Validation ────────────────────────────────────────────────────────────────

// ValidateNode checks B-Tree structural invariants after deserialization.
func ValidateNode(node BTreeNode, o Order, isRoot bool) error {
	n := len(node.Keys)
	if n == 0 && len(node.Children) == 0 {
		return nil // empty tree
	}
	if n > o.MaxKeys() {
		return fmt.Errorf("%w: node has %d keys, max is %d", ErrInvalidTree, n, o.MaxKeys())
	}
	if !isRoot && n < o.MinKeys() {
		return fmt.Errorf("%w: non-root node has %d keys, min is %d", ErrInvalidTree, n, o.MinKeys())
	}
	// Internal nodes must have exactly n+1 children.
	if len(node.Children) > 0 && len(node.Children) != n+1 {
		return fmt.Errorf("%w: internal node has %d keys and %d children (need %d)",
			ErrInvalidTree, n, len(node.Children), n+1)
	}
	// Keys must be sorted.
	for i := 1; i < n; i++ {
		if node.Keys[i] <= node.Keys[i-1] {
			return fmt.Errorf("%w: keys are not sorted at index %d", ErrInvalidTree, i)
		}
	}
	for _, child := range node.Children {
		if err := ValidateNode(child, o, false); err != nil {
			return err
		}
	}
	return nil
}

// ── Internal helpers ──────────────────────────────────────────────────────────

// descend returns the child index to follow when searching for key.
func descend(keys []string, key string) int {
	i := 0
	for i < len(keys) && key > keys[i] {
		i++
	}
	return i
}

// findPath walks the tree and builds a Path to the node containing key.
func findPath(node BTreeNode, key string) (Path, error) {
	i := descend(node.Keys, key)
	if i < len(node.Keys) && node.Keys[i] == key {
		return Path{{NodeKeys: cloneKeys(node.Keys), ChildIndex: -1}}, nil
	}
	if node.IsLeaf() {
		return nil, ErrKeyNotFound
	}
	sub, err := findPath(node.Children[i], key)
	if err != nil {
		return nil, err
	}
	return append(Path{{NodeKeys: cloneKeys(node.Keys), ChildIndex: i}}, sub...), nil
}

// rightmost returns the largest key in the subtree rooted at node.
func rightmost(node BTreeNode) string {
	if node.IsLeaf() {
		return node.Keys[len(node.Keys)-1]
	}
	return rightmost(node.Children[len(node.Children)-1])
}

// ── Slice helpers (always copy — immutability) ─────────────────────────────────

func cloneKeys(s []string) []string {
	if s == nil {
		return nil
	}
	c := make([]string, len(s))
	copy(c, s)
	return c
}

func cloneChildren(s []BTreeNode) []BTreeNode {
	if s == nil {
		return nil
	}
	c := make([]BTreeNode, len(s))
	copy(c, s)
	return c
}

func cloneNode(n BTreeNode) BTreeNode {
	return BTreeNode{Keys: cloneKeys(n.Keys), Children: cloneChildren(n.Children)}
}

func insertAt(s []string, i int, v string) []string {
	r := make([]string, len(s)+1)
	copy(r[:i], s[:i])
	r[i] = v
	copy(r[i+1:], s[i:])
	return r
}

func removeAt(s []string, i int) []string {
	r := make([]string, len(s)-1)
	copy(r[:i], s[:i])
	copy(r[i:], s[i+1:])
	return r
}

func replaceOneWithTwo(cs []BTreeNode, i int, a, b BTreeNode) []BTreeNode {
	r := make([]BTreeNode, len(cs)+1)
	copy(r[:i], cs[:i])
	r[i], r[i+1] = a, b
	copy(r[i+2:], cs[i+1:])
	return r
}

func prependStr(s string, ss []string) []string {
	r := make([]string, len(ss)+1)
	r[0] = s
	copy(r[1:], ss)
	return r
}

func prependNode(c BTreeNode, cs []BTreeNode) []BTreeNode {
	r := make([]BTreeNode, len(cs)+1)
	r[0] = c
	copy(r[1:], cs)
	return r
}
