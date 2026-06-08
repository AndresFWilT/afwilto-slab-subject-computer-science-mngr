package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/graphtraversal/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/graphtraversal/domain"
)

type bfsService struct{}
type dfsService struct{}

func NewBFSService() in.BFSUseCase { return bfsService{} }
func NewDFSService() in.DFSUseCase { return dfsService{} }

func (s bfsService) Execute(graph domain.DirectedGraph, source int) (domain.TraversalResult, error) {
	return domain.BFS(graph, source)
}

func (s dfsService) Execute(graph domain.DirectedGraph, source int) (domain.TraversalResult, error) {
	return domain.DFS(graph, source)
}
