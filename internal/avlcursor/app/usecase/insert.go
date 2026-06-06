package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/avlcursor/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/avlcursor/domain"
)

type insertIntoCursorService struct{}

func NewInsertIntoCursorService() in.InsertIntoCursorUseCase { return insertIntoCursorService{} }

func (s insertIntoCursorService) Execute(tree domain.AVLCursorTree, key string) (domain.AVLCursorTree, domain.InsertResult, error) {
	return tree.Insert(key)
}
