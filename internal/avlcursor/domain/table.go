package domain

import "fmt"

// CursorTable is the flat array that represents the AVL tree via integer indices.
// Immutable — operations return a new table.
type CursorTable struct {
	Name      string
	Capacity  int
	RootIndex int
	slots     []CursorSlot
}

// NewCursorTable creates an empty cursor table with the given name and capacity.
// Row 0 is the metadata row; rows 1..capacity-1 are data slots linked as a free list.
func NewCursorTable(name string, capacity int) (CursorTable, error) {
	if len(name) == 0 || len(name) > 4 {
		return CursorTable{}, fmt.Errorf("%w: name must be 1–4 characters", ErrInvalidCursor)
	}
	if capacity < 2 || capacity > 200 {
		return CursorTable{}, fmt.Errorf("%w: capacity must be between 2 and 200", ErrInvalidCursor)
	}
	slots := make([]CursorSlot, capacity)
	for i := range slots {
		slots[i] = CursorSlot{Index: i}
	}
	t := CursorTable{Name: name, Capacity: capacity, RootIndex: 0, slots: slots}
	t.rebuildFreeList()
	return t, nil
}

// SlotAt returns the slot at index i (read-only).
func (t CursorTable) SlotAt(i int) CursorSlot { return t.slots[i] }

// NextFreeSlot returns the first empty data slot index, or 0 if full.
func (t CursorTable) NextFreeSlot() int {
	for i := 1; i < t.Capacity; i++ {
		if t.slots[i].Key == "" {
			return i
		}
	}
	return 0
}

// Slots returns all slots including the metadata row at index 0.
// The metadata row has LeftIndex = RootIndex and RightIndex = NextFreeSlot.
func (t CursorTable) Slots() []CursorSlot {
	out := make([]CursorSlot, len(t.slots))
	copy(out, t.slots)
	out[0].LeftIndex = t.RootIndex
	out[0].RightIndex = t.NextFreeSlot()
	return out
}

// copy returns a deep copy of the table.
func (t CursorTable) copy() CursorTable {
	slots := make([]CursorSlot, len(t.slots))
	copy(slots, t.slots)
	return CursorTable{Name: t.Name, Capacity: t.Capacity, RootIndex: t.RootIndex, slots: slots}
}

// setSlot replaces the slot at index i (mutates in place — only called on a copy).
func (t *CursorTable) setSlot(i int, s CursorSlot) { t.slots[i] = s }

// clearSlot zeroes a data slot and returns it to the free list.
func (t *CursorTable) clearSlot(i int) {
	t.slots[i] = CursorSlot{Index: i}
	t.rebuildFreeList()
}

// RestoreTree reconstructs a CursorTable from the slot data received in an HTTP request.
func RestoreTree(name string, capacity, rootIndex int, slotData []CursorSlot) (CursorTable, error) {
	if len(name) == 0 || len(name) > 4 {
		return CursorTable{}, fmt.Errorf("%w: name must be 1–4 characters", ErrInvalidCursor)
	}
	if capacity < 2 || capacity > 200 {
		return CursorTable{}, fmt.Errorf("%w: capacity must be between 2 and 200", ErrInvalidCursor)
	}
	slots := make([]CursorSlot, capacity)
	for i := range slots {
		slots[i] = CursorSlot{Index: i}
	}
	for _, s := range slotData {
		if s.Index > 0 && s.Index < capacity {
			slots[s.Index] = s
		}
	}
	t := CursorTable{Name: name, Capacity: capacity, RootIndex: rootIndex, slots: slots}
	t.rebuildFreeList()
	return t, nil
}

// rebuildFreeList chains empty slots via RightIndex so the free list is always consistent.
func (t *CursorTable) rebuildFreeList() {
	last := -1
	for i := t.Capacity - 1; i >= 1; i-- {
		if t.slots[i].Key == "" {
			sl := t.slots[i]
			if last == -1 {
				sl.RightIndex = 0
			} else {
				sl.RightIndex = last
			}
			t.slots[i] = sl
			last = i
		}
	}
}
