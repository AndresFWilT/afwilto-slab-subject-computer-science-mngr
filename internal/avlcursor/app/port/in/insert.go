package in

import "github.com/afwilto/computer-science-mngr/internal/avlcursor/domain"

// InsertIntoCursorUseCase inserts a key into the cursor.
type InsertIntoCursorUseCase interface {
	Execute(tree domain.AVLCursorTree, key string) (domain.AVLCursorTree, domain.InsertResult, error)
}
