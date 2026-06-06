package domain

// color is the Red-Black colour of a node.
type color int

const (
	black color = 0
	red   color = 1
)

// node is an internal tree node. Unexported: callers always interact through the Tree aggregate.
type node struct {
	key    int
	color  color
	parent *node
	left   *node
	right  *node
}

// Tree is the Red-Black Tree aggregate root.
// Zero value is not usable — always construct with New().
type Tree struct {
	root *node
	null *node // sentinel: all NIL leaves point here
	size int
}

// New returns an initialised, empty Red-Black Tree.
func New() *Tree {
	sentinel := &node{color: black}
	return &Tree{root: sentinel, null: sentinel}
}

// Size returns the number of keys stored.
func (t *Tree) Size() int { return t.size }

// IsEmpty reports whether the tree holds no keys.
func (t *Tree) IsEmpty() bool { return t.root == t.null }

// ── Public mutators ───────────────────────────────────────────────────────────

// Insert adds key to the tree.
// Returns ErrDuplicateKey if the key is already present.
func (t *Tree) Insert(key int) error {
	if t.search(t.root, key) != t.null {
		return ErrDuplicateKey
	}

	n := &node{
		key:   key,
		color: red,
		left:  t.null,
		right: t.null,
	}

	var parent *node
	cur := t.root

	for cur != t.null {
		parent = cur
		if n.key < cur.key {
			cur = cur.left
		} else {
			cur = cur.right
		}
	}

	n.parent = parent
	switch {
	case parent == nil:
		t.root = n
	case n.key < parent.key:
		parent.left = n
	default:
		parent.right = n
	}

	t.size++

	if n.parent == nil {
		n.color = black
		return nil
	}
	if n.parent.parent == nil {
		return nil
	}

	t.insertFixup(n)
	return nil
}

// Delete removes key from the tree.
// Returns ErrKeyNotFound if the key is absent.
func (t *Tree) Delete(key int) error {
	z := t.search(t.root, key)
	if z == t.null {
		return ErrKeyNotFound
	}
	t.delete(z)
	t.size--
	return nil
}

// ── Public queries ────────────────────────────────────────────────────────────

// Search reports whether key exists in the tree.
func (t *Tree) Search(key int) bool {
	return t.search(t.root, key) != t.null
}

// InOrder returns keys in ascending order (left → root → right).
func (t *Tree) InOrder() []int {
	out := make([]int, 0, t.size)
	t.inOrder(t.root, &out)
	return out
}

// PreOrder returns keys in pre-order (root → left → right).
func (t *Tree) PreOrder() []int {
	out := make([]int, 0, t.size)
	t.preOrder(t.root, &out)
	return out
}

// PostOrder returns keys in post-order (left → right → root).
func (t *Tree) PostOrder() []int {
	out := make([]int, 0, t.size)
	t.postOrder(t.root, &out)
	return out
}

// Minimum returns the smallest key.
// Returns ErrEmptyTree if the tree is empty.
func (t *Tree) Minimum() (int, error) {
	if t.IsEmpty() {
		return 0, ErrEmptyTree
	}
	return t.minimum(t.root).key, nil
}

// Maximum returns the largest key.
// Returns ErrEmptyTree if the tree is empty.
func (t *Tree) Maximum() (int, error) {
	if t.IsEmpty() {
		return 0, ErrEmptyTree
	}
	return t.maximum(t.root).key, nil
}

// Snapshot returns an immutable structural view of the tree for visualisation.
// Returns nil when the tree is empty.
func (t *Tree) Snapshot() *NodeSnapshot {
	if t.IsEmpty() {
		return nil
	}
	return t.snapshot(t.root)
}

// ── Private helpers ───────────────────────────────────────────────────────────

func (t *Tree) search(n *node, key int) *node {
	for n != t.null && key != n.key {
		if key < n.key {
			n = n.left
		} else {
			n = n.right
		}
	}
	return n
}

func (t *Tree) inOrder(n *node, out *[]int) {
	if n != t.null {
		t.inOrder(n.left, out)
		*out = append(*out, n.key)
		t.inOrder(n.right, out)
	}
}

func (t *Tree) preOrder(n *node, out *[]int) {
	if n != t.null {
		*out = append(*out, n.key)
		t.preOrder(n.left, out)
		t.preOrder(n.right, out)
	}
}

func (t *Tree) postOrder(n *node, out *[]int) {
	if n != t.null {
		t.postOrder(n.left, out)
		t.postOrder(n.right, out)
		*out = append(*out, n.key)
	}
}

func (t *Tree) minimum(n *node) *node {
	for n.left != t.null {
		n = n.left
	}
	return n
}

func (t *Tree) maximum(n *node) *node {
	for n.right != t.null {
		n = n.right
	}
	return n
}

