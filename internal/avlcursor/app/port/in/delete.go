package in

import "github.com/afwilto/computer-science-mngr/internal/avlcursor/domain"

// DeleteFromCursorUseCase deletes a key from the cursor.
type DeleteFromCursorUseCase interface {
	Execute(tree domain.AVLCursorTree, key string) (domain.AVLCursorTree, domain.DeleteResult, error)
}
