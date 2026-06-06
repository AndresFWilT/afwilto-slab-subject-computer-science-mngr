package domain

import "container/heap"

// Build constructs the Huffman tree from a FrequencyTable using a min-priority
// queue (O(n log n)). Tie-breaking is deterministic: lower frequency first;
// among equal frequencies, leaf before internal node; then by MinSymbol ascending.
func Build(ft FrequencyTable) *HuffmanNode {
	h := &nodeHeap{}
	for sym, freq := range ft.Counts() {
		s := sym
		heap.Push(h, &HuffmanNode{Symbol: &s, Frequency: freq, MinSymbol: sym})
	}

	for h.Len() > 1 {
		left := heap.Pop(h).(*HuffmanNode)
		right := heap.Pop(h).(*HuffmanNode)
		minSym := left.MinSymbol
		if right.MinSymbol < minSym {
			minSym = right.MinSymbol
		}
		merged := &HuffmanNode{
			Frequency: left.Frequency + right.Frequency,
			MinSymbol: minSym,
			Left:      left,
			Right:     right,
		}
		heap.Push(h, merged)
	}

	return heap.Pop(h).(*HuffmanNode)
}

// ── Min-heap of *HuffmanNode ──────────────────────────────────────────────────

type nodeHeap []*HuffmanNode

func (h nodeHeap) Len() int { return len(h) }

func (h nodeHeap) Less(i, j int) bool {
	a, b := h[i], h[j]
	if a.Frequency != b.Frequency {
		return a.Frequency < b.Frequency
	}
	// Leaf before internal node at equal frequency.
	aLeaf := a.IsLeaf()
	bLeaf := b.IsLeaf()
	if aLeaf != bLeaf {
		return aLeaf
	}
	// Alphabetically smaller min-symbol first.
	return a.MinSymbol < b.MinSymbol
}

func (h nodeHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *nodeHeap) Push(x any)         { *h = append(*h, x.(*HuffmanNode)) }
func (h *nodeHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}
