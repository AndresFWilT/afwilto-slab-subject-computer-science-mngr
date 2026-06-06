package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/huffman/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/huffman/domain"
)

type encodeTextService struct{}

func NewEncodeTextService() in.EncodeTextUseCase { return encodeTextService{} }

func (s encodeTextService) Execute(text string) (domain.EncodingResult, error) {
	return domain.Encode(text)
}
