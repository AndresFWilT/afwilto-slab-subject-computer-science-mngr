package domain

import "errors"

var (
	ErrInvalidOrder = errors.New("B-Tree order must be at least 1")
	ErrEmptyKey     = errors.New("key must not be empty")
	ErrKeyExists    = errors.New("key already exists in the tree")
	ErrKeyNotFound  = errors.New("key not found in the tree")
	ErrInvalidTree  = errors.New("tree structure violates B-Tree invariants")
)
