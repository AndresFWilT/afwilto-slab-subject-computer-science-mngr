package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/lcrs/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/lcrs/domain"
)

type transformService struct{}

func NewTransformService() in.TransformUseCase { return transformService{} }

func (s transformService) Execute(nary domain.NaryTree) (domain.BinaryTree, error) {
	if err := nary.Validate(); err != nil {
		return domain.BinaryTree{}, err
	}
	return domain.NaryToBinary(nary), nil
}
