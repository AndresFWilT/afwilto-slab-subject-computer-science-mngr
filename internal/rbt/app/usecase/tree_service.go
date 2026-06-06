package usecase

import (
	"context"
	"fmt"

	"github.com/afwilto/computer-science-mngr/internal/rbt/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/rbt/app/port/out"
	"github.com/afwilto/computer-science-mngr/internal/rbt/domain"
)

// TreeService implements in.RBTUseCase. It orchestrates domain operations
// through the outbound repository port, keeping domain logic inside domain.Tree.
type TreeService struct {
	repo out.TreeRepository
}

// NewTreeService constructs a TreeService and returns it as the in.RBTUseCase
// port. The composition root is the only caller that knows the concrete type.
func NewTreeService(repo out.TreeRepository) in.RBTUseCase {
	return &TreeService{repo: repo}
}

func (s *TreeService) Insert(ctx context.Context, key int) error {
	return s.repo.Apply(ctx, func(t *domain.Tree) error {
		return t.Insert(key)
	})
}

func (s *TreeService) Delete(ctx context.Context, key int) error {
	return s.repo.Apply(ctx, func(t *domain.Tree) error {
		return t.Delete(key)
	})
}

func (s *TreeService) Search(ctx context.Context, key int) (bool, error) {
	var found bool
	err := s.repo.View(ctx, func(t *domain.Tree) error {
		found = t.Search(key)
		return nil
	})
	return found, err
}

func (s *TreeService) Traversal(ctx context.Context, order in.TraversalOrder) ([]int, error) {
	var keys []int
	err := s.repo.View(ctx, func(t *domain.Tree) error {
		switch order {
		case in.InOrder:
			keys = t.InOrder()
		case in.PreOrder:
			keys = t.PreOrder()
		case in.PostOrder:
			keys = t.PostOrder()
		default:
			return fmt.Errorf("unknown traversal order: %q", order)
		}
		return nil
	})
	return keys, err
}

func (s *TreeService) Snapshot(ctx context.Context) (*domain.NodeSnapshot, int, error) {
	var snap *domain.NodeSnapshot
	var size int
	err := s.repo.View(ctx, func(t *domain.Tree) error {
		snap = t.Snapshot()
		size = t.Size()
		return nil
	})
	return snap, size, err
}

func (s *TreeService) Extremes(ctx context.Context) (int, int, error) {
	var min, max int
	err := s.repo.View(ctx, func(t *domain.Tree) error {
		var err error
		min, err = t.Minimum()
		if err != nil {
			return err
		}
		max, err = t.Maximum()
		return err
	})
	return min, max, err
}
