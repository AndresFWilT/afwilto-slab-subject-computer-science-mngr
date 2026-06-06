package domain

import "sort"

// FrequencyEntry is one row of the frequency table, used in responses.
type FrequencyEntry struct {
	Symbol    rune
	Frequency int
}

// FrequencyTable counts how many times each symbol appears in the input.
type FrequencyTable struct {
	counts map[rune]int
}

// BuildFrequencyTable counts symbol occurrences. Returns errors for empty
// input or input with fewer than two distinct symbols.
func BuildFrequencyTable(text string) (FrequencyTable, error) {
	if text == "" {
		return FrequencyTable{}, ErrEmptyInput
	}
	counts := make(map[rune]int)
	for _, r := range text {
		counts[r]++
	}
	if len(counts) < 2 {
		return FrequencyTable{}, ErrSingleCharacter
	}
	return FrequencyTable{counts: counts}, nil
}

// Entries returns frequency entries sorted alphabetically by symbol.
func (ft FrequencyTable) Entries() []FrequencyEntry {
	entries := make([]FrequencyEntry, 0, len(ft.counts))
	for sym, freq := range ft.counts {
		entries = append(entries, FrequencyEntry{Symbol: sym, Frequency: freq})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Symbol < entries[j].Symbol
	})
	return entries
}

// Counts returns the raw symbol→count map.
func (ft FrequencyTable) Counts() map[rune]int { return ft.counts }
