package domain

// TokenType discriminates propositional logic tokens.
type TokenType int

const (
	VARIABLE      TokenType = iota // any lowercase letter except 'v'
	AND                            // ^
	OR                             // v
	NOT                            // - (unary prefix)
	IMPLIES                        // =>
	BICONDITIONAL                  // <=>
	LPAREN                         // (
	RPAREN                         // )
)

// Token is a typed lexical unit from a propositional formula.
type Token struct {
	Type  TokenType
	Value string
}

// IsOperand reports whether the token is a variable (operand).
func (t Token) IsOperand() bool { return t.Type == VARIABLE }

// IsOperator reports whether the token is any logical connective.
func (t Token) IsOperator() bool {
	return t.Type == AND || t.Type == OR || t.Type == NOT ||
		t.Type == IMPLIES || t.Type == BICONDITIONAL
}

// IsUnary reports whether the token is the unary NOT connective.
func (t Token) IsUnary() bool { return t.Type == NOT }

// precedence returns operator binding strength. Higher = tighter.
// NOT > AND > OR > IMPLIES > BICONDITIONAL
func precedence(t Token) int {
	switch t.Type {
	case NOT:           return 5
	case AND:           return 4
	case OR:            return 3
	case IMPLIES:       return 2
	case BICONDITIONAL: return 1
	}
	return 0
}

// isRightAssociative returns true for operators that associate right-to-left.
// IMPLIES and BICONDITIONAL are right-associative; NOT is also (unary prefix).
func isRightAssociative(t Token) bool {
	return t.Type == NOT || t.Type == IMPLIES || t.Type == BICONDITIONAL
}
