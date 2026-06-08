package domain

import "errors"

var (
	ErrNotPrime    = errors.New("modulus must be a prime number")
	ErrDuplicateKey = errors.New("duplicate key in entries")
	ErrKeyNotFound = errors.New("key not found in table")
	ErrTableFull   = errors.New("hash table is full")
)
