package domain

import "errors"

var (
	ErrKeyNotFound  = errors.New("key not found in tree")
	ErrDuplicateKey = errors.New("key already exists in tree")
	ErrEmptyTree    = errors.New("tree is empty")
)
