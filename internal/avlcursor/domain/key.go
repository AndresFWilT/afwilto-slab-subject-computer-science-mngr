package domain

import "strings"

// LetterSumKey returns the sum of 1-based letter positions for a word (a=1…z=26).
// Corrected from legacy: includes 'z' (legacy loop used j < 'z', excluding z).
// Case-insensitive; non-alpha characters contribute 0.
func LetterSumKey(word string) int {
	total := 0
	for _, r := range strings.ToLower(word) {
		if r >= 'a' && r <= 'z' {
			total += int(r-'a') + 1
		}
	}
	return total
}
