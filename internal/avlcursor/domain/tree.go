package domain

import "fmt"

// AVLCursorTree is the aggregate root: an AVL tree stored as a cursor (flat array).
// All operations return new trees — the receiver is never modified.
type AVLCursorTree struct {
	Table CursorTable
}

// ── Insert ────────────────────────────────────────────────────────────────────

// Insert adds key to the cursor using the AVL insert algorithm (pivot technique).
// Comparison is by LetterSumKey. Returns ErrKeyExists on duplicate letter-sum.
func (tree AVLCursorTree) Insert(key string) (AVLCursorTree, InsertResult, error) {
	if key == "" {
		return tree, InsertResult{}, ErrEmptyKey
	}
	keySum := LetterSumKey(key)
	rotations := []RotationType{}

	nextFree := tree.Table.NextFreeSlot()
	if nextFree == 0 {
		return tree, InsertResult{}, ErrTableFull
	}

	t := tree.Table.copy()

	// Place key at the free slot.
	t.slots[nextFree] = CursorSlot{Index: nextFree, Key: key}

	if t.RootIndex == 0 {
		t.RootIndex = nextFree
		t.rebuildFreeList()
		return AVLCursorTree{Table: t}, InsertResult{
			Key: key, LetterSumKeyValue: keySum, PlacedAtIndex: nextFree,
			RotationsPerformed: rotations,
		}, nil
	}

	// Navigate tree: track pivot (last node with non-zero balance) and its parent.
	pp, q, pivote, p := 0, 0, t.RootIndex, t.RootIndex

	for t.slots[p].Key != "" {
		if t.slots[p].BalanceFactor != 0 {
			pp = q
			pivote = p
		}
		nodeSum := LetterSumKey(t.slots[p].Key)
		if nodeSum == keySum {
			// Duplicate: undo slot allocation, return original tree.
			t.slots[nextFree] = CursorSlot{Index: nextFree}
			return tree, InsertResult{}, fmt.Errorf("%w: %q", ErrKeyExists, key)
		}
		q = p
		if keySum < nodeSum {
			p = t.slots[p].LeftIndex
		} else {
			p = t.slots[p].RightIndex
		}
	}

	// Link new node to parent q.
	qs := t.slots[q]
	if keySum < LetterSumKey(qs.Key) {
		qs.LeftIndex = nextFree
	} else {
		qs.RightIndex = nextFree
	}
	t.slots[q] = qs

	// Determine direction from pivot and child s toward the insertion.
	pivotSum := LetterSumKey(t.slots[pivote].Key)
	var s, altura int
	if keySum < pivotSum {
		s = t.slots[pivote].LeftIndex
		altura = 1 // inserted to the left
	} else {
		s = t.slots[pivote].RightIndex
		altura = -1 // inserted to the right
	}

	// Update balance factors from s down to the new node.
	p = s
	for p != nextFree && p != 0 {
		pSum := LetterSumKey(t.slots[p].Key)
		sl := t.slots[p]
		if keySum < pSum {
			sl.BalanceFactor = 1
			t.slots[p] = sl
			p = t.slots[p].LeftIndex
		} else {
			sl.BalanceFactor = -1
			t.slots[p] = sl
			p = t.slots[p].RightIndex
		}
	}

	// Update pivot's balance factor.
	pivotSlot := t.slots[pivote]
	if pivotSlot.BalanceFactor == 0 {
		// Pivot was balanced; height increased but no rotation needed.
		pivotSlot.BalanceFactor = altura
		t.slots[pivote] = pivotSlot
	} else if pivotSlot.BalanceFactor+altura == 0 {
		// Insertion in the shorter subtree; tree becomes balanced.
		pivotSlot.BalanceFactor = 0
		t.slots[pivote] = pivotSlot
	} else {
		// Need rotation.
		if altura == 1 { // inserted to left side of pivot
			if t.slots[s].BalanceFactor == 1 {
				rotateRight(&t, pivote, s)
				rotations = append(rotations, RotateRight)
			} else {
				s = doubleRotateRight(&t, pivote, s)
				rotations = append(rotations, DoubleRotateRight)
			}
		} else { // inserted to right side of pivot
			if t.slots[s].BalanceFactor == -1 {
				rotateLeft(&t, pivote, s)
				rotations = append(rotations, RotateLeft)
			} else {
				s = doubleRotateLeft(&t, pivote, s)
				rotations = append(rotations, DoubleRotateLeft)
			}
		}
		// Reattach rotated subtree.
		if pp == 0 {
			t.RootIndex = s
		} else if t.slots[pp].LeftIndex == pivote {
			pps := t.slots[pp]; pps.LeftIndex = s; t.slots[pp] = pps
		} else {
			pps := t.slots[pp]; pps.RightIndex = s; t.slots[pp] = pps
		}
	}

	t.rebuildFreeList()
	return AVLCursorTree{Table: t}, InsertResult{
		Key: key, LetterSumKeyValue: keySum, PlacedAtIndex: nextFree,
		RotationsPerformed: rotations,
	}, nil
}

// ── Delete ────────────────────────────────────────────────────────────────────

