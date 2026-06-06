package domain

import "errors"

var (
	ErrEmptyInput       = errors.New("input text cannot be empty")
	ErrSingleCharacter  = errors.New("huffman coding requires at least two distinct symbols")
)
