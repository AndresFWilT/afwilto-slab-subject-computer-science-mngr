package domain

import "errors"

var (
	ErrEmptyKey      = errors.New("key cannot be empty")
	ErrKeyExists     = errors.New("key already exists in the cursor")
	ErrKeyNotFound   = errors.New("key not found in the cursor")
	ErrTableFull     = errors.New("cursor table is full")
	ErrInvalidCursor = errors.New("invalid cursor structure")
)
