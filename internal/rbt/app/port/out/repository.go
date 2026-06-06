package out

import (
	"context"

	"github.com/afwilto/computer-science-mngr/internal/rbt/domain"
)

// TreeRepository is the outbound port for accessing the Red-Black Tree state.
//
// Apply acquires an exclusive lock, calls fn with the tree, and releases.
// View acquires a shared (read) lock for fn. Both guarantee the tree passed
// to fn is the canonical, up-to-date instance.
type TreeRepository interface {
	Apply(ctx context.Context, fn func(*domain.Tree) error) error
	View(ctx context.Context, fn func(*domain.Tree) error) error
}
