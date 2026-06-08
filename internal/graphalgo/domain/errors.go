package domain

import "errors"

var (
	ErrEmptyGraph        = errors.New("graph has no vertices")
	ErrInvalidWeight     = errors.New("edge weight must be greater than zero")
	ErrSourceOutOfRange  = errors.New("source vertex is out of range")
	ErrDisconnectedGraph = errors.New("graph is disconnected — MST requires a connected graph")
	ErrVertexOutOfRange  = errors.New("edge references a vertex out of range")
)
