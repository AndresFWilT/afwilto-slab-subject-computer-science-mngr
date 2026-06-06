package in

import (
	"context"

	"github.com/afwilto/computer-science-mngr/internal/rbt/domain"
)

// TraversalOrder enumerates the supported tree traversal strategies.
type TraversalOrder string

const (
	InOrder   TraversalOrder = "inorder"
	PreOrder  TraversalOrder = "preorder"
	PostOrder TraversalOrder = "postorder"
)

// RBTUseCase is the inbound port exposing all Red-Black Tree operations to
// driving adapters (HTTP, CLI, etc.). Named after the business operation, not
// the technology — per the hexagonal contract.
type RBTUseCase interface {
	Insert(ctx context.Context, key int) error
	Delete(ctx context.Context, key int) error
	Search(ctx context.Context, key int) (bool, error)
	Traversal(ctx context.Context, order TraversalOrder) ([]int, error)
	Snapshot(ctx context.Context) (*domain.NodeSnapshot, int, error)
	Extremes(ctx context.Context) (min, max int, err error)
}
