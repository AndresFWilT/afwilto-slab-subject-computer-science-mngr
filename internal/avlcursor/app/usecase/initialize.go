package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/avlcursor/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/avlcursor/domain"
)

type initializeCursorService struct{}

func NewInitializeCursorService() in.InitializeCursorUseCase { return initializeCursorService{} }

func (s initializeCursorService) Execute(name string, capacity int) (domain.AVLCursorTree, error) {
	table, err := domain.NewCursorTable(name, capacity)
	if err != nil {
		return domain.AVLCursorTree{}, err
	}
	return domain.AVLCursorTree{Table: table}, nil
}
