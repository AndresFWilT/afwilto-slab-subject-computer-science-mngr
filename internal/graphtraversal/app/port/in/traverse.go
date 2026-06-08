package in

import "github.com/afwilto/computer-science-mngr/internal/graphtraversal/domain"

// BFSUseCase is the inbound port for breadth-first search.
type BFSUseCase interface {
	Execute(graph domain.DirectedGraph, source int) (domain.TraversalResult, error)
}

// DFSUseCase is the inbound port for depth-first search.
type DFSUseCase interface {
	Execute(graph domain.DirectedGraph, source int) (domain.TraversalResult, error)
}
