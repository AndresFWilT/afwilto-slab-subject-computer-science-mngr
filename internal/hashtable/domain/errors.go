package domain

import "errors"

var (
	ErrNotPrime    = errors.New("modulus is not a prime number")
	ErrKeyExists   = errors.New("key already exists in the table")
	ErrKeyNotFound = errors.New("key not found in the table")
	ErrInvalidKey  = errors.New("key must be a non-negative integer")
	ErrInvalidTable = errors.New("table structure is invalid")
)
