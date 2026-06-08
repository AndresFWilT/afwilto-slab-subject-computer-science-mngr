package domain

import "errors"

var (
	ErrEmptyGraph       = errors.New("graph has no vertices")
	ErrSourceOutOfRange = errors.New("source vertex is out of range")
	ErrInvalidAdjacency = errors.New("adjacency list references a vertex out of range")
)
