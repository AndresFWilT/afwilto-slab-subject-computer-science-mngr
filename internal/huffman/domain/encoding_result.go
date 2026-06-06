package domain

import (
	"math"
	"strings"
)

// EncodingStats holds the compression metrics.
type EncodingStats struct {
	EncodedBitString   string
	OriginalBitCount   int
	CompressedBitCount int
	CompressionRatio   float64
	SavingsPercent     float64
}

// EncodingResult is the full output of the Huffman encoding operation.
type EncodingResult struct {
	FrequencyTable []FrequencyEntry
	Root           *HuffmanNode
	CodeTable      []HuffmanCodeEntry
	Stats          EncodingStats
}

// Encode runs the complete Huffman pipeline on text and returns the result.
func Encode(text string) (EncodingResult, error) {
	ft, err := BuildFrequencyTable(text)
	if err != nil {
		return EncodingResult{}, err
	}

	root := Build(ft)
	codes := AssignCodes(root)

	var sb strings.Builder
	for _, r := range text {
		sb.WriteString(codes[r])
	}
	encoded := sb.String()

	originalBits := len([]rune(text)) * 8
	compressedBits := 0
	for sym, count := range ft.Counts() {
		compressedBits += count * len(codes[sym])
	}

	ratio := 0.0
	if originalBits > 0 {
		ratio = math.Round((1.0-float64(compressedBits)/float64(originalBits))*10000) / 100
	}

	return EncodingResult{
		FrequencyTable: ft.Entries(),
		Root:           root,
		CodeTable:      codes.ToEntries(ft),
		Stats: EncodingStats{
			EncodedBitString:   encoded,
			OriginalBitCount:   originalBits,
			CompressedBitCount: compressedBits,
			CompressionRatio:   ratio,
			SavingsPercent:     ratio,
		},
	}, nil
}
