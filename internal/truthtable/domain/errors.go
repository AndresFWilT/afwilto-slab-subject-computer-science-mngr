package domain

import "errors"

var (
	ErrEmptyFormula          = errors.New("formula cannot be empty")
	ErrUnmatchedParenthesis  = errors.New("unmatched parenthesis in formula")
	ErrInvalidToken          = errors.New("invalid character in formula")
	ErrTooManyVariables      = errors.New("formula has more than 8 distinct variables")
	ErrInvalidExpression     = errors.New("invalid expression structure")
)