// Delete removes key from the cursor using the stack-based AVL delete algorithm.
func (tree AVLCursorTree) Delete(key string) (AVLCursorTree, DeleteResult, error) {
	if key == "" {
		return tree, DeleteResult{}, ErrEmptyKey
	}
	keySum := LetterSumKey(key)
	rotations := []RotationType{}

	if tree.Table.RootIndex == 0 {
		return tree, DeleteResult{}, fmt.Errorf("%w: %q", ErrKeyNotFound, key)
	}

	t := tree.Table.copy()

	// Search with stack.
	stack := make([]int, 0, t.Capacity)
	p := t.RootIndex
	found := false
	for p != 0 {
		stack = append(stack, p)
		nodeSum := LetterSumKey(t.slots[p].Key)
		if keySum < nodeSum {
			p = t.slots[p].LeftIndex
		} else if keySum > nodeSum {
			p = t.slots[p].RightIndex
		} else {
			found = true
			break
		}
	}
	if !found {
		return tree, DeleteResult{}, fmt.Errorf("%w: %q", ErrKeyNotFound, key)
	}

	// p is the target (top of stack).
	stack = stack[:len(stack)-1] // pop p
	freedIndex := p

	ps := t.slots[p]
	noLeft := ps.LeftIndex == 0
	noRight := ps.RightIndex == 0

	// Reusable helper: propagate balance up the remaining stack.
	propagate := func(deletedSum, tNode int) {
		for len(stack) > 0 {
			q := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if tNode != 0 {
				if deletedSum < LetterSumKey(t.slots[q].Key) {
					qs := t.slots[q]; qs.LeftIndex = tNode; t.slots[q] = qs
				} else {
					qs := t.slots[q]; qs.RightIndex = tNode; t.slots[q] = qs
				}
				tNode = 0
			}
			if deletedSum < LetterSumKey(t.slots[q].Key) {
				tNode = balanceDer(&t, q, &rotations)
			} else {
				tNode = balanceIzq(&t, q, &rotations)
			}
		}
		if tNode != 0 {
			t.RootIndex = tNode
		}
	}

	if noLeft && noRight {
		// Leaf: just remove it.
		t.clearSlot(p)
		if len(stack) == 0 {
			t.RootIndex = 0
		} else {
			q := stack[len(stack)-1]; stack = stack[:len(stack)-1]
			if keySum < LetterSumKey(t.slots[q].Key) {
				qs := t.slots[q]; qs.LeftIndex = 0; t.slots[q] = qs
				tNode := balanceDer(&t, q, &rotations)
				propagate(keySum, tNode)
			} else {
				qs := t.slots[q]; qs.RightIndex = 0; t.slots[q] = qs
				tNode := balanceIzq(&t, q, &rotations)
				propagate(keySum, tNode)
			}
		}
	} else if !noLeft && noRight {
		// Only left child.
		child := ps.LeftIndex
		t.clearSlot(p)
		if len(stack) == 0 {
			t.RootIndex = child
		} else {
			q := stack[len(stack)-1]; stack = stack[:len(stack)-1]
			if keySum < LetterSumKey(t.slots[q].Key) {
				qs := t.slots[q]; qs.LeftIndex = child; t.slots[q] = qs
				tNode := balanceDer(&t, q, &rotations)
				propagate(keySum, tNode)
			} else {
				qs := t.slots[q]; qs.RightIndex = child; t.slots[q] = qs
				tNode := balanceIzq(&t, q, &rotations)
				propagate(keySum, tNode)
			}
		}
	} else if noLeft && !noRight {
		// Only right child.
		child := ps.RightIndex
		t.clearSlot(p)
		if len(stack) == 0 {
			t.RootIndex = child
		} else {
			q := stack[len(stack)-1]; stack = stack[:len(stack)-1]
			if keySum < LetterSumKey(t.slots[q].Key) {
				qs := t.slots[q]; qs.LeftIndex = child; t.slots[q] = qs
				tNode := balanceDer(&t, q, &rotations)
				propagate(keySum, tNode)
			} else {
				qs := t.slots[q]; qs.RightIndex = child; t.slots[q] = qs
				tNode := balanceIzq(&t, q, &rotations)
				propagate(keySum, tNode)
			}
		}
	} else {
		// Two children: replace with in-order successor (leftmost of right subtree).
		stack = append(stack, p) // push p back to track it in stack
		r := p
		succParent := 0
		succ := t.slots[r].RightIndex
		for t.slots[succ].LeftIndex != 0 {
			stack = append(stack, succ)
			succParent = succ
			succ = t.slots[succ].LeftIndex
		}
		// Replace p's key with successor's key.
		succKey := t.slots[succ].Key
		succSum := LetterSumKey(succKey)
		rs := t.slots[r]; rs.Key = succKey; t.slots[r] = rs

		// Remove successor from its position.
		succRight := t.slots[succ].RightIndex
		freedIndex = succ
		t.clearSlot(succ)

		// Pop p from stack (it's still in the tree with a new key).
		stack = stack[:len(stack)-1]

		var tNode int
		if succParent != 0 {
			qs := t.slots[succParent]; qs.LeftIndex = succRight; t.slots[succParent] = qs
			if len(stack) > 0 {
				tNode = balanceDer(&t, succParent, &rotations)
			}
		} else {
			// Successor was direct right child of p (now r).
			rs2 := t.slots[r]; rs2.RightIndex = succRight; t.slots[r] = rs2
			if len(stack) > 0 {
				tNode = balanceIzq(&t, r, &rotations)
			}
		}
		propagate(succSum, tNode)
	}

	t.rebuildFreeList()
	return AVLCursorTree{Table: t}, DeleteResult{
		Key: key, LetterSumKeyValue: keySum, FreedIndex: freedIndex,
		RotationsPerformed: rotations,
	}, nil
}
