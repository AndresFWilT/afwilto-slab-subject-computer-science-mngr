package domain

import "errors"

var (
	ErrEmptyGraph       = errors.New("graph must have at least one vertex")
	ErrInvalidMatrix    = errors.New("adjacency matrix must be square with values 0 or 1 and zero diagonal")
	ErrAsymmetricMatrix = errors.New("adjacency matrix must be symmetric (undirected graph)")
	ErrVertexOutOfRange = errors.New("start vertex index is out of range")
)
