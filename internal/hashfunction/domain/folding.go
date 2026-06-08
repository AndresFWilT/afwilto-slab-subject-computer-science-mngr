package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// FoldingResult is the output of the Folding (XOR) hash method.
type FoldingResult struct {
	HashIndex   int
	Key         int
	Binary      string
	Chunks      []string
	XORSteps    []string
	ResultBits  string
	Computation string
}

// Folding converts the key to binary, splits into bitWidth-wide chunks (padding
// the leftmost chunk with leading zeros), XORs all chunks, and returns the result.
func Folding(key, bitWidth int) (FoldingResult, error) {
	if key < 0 {
		return FoldingResult{}, ErrNegativeKey
	}
	if bitWidth <= 0 || bitWidth > 32 {
		return FoldingResult{}, ErrInvalidBitWidth
	}

	binary := strconv.FormatInt(int64(key), 2)

	// Pad on the left to make length a multiple of bitWidth.
	padded := binary
	if len(binary)%bitWidth != 0 {
		pad := bitWidth - (len(binary) % bitWidth)
		padded = strings.Repeat("0", pad) + binary
	}

	// Split into chunks, left to right.
	var chunks []string
	for i := 0; i < len(padded); i += bitWidth {
		chunks = append(chunks, padded[i:i+bitWidth])
	}

	// XOR all chunks and collect step descriptions.
	var xorSteps []string
	acc := int64(0)
	if len(chunks) > 0 {
		acc, _ = strconv.ParseInt(chunks[0], 2, 64)
	}
	for i := 1; i < len(chunks); i++ {
		val, _ := strconv.ParseInt(chunks[i], 2, 64)
		newAcc := acc ^ val
		xorSteps = append(xorSteps, fmt.Sprintf("%s XOR %s = %s",
			fmt.Sprintf("%0*b", bitWidth, acc),
			fmt.Sprintf("%0*b", bitWidth, val),
			fmt.Sprintf("%0*b", bitWidth, newAcc)))
		acc = newAcc
	}

	result := int(acc)
	resultBits := fmt.Sprintf("%0*b", bitWidth, result)

	return FoldingResult{
		HashIndex:   result,
		Key:         key,
		Binary:      binary,
		Chunks:      chunks,
		XORSteps:    xorSteps,
		ResultBits:  resultBits,
		Computation: fmt.Sprintf("%d → binary: %s → chunks %v → XOR all → %s → decimal: %d", key, binary, chunks, resultBits, result),
	}, nil
}
