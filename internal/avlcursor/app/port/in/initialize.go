package in

import "github.com/afwilto/computer-science-mngr/internal/avlcursor/domain"

// InitializeCursorUseCase creates a new empty cursor table.
type InitializeCursorUseCase interface {
	Execute(name string, capacity int) (domain.AVLCursorTree, error)
}
