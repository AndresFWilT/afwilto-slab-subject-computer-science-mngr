package memory

import (
	"context"
	"sync"

	"github.com/afwilto/computer-science-mngr/internal/rbt/domain"
)

// TreeRepository is the in-memory adapter implementing out.TreeRepository.
// It holds the canonical Tree and serialises concurrent access with a RWMutex.
//
// Apply holds an exclusive lock for the duration of fn — safe for mutations.
// View holds a shared lock — safe for concurrent reads.
type TreeRepository struct {
	mu   sync.RWMutex
	tree *domain.Tree
}

func NewTreeRepository() *TreeRepository {
	return &TreeRepository{tree: domain.New()}
}

func (r *TreeRepository) Apply(_ context.Context, fn func(*domain.Tree) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return fn(r.tree)
}

func (r *TreeRepository) View(_ context.Context, fn func(*domain.Tree) error) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return fn(r.tree)
}
