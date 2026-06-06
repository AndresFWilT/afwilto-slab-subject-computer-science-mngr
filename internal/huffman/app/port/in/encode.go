package in

import "github.com/afwilto/computer-science-mngr/internal/huffman/domain"

// EncodeTextUseCase encodes text using Huffman coding and returns the full result.
type EncodeTextUseCase interface {
	Execute(text string) (domain.EncodingResult, error)
}
