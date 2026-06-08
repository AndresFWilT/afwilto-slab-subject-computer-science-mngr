package domain

import "errors"

var (
	ErrEmptyProject       = errors.New("project must have at least one activity")
	ErrInvalidDuration    = errors.New("activity duration must be greater than zero")
	ErrMissingPredecessor = errors.New("activity references a predecessor that does not exist")
	ErrCyclicDependency   = errors.New("cyclic dependency detected in activity graph")
)
