package in

import "github.com/afwilto/computer-science-mngr/internal/toposort/domain"

// TopologicalSortUseCase is the inbound port for Kahn's topological sort.
type TopologicalSortUseCase interface {
	Execute(dag domain.DAG) (domain.TopologicalResult, error)
}
