package domain

import "fmt"

// Evaluate runs a postfix token sequence against a variable assignment map.
// Returns the boolean result of the formula for the given assignments.
func Evaluate(postfix []Token, assignments map[string]bool) (bool, error) {
	stack := make([]bool, 0, len(postfix))

	push := func(v bool)       { stack = append(stack, v) }
	pop  := func() (bool, bool) {
		if len(stack) == 0 {
			return false, false
		}
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		return v, true
	}

	for _, tok := range postfix {
		switch tok.Type {

		case VARIABLE:
			val, ok := assignments[tok.Value]
			if !ok {
				return false, fmt.Errorf("%w: variable '%s' has no assignment", ErrInvalidExpression, tok.Value)
			}
			push(val)

		case NOT:
			a, ok := pop()
			if !ok {
				return false, ErrInvalidExpression
			}
			push(!a)

		case AND:
			b, ok1 := pop()
			a, ok2 := pop()
			if !ok1 || !ok2 {
				return false, ErrInvalidExpression
			}
			push(a && b)

		case OR:
			b, ok1 := pop()
			a, ok2 := pop()
			if !ok1 || !ok2 {
				return false, ErrInvalidExpression
			}
			push(a || b)

		case IMPLIES:
			// a => b is equivalent to !a || b; false only when a=T and b=F.
			b, ok1 := pop()
			a, ok2 := pop()
			if !ok1 || !ok2 {
				return false, ErrInvalidExpression
			}
			push(!a || b)

		case BICONDITIONAL:
			b, ok1 := pop()
			a, ok2 := pop()
			if !ok1 || !ok2 {
				return false, ErrInvalidExpression
			}
			push(a == b)
		}
	}

	if len(stack) != 1 {
		return false, ErrInvalidExpression
	}
	return stack[0], nil
}
