package domain

import "sort"

// CodeTable maps each symbol to its Huffman bit string.
type CodeTable map[rune]string

// AssignCodes walks the tree root→leaves, assigning "0" for left and "1" for right.
// Returns nil for a nil root.
func AssignCodes(root *HuffmanNode) CodeTable {
	table := make(CodeTable)
	if root == nil {
		return table
	}
	var walk func(*HuffmanNode, string)
	walk = func(node *HuffmanNode, prefix string) {
		if node == nil {
			return
		}
		if node.IsLeaf() {
			table[*node.Symbol] = prefix
			return
		}
		walk(node.Left, prefix+"0")
		walk(node.Right, prefix+"1")
	}
	walk(root, "")
	return table
}

// HuffmanCodeEntry is one row of the code table, sorted for display.
type HuffmanCodeEntry struct {
	Symbol    rune
	Code      string
	Frequency int
	BitLength int
}

// ToEntries converts the code table to a sorted slice: ascending by code length,
// then alphabetically by symbol.
func (ct CodeTable) ToEntries(ft FrequencyTable) []HuffmanCodeEntry {
	entries := make([]HuffmanCodeEntry, 0, len(ct))
	for sym, code := range ct {
		entries = append(entries, HuffmanCodeEntry{
			Symbol:    sym,
			Code:      code,
			Frequency: ft.Counts()[sym],
			BitLength: len(code),
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].BitLength != entries[j].BitLength {
			return entries[i].BitLength < entries[j].BitLength
		}
		return entries[i].Symbol < entries[j].Symbol
	})
	return entries
}
