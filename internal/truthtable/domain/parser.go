package domain

// ToPostfix converts infix tokens to postfix (Reverse Polish Notation)
// using the shunting-yard algorithm with proper operator precedence:
//
//	NOT (5) > AND (4) > OR (3) > IMPLIES (2) > BICONDITIONAL (1)
//
// IMPLIES and BICONDITIONAL are right-associative.
// NOT is a right-associative unary prefix operator.
func ToPostfix(tokens []Token) ([]Token, error) {
	output := make([]Token, 0, len(tokens))
	stack  := make([]Token, 0, len(tokens))

	push := func(t Token) { stack = append(stack, t) }
	pop  := func() Token  { t := stack[len(stack)-1]; stack = stack[:len(stack)-1]; return t }
	peek := func() Token  { return stack[len(stack)-1] }

	for _, tok := range tokens {
		switch tok.Type {

		case VARIABLE:
			output = append(output, tok)

		case NOT:
			// Unary prefix; right-associative; highest precedence.
			// Push directly — nothing on the stack ever outranks it.
			push(tok)

		case AND, OR, IMPLIES, BICONDITIONAL:
			for len(stack) > 0 && peek().Type != LPAREN && peek().IsOperator() {
				top := peek()
				// Pop if: same precedence AND left-associative OR strictly higher precedence.
				if (!isRightAssociative(tok) && precedence(top) >= precedence(tok)) ||
					(isRightAssociative(tok) && precedence(top) > precedence(tok)) {
					output = append(output, pop())
				} else {
					break
				}
			}
			push(tok)

		case LPAREN:
			push(tok)

		case RPAREN:
			for len(stack) > 0 && peek().Type != LPAREN {
				output = append(output, pop())
			}
			if len(stack) == 0 {
				return nil, ErrUnmatchedParenthesis
			}
			pop() // discard LPAREN
		}
	}

	// Drain remaining operators.
	for len(stack) > 0 {
		top := pop()
		if top.Type == LPAREN {
			return nil, ErrUnmatchedParenthesis
		}
		output = append(output, top)
	}

	if len(output) == 0 {
		return nil, ErrInvalidExpression
	}

	return output, nil
}
