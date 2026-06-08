package domain

import "errors"

var (
	ErrNotPrime         = errors.New("modulus must be a prime number")
	ErrInvalidBitWidth  = errors.New("bitWidth must be between 1 and 32")
	ErrInvalidBase      = errors.New("base must be between 2 and 16")
	ErrInvalidArraySize = errors.New("arraySize must be greater than zero")
	ErrNegativeKey      = errors.New("key must be non-negative")
	ErrUnknownMethod    = errors.New("unknown hash method")
)