func (t *Tree) snapshot(n *node) *NodeSnapshot {
	if n == t.null {
		return nil
	}
	c := "black"
	if n.color == red {
		c = "red"
	}
	return &NodeSnapshot{
		Key:   n.key,
		Color: c,
		Left:  t.snapshot(n.left),
		Right: t.snapshot(n.right),
	}
}

// ── Rotations ─────────────────────────────────────────────────────────────────

func (t *Tree) leftRotate(x *node) {
	y := x.right
	x.right = y.left
	if y.left != t.null {
		y.left.parent = x
	}
	y.parent = x.parent
	switch {
	case x.parent == nil:
		t.root = y
	case x == x.parent.left:
		x.parent.left = y
	default:
		x.parent.right = y
	}
	y.left = x
	x.parent = y
}

func (t *Tree) rightRotate(x *node) {
	y := x.left
	x.left = y.right
	if y.right != t.null {
		y.right.parent = x
	}
	y.parent = x.parent
	switch {
	case x.parent == nil:
		t.root = y
	case x == x.parent.right:
		x.parent.right = y
	default:
		x.parent.left = y
	}
	y.right = x
	x.parent = y
}

// transplant replaces subtree rooted at u with subtree rooted at v.
func (t *Tree) transplant(u, v *node) {
	switch {
	case u.parent == nil:
		t.root = v
	case u == u.parent.left:
		u.parent.left = v
	default:
		u.parent.right = v
	}
	v.parent = u.parent
}

// ── Insert fixup ──────────────────────────────────────────────────────────────

func (t *Tree) insertFixup(k *node) {
	for k.parent.color == red {
		if k.parent == k.parent.parent.right {
			uncle := k.parent.parent.left
			if uncle.color == red {
				// Case 1: uncle is red → recolour
				uncle.color = black
				k.parent.color = black
				k.parent.parent.color = red
				k = k.parent.parent
			} else {
				if k == k.parent.left {
					// Case 2: uncle is black, k is left child → right-rotate parent
					k = k.parent
					t.rightRotate(k)
				}
				// Case 3: uncle is black, k is right child → left-rotate grandparent
				k.parent.color = black
				k.parent.parent.color = red
				t.leftRotate(k.parent.parent)
			}
		} else {
			uncle := k.parent.parent.right
			if uncle.color == red {
				uncle.color = black
				k.parent.color = black
				k.parent.parent.color = red
				k = k.parent.parent
			} else {
				if k == k.parent.right {
					k = k.parent
					t.leftRotate(k)
				}
				k.parent.color = black
				k.parent.parent.color = red
				t.rightRotate(k.parent.parent)
			}
		}
		if k == t.root {
			break
		}
	}
	t.root.color = black
}

// ── Delete fixup ──────────────────────────────────────────────────────────────

func (t *Tree) delete(z *node) {
	y := z
	yOrigColor := y.color
	var x *node

	switch {
	case z.left == t.null:
		x = z.right
		t.transplant(z, z.right)
	case z.right == t.null:
		x = z.left
		t.transplant(z, z.left)
	default:
		// Two children: find in-order successor (minimum of right subtree)
		y = t.minimum(z.right)
		yOrigColor = y.color
		x = y.right
		if y.parent == z {
			x.parent = y
		} else {
			t.transplant(y, y.right)
			y.right = z.right
			y.right.parent = y
		}
		t.transplant(z, y)
		y.left = z.left
		y.left.parent = y
		y.color = z.color
	}

	if yOrigColor == black {
		t.deleteFixup(x)
	}
}

func (t *Tree) deleteFixup(x *node) {
	for x != t.root && x.color == black {
		if x == x.parent.left {
			sibling := x.parent.right
			if sibling.color == red {
				// Case 1: sibling is red
				sibling.color = black
				x.parent.color = red
				t.leftRotate(x.parent)
				sibling = x.parent.right
			}
			if sibling.left.color == black && sibling.right.color == black {
				// Case 2: sibling's children are both black
				sibling.color = red
				x = x.parent
			} else {
				if sibling.right.color == black {
					// Case 3: sibling's right child is black
					sibling.left.color = black
					sibling.color = red
					t.rightRotate(sibling)
					sibling = x.parent.right
				}
				// Case 4: sibling's right child is red
				sibling.color = x.parent.color
				x.parent.color = black
				sibling.right.color = black
				t.leftRotate(x.parent)
				x = t.root
			}
		} else {
			sibling := x.parent.left
			if sibling.color == red {
				sibling.color = black
				x.parent.color = red
				t.rightRotate(x.parent)
				sibling = x.parent.left
			}
			if sibling.right.color == black && sibling.left.color == black {
				sibling.color = red
				x = x.parent
			} else {
				if sibling.left.color == black {
					sibling.right.color = black
					sibling.color = red
					t.leftRotate(sibling)
					sibling = x.parent.left
				}
				sibling.color = x.parent.color
				x.parent.color = black
				sibling.left.color = black
				t.rightRotate(x.parent)
				x = t.root
			}
		}
	}
	x.color = black
}
