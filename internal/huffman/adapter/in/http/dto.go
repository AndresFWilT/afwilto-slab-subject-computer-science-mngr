package http

import "github.com/afwilto/computer-science-mngr/internal/huffman/domain"

// ── Wire types ─────────────────────────────────────────────────────────────────

type frequencyEntryDTO struct {
	Symbol    string `json:"symbol"`
	Frequency int    `json:"frequency"`
}

type huffmanNodeDTO struct {
	Frequency int             `json:"frequency"`
	Symbol    *string         `json:"symbol"`
	Left      *huffmanNodeDTO `json:"left"`
	Right     *huffmanNodeDTO `json:"right"`
}

type codeEntryDTO struct {
	Symbol    string `json:"symbol"`
	Code      string `json:"code"`
	Frequency int    `json:"frequency"`
	BitLength int    `json:"bitLength"`
}

type encodingStatsDTO struct {
	EncodedBitString   string  `json:"encodedBitString"`
	OriginalBitCount   int     `json:"originalBitCount"`
	CompressedBitCount int     `json:"compressedBitCount"`
	CompressionRatio   float64 `json:"compressionRatio"`
	SavingsPercent     float64 `json:"savingsPercent"`
}

type encodeResponseData struct {
	FrequencyTable []frequencyEntryDTO `json:"frequencyTable"`
	Tree           *huffmanNodeDTO     `json:"tree"`
	CodeTable      []codeEntryDTO      `json:"codeTable"`
	Encoding       encodingStatsDTO    `json:"encoding"`
}

// ── Request ────────────────────────────────────────────────────────────────────

type encodeRequest struct {
	Text string `json:"text"`
}

// ── Envelopes ──────────────────────────────────────────────────────────────────

type responseEnvelope struct {
	Data any `json:"data"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ── Mapping: domain → wire ─────────────────────────────────────────────────────

func toResponseData(r domain.EncodingResult) encodeResponseData {
	freq := make([]frequencyEntryDTO, 0, len(r.FrequencyTable))
	for _, e := range r.FrequencyTable {
		freq = append(freq, frequencyEntryDTO{Symbol: string(e.Symbol), Frequency: e.Frequency})
	}

	codes := make([]codeEntryDTO, 0, len(r.CodeTable))
	for _, e := range r.CodeTable {
		codes = append(codes, codeEntryDTO{
			Symbol:    string(e.Symbol),
			Code:      e.Code,
			Frequency: e.Frequency,
			BitLength: e.BitLength,
		})
	}

	return encodeResponseData{
		FrequencyTable: freq,
		Tree:           toNodeDTO(r.Root),
		CodeTable:      codes,
		Encoding: encodingStatsDTO{
			EncodedBitString:   r.Stats.EncodedBitString,
			OriginalBitCount:   r.Stats.OriginalBitCount,
			CompressedBitCount: r.Stats.CompressedBitCount,
			CompressionRatio:   r.Stats.CompressionRatio,
			SavingsPercent:     r.Stats.SavingsPercent,
		},
	}
}

func toNodeDTO(node *domain.HuffmanNode) *huffmanNodeDTO {
	if node == nil {
		return nil
	}
	dto := &huffmanNodeDTO{
		Frequency: node.Frequency,
		Left:      toNodeDTO(node.Left),
		Right:     toNodeDTO(node.Right),
	}
	if node.Symbol != nil {
		s := string(*node.Symbol)
		dto.Symbol = &s
	}
	return dto
}
