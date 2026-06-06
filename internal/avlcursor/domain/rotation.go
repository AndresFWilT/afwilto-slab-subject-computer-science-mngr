package domain

// rotateRight performs a right rotation on node p with its left child q.
// Convention: balanceFactor 1=left-heavy, -1=right-heavy (matching legacy).
// Both p and q end up balanced (factor 0) after a simple rotation.
func rotateRight(t *CursorTable, p, q int) {
	ps := t.slots[p]
	qs := t.slots[q]
	ps.BalanceFactor = 0
	qs.BalanceFactor = 0
	ps.LeftIndex = qs.RightIndex // p.left = q.right
	qs.RightIndex = p            // q.right = p
	t.slots[p] = ps
	t.slots[q] = qs
}

// rotateLeft performs a left rotation on node p with its right child q.
func rotateLeft(t *CursorTable, p, q int) {
	ps := t.slots[p]
	qs := t.slots[q]
	ps.BalanceFactor = 0
	qs.BalanceFactor = 0
	ps.RightIndex = qs.LeftIndex // p.right = q.left
	qs.LeftIndex = p             // q.left = p
	t.slots[p] = ps
	t.slots[q] = qs
}

// doubleRotateRight performs a left-right (double right) rotation:
// left-rotate on q (p's left child), then right-rotate on p.
// Returns the new subtree root index.
func doubleRotateRight(t *CursorTable, p, q int) int {
	r := t.slots[q].RightIndex // r is q's right child
	qs := t.slots[q]
	rs := t.slots[r]
	ps := t.slots[p]

	qs.RightIndex = rs.LeftIndex // q.right = r.left
	rs.LeftIndex = q             // r.left = q
	ps.LeftIndex = rs.RightIndex // p.left = r.right
	rs.RightIndex = p            // r.right = p

	switch rs.BalanceFactor {
	case -1:
		qs.BalanceFactor = 1
		ps.BalanceFactor = 0
	case 0:
		qs.BalanceFactor = 0
		ps.BalanceFactor = 0
	case 1:
		qs.BalanceFactor = 0
		ps.BalanceFactor = -1
	}
	rs.BalanceFactor = 0

	t.slots[p] = ps
	t.slots[q] = qs
	t.slots[r] = rs
	return r
}

// doubleRotateLeft performs a right-left (double left) rotation:
// right-rotate on q (p's right child), then left-rotate on p.
// Returns the new subtree root index.
func doubleRotateLeft(t *CursorTable, p, q int) int {
	r := t.slots[q].LeftIndex // r is q's left child
	qs := t.slots[q]
	rs := t.slots[r]
	ps := t.slots[p]

	qs.LeftIndex = rs.RightIndex // q.left = r.right
	rs.RightIndex = q            // r.right = q
	ps.RightIndex = rs.LeftIndex // p.right = r.left
	rs.LeftIndex = p             // r.left = p

	switch rs.BalanceFactor {
	case -1:
		qs.BalanceFactor = 0
		ps.BalanceFactor = 1
	case 1:
		qs.BalanceFactor = -1
		ps.BalanceFactor = 0
	case 0:
		qs.BalanceFactor = 0
		ps.BalanceFactor = 0
	}
	rs.BalanceFactor = 0

	t.slots[p] = ps
	t.slots[q] = qs
	t.slots[r] = rs
	return r
}

// balanceDer rebalances node q after its LEFT subtree has shrunk (right side now taller).
// Returns the new subtree root (non-zero only if a rotation moved q down).
func balanceDer(t *CursorTable, q int, rotations *[]RotationType) int {
	tNode := 0
	switch t.slots[q].BalanceFactor {
	case 1: // was left-heavy → now balanced
		qs := t.slots[q]; qs.BalanceFactor = 0; t.slots[q] = qs
	case -1: // was right-heavy → now critically unbalanced
		right := t.slots[q].RightIndex
		switch t.slots[right].BalanceFactor {
		case 1:
			tNode = doubleRotateLeft(t, q, right)
			*rotations = append(*rotations, DoubleRotateLeft)
		case -1:
			rotateLeft(t, q, right)
			tNode = right
			*rotations = append(*rotations, RotateLeft)
		case 0: // special case: right child is balanced — rotation but no height change
			qs := t.slots[q]; rs := t.slots[right]
			qs.RightIndex = rs.LeftIndex
			rs.LeftIndex = q
			rs.BalanceFactor = 1
			t.slots[q] = qs; t.slots[right] = rs
			tNode = right
			*rotations = append(*rotations, RotateLeft)
		}
	case 0: // balanced → now right-heavy (propagate)
		qs := t.slots[q]; qs.BalanceFactor = -1; t.slots[q] = qs
	}
	return tNode
}

// balanceIzq rebalances node q after its RIGHT subtree has shrunk (left side now taller).
// Returns the new subtree root (non-zero only if a rotation moved q down).
func balanceIzq(t *CursorTable, q int, rotations *[]RotationType) int {
	tNode := 0
	switch t.slots[q].BalanceFactor {
	case -1: // was right-heavy → now balanced
		qs := t.slots[q]; qs.BalanceFactor = 0; t.slots[q] = qs
	case 1: // was left-heavy → now critically unbalanced
		left := t.slots[q].LeftIndex
		switch t.slots[left].BalanceFactor {
		case 1:
			rotateRight(t, q, left)
			tNode = left
			*rotations = append(*rotations, RotateRight)
		case -1:
			tNode = doubleRotateRight(t, q, left)
			*rotations = append(*rotations, DoubleRotateRight)
		case 0: // special case: left child is balanced — rotation but no height change
			qs := t.slots[q]; ls := t.slots[left]
			qs.LeftIndex = ls.RightIndex
			ls.RightIndex = q
			ls.BalanceFactor = -1
			t.slots[q] = qs; t.slots[left] = ls
			tNode = left
			*rotations = append(*rotations, RotateRight)
		}
	case 0: // balanced → now left-heavy (propagate)
		qs := t.slots[q]; qs.BalanceFactor = 1; t.slots[q] = qs
	}
	return tNode
}
