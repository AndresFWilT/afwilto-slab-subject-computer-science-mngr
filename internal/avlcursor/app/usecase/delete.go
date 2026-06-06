package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/avlcursor/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/avlcursor/domain"
)

type deleteFromCursorService struct{}

func NewDeleteFromCursorService() in.DeleteFromCursorUseCase { return deleteFromCursorService{} }

func (s deleteFromCursorService) Execute(tree domain.AVLCursorTree, key string) (domain.AVLCursorTree, domain.DeleteResult, error) {
	return tree.Delete(key)
}
