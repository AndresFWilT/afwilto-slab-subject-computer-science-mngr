package domain

import (
	"fmt"
	"sort"
)

const overflowSlots = 4

// Disperse builds a new DispersionTable from the given modulus and entries.
// Entries are inserted in order; collisions are appended to the end of the
// bucket chain (FIFO). The capacity is len(entries) + overflowSlots.
func Disperse(modulus int, entries []Entry) (DispersionTable, error) {
	if !IsPrime(modulus) {
		return DispersionTable{}, ErrNotPrime
	}

	seen := make(map[int]bool, len(entries))
	for _, e := range entries {
		if seen[e.Key] {
			return DispersionTable{}, fmt.Errorf("%w: key %d", ErrDuplicateKey, e.Key)
		}
		seen[e.Key] = true
	}

	capacity := len(entries) + overflowSlots

	// headPos: bucket module → 1-indexed position of chain head (-1 = empty)
	headPos := make(map[int]int, modulus)
	// tailPos: bucket module → 1-indexed position of chain tail
	tailPos := make(map[int]int, modulus)

	// dataMap: 1-indexed position → Slot (easier to mutate than a slice)
	dataMap := make(map[int]Slot, capacity)
	for i := 1; i <= capacity; i++ {
		dataMap[i] = Slot{Position: i}
	}

	for i, e := range entries {
		pos := i + 1 // 1-indexed
		bucket := e.Key % modulus
		dataMap[pos] = Slot{Position: pos, Key: e.Key, Value: e.Value, NextCursor: 0}

		if _, ok := headPos[bucket]; !ok {
			headPos[bucket] = pos
		} else {
			// Append to chain tail
			tail := tailPos[bucket]
			s := dataMap[tail]
			s.NextCursor = pos
			dataMap[tail] = s
		}
		tailPos[bucket] = pos
	}

	// Link empty slots into available-space chain
	firstEmpty := len(entries) + 1
	for i := firstEmpty; i <= capacity; i++ {
		s := dataMap[i]
		if i < capacity {
			s.NextCursor = i + 1
		}
		dataMap[i] = s
	}

	nextAvail := 0
	if len(entries) < capacity {
		nextAvail = firstEmpty
	}

	dataArray := slotsFromMap(dataMap, capacity)
	bucketHeads := buildBucketHeads(headPos, dataMap)

	return DispersionTable{
		Modulus:       modulus,
		BucketHeads:   bucketHeads,
		DataArray:     dataArray,
		NextAvailable: nextAvail,
		Capacity:      capacity,
	}, nil
}

// Remove deletes the entry with the given key from the table.
// Updates chain pointers (predecessor's cursor skips removed slot) and adds
// the freed slot to the head of the available-space chain.
func Remove(table DispersionTable, key int) (DispersionTable, error) {
	// Find the key's slot
	keyIdx := -1
	for i, s := range table.DataArray {
		if s.Key == key {
			keyIdx = i
			break
		}
	}
	if keyIdx == -1 {
		return DispersionTable{}, ErrKeyNotFound
	}

	slot := table.DataArray[keyIdx]
	slotPos := slot.Position
	slotNext := slot.NextCursor

	// Mutable copies
	newData := make([]Slot, len(table.DataArray))
	copy(newData, table.DataArray)
	newBuckets := make([]BucketHead, len(table.BucketHeads))
	copy(newBuckets, table.BucketHeads)

	// Determine if this slot is a chain head
	headIdx := -1
	for i, bh := range newBuckets {
		if bh.HeadPosition == slotPos {
			headIdx = i
			break
		}
	}

	if headIdx != -1 {
		// Update bucket head to the slot's successor
		if slotNext == 0 {
			// Bucket becomes empty — remove from BucketHeads
			newBuckets = append(newBuckets[:headIdx], newBuckets[headIdx+1:]...)
		} else {
			newBuckets[headIdx].HeadPosition = slotNext
		}
	} else {
		// Find predecessor (its NextCursor points to slotPos)
		for i, s := range newData {
			if s.NextCursor == slotPos {
				newData[i].NextCursor = slotNext
				break
			}
		}
	}

	// Free the slot: join the available-space chain
	newData[keyIdx] = Slot{
		Position:   slotPos,
		Key:        0,
		Value:      "",
		NextCursor: table.NextAvailable,
	}

	// Rebuild Chain display fields from scratch
	dataMap := make(map[int]Slot, len(newData))
	for _, s := range newData {
		dataMap[s.Position] = s
	}
	rebuilt := rebuildChains(newBuckets, dataMap)

	return DispersionTable{
		Modulus:       table.Modulus,
		BucketHeads:   rebuilt,
		DataArray:     newData,
		NextAvailable: slotPos,
		Capacity:      table.Capacity,
	}, nil
}

// Search finds a key by walking the bucket chain from its head.
// Returns the traversal path (positions visited) and whether the key was found.
func Search(table DispersionTable, key int) SearchResult {
	bucket := key % table.Modulus

	headPos := 0
	for _, bh := range table.BucketHeads {
		if bh.Module == bucket {
			headPos = bh.HeadPosition
			break
		}
	}

	if headPos == 0 {
		return SearchResult{Found: false, BucketModule: bucket, TraversalPath: []int{}}
	}

	dataMap := make(map[int]Slot, len(table.DataArray))
	for _, s := range table.DataArray {
		dataMap[s.Position] = s
	}

	path := make([]int, 0)
	pos := headPos
	for pos != 0 {
		s, ok := dataMap[pos]
		if !ok {
			break
		}
		path = append(path, pos)
		if s.Key == key {
			return SearchResult{
				Found:         true,
				BucketModule:  bucket,
				TraversalPath: path,
				SlotPosition:  pos,
			}
		}
		pos = s.NextCursor
	}

	return SearchResult{Found: false, BucketModule: bucket, TraversalPath: path}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func slotsFromMap(m map[int]Slot, capacity int) []Slot {
	result := make([]Slot, capacity)
	for i := 1; i <= capacity; i++ {
		result[i-1] = m[i]
	}
	return result
}

func buildBucketHeads(headPos map[int]int, dataMap map[int]Slot) []BucketHead {
	var bhs []BucketHead
	for bucket, head := range headPos {
		chain := walkChain(head, dataMap)
		if len(chain) > 0 {
			bhs = append(bhs, BucketHead{Module: bucket, HeadPosition: head, Chain: chain})
		}
	}
	sort.Slice(bhs, func(i, j int) bool { return bhs[i].Module < bhs[j].Module })
	return bhs
}

func rebuildChains(bhs []BucketHead, dataMap map[int]Slot) []BucketHead {
	result := make([]BucketHead, 0, len(bhs))
	for _, bh := range bhs {
		chain := walkChain(bh.HeadPosition, dataMap)
		if len(chain) > 0 {
			result = append(result, BucketHead{
				Module:       bh.Module,
				HeadPosition: bh.HeadPosition,
				Chain:        chain,
			})
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Module < result[j].Module })
	return result
}

func walkChain(head int, dataMap map[int]Slot) []int {
	var chain []int
	pos := head
	for pos != 0 {
		s, ok := dataMap[pos]
		if !ok || s.Key == 0 {
			break
		}
		chain = append(chain, s.Key)
		pos = s.NextCursor
	}
	return chain
}
