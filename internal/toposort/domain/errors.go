package domain

import "errors"

var (
	ErrEmptyGraph       = errors.New("graph has no vertices")
	ErrCyclicGraph      = errors.New("graph contains a cycle — topological sort requires a DAG")
	ErrInvalidAdjacency = errors.New("adjacency list references a vertex out of range or contains a self-loop")
)
