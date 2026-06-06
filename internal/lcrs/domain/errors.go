package domain

import "errors"

var (
	ErrEmptyTree             = errors.New("tree cannot be empty")
	ErrDuplicateLabel        = errors.New("duplicate node label")
	ErrOrphanNode            = errors.New("node is not reachable from root")
	ErrInvalidWeight         = errors.New("edge weight cannot be negative")
	ErrInvalidTreeStructure  = errors.New("invalid tree structure")
)
