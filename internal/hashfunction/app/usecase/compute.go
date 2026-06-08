package usecase

import (
	"github.com/afwilto/computer-science-mngr/internal/hashfunction/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/hashfunction/domain"
)

type computeService struct{}

func NewComputeService() in.ComputeHashUseCase { return computeService{} }

func (s computeService) Execute(req in.HashComputeRequest) (in.HashComputeResult, error) {
	switch req.Method {
	case "DIVISION":
		res, err := domain.Division(req.Key, req.Prime)
		if err != nil {
			return in.HashComputeResult{}, err
		}
		return in.HashComputeResult{
			Method:    "DIVISION",
			HashIndex: res.HashIndex,
			Steps: map[string]any{
				"key":         res.Key,
				"prime":       res.Prime,
				"computation": res.Computation,
			},
		}, nil

	case "MID_SQUARE":
		res, err := domain.MidSquare(req.Key, req.BitWidth)
		if err != nil {
			return in.HashComputeResult{}, err
		}
		return in.HashComputeResult{
			Method:    "MID_SQUARE",
			HashIndex: res.HashIndex,
			Steps: map[string]any{
				"key":           res.Key,
				"squared":       res.Squared,
				"binary":        res.Binary,
				"midStart":      res.MidStart,
				"midEnd":        res.MidEnd,
				"extractedBits": res.ExtractedBits,
				"computation":   res.Computation,
			},
		}, nil

	case "FOLDING":
		res, err := domain.Folding(req.Key, req.BitWidth)
		if err != nil {
			return in.HashComputeResult{}, err
		}
		return in.HashComputeResult{
			Method:    "FOLDING",
			HashIndex: res.HashIndex,
			Steps: map[string]any{
				"key":         res.Key,
				"binary":      res.Binary,
				"chunks":      res.Chunks,
				"xorSteps":    res.XORSteps,
				"resultBits":  res.ResultBits,
				"computation": res.Computation,
			},
		}, nil

	case "TRANSFORMATION":
		res, err := domain.Transformation(req.Key, req.Base, req.ArraySize)
		if err != nil {
			return in.HashComputeResult{}, err
		}
		return in.HashComputeResult{
			Method:    "TRANSFORMATION",
			HashIndex: res.HashIndex,
			Steps: map[string]any{
				"key":                res.Key,
				"base":               res.Base,
				"baseRepresentation": res.BaseRepresentation,
				"digitBinaries":      res.DigitBinaries,
				"binaryConcat":       res.BinaryConcat,
				"decimalBeforeMod":   res.DecimalBeforeMod,
				"arraySize":          res.ArraySize,
				"computation":        res.Computation,
			},
		}, nil

	default:
		return in.HashComputeResult{}, domain.ErrUnknownMethod
	}
}
