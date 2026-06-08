package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// MidSquareResult is the output of the Mid-Square hash method.
type MidSquareResult struct {
	HashIndex     int
	Key           int
	Squared       int64
	Binary        string
	MidStart      int
	MidEnd        int
	ExtractedBits string
	Computation   string
}

// MidSquare squares the key, converts to binary, extracts bitWidth middle bits.
// Uses int64 for squaring to prevent overflow on keys up to ~3 billion.
func MidSquare(key, bitWidth int) (MidSquareResult, error) {
	if key < 0 {
		return MidSquareResult{}, ErrNegativeKey
	}
	if bitWidth <= 0 || bitWidth > 32 {
		return MidSquareResult{}, ErrInvalidBitWidth
	}

	squared := int64(key) * int64(key)
	binary := strconv.FormatInt(squared, 2)

	// Pad binary to at least bitWidth so extraction always succeeds.
	if len(binary) < bitWidth {
		binary = strings.Repeat("0", bitWidth-len(binary)) + binary
	}

	n := len(binary)
	mid := n / 2
	start := mid - bitWidth/2
	end := start + bitWidth

	// Clamp to valid range.
	if start < 0 {
		start = 0
		end = bitWidth
	}
	if end > n {
		end = n
		start = end - bitWidth
		if start < 0 {
			start = 0
		}
	}

	extractedBits := binary[start:end]
	hashIndex, _ := strconv.ParseInt(extractedBits, 2, 64)

	return MidSquareResult{
		HashIndex:     int(hashIndex),
		Key:           key,
		Squared:       squared,
		Binary:        binary,
		MidStart:      start,
		MidEnd:        end,
		ExtractedBits: extractedBits,
		Computation: fmt.Sprintf("%d² = %d → binary: %s → middle %d bits [%d:%d]: %s → decimal: %d",
			key, squared, binary, bitWidth, start, end, extractedBits, hashIndex),
	}, nil
}
