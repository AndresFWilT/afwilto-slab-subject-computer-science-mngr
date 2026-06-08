package domain

import "fmt"

// Tokenize scans a propositional formula string and returns a slice of Tokens.
// Operator symbols: ^ (AND), v (OR), - (NOT), => (IMPLIES), <=> (BICONDITIONAL).
// Variables: any lowercase letter except 'v' (which is reserved for OR).
func Tokenize(formula string) ([]Token, error) {
	if len(formula) == 0 {
		return nil, ErrEmptyFormula
	}

	runes := []rune(formula)
	tokens := make([]Token, 0, len(runes))

	for i := 0; i < len(runes); {
		ch := runes[i]

		switch {
		case ch == ' ' || ch == '\t':
			i++

		case ch == '(':
			tokens = append(tokens, Token{LPAREN, "("})
			i++

		case ch == ')':
			tokens = append(tokens, Token{RPAREN, ")"})
			i++

		case ch == '^':
			tokens = append(tokens, Token{AND, "^"})
			i++

		case ch == 'v':
			tokens = append(tokens, Token{OR, "v"})
			i++

		case ch == '-':
			tokens = append(tokens, Token{NOT, "-"})
			i++

		case ch == '<':
			// Must be <=>
			if i+2 < len(runes) && runes[i+1] == '=' && runes[i+2] == '>' {
				tokens = append(tokens, Token{BICONDITIONAL, "<=>"})
				i += 3
			} else {
				return nil, fmt.Errorf("%w: '<' must be part of '<=>'", ErrInvalidToken)
			}

		case ch == '=':
			// Must be =>
			if i+1 < len(runes) && runes[i+1] == '>' {
				tokens = append(tokens, Token{IMPLIES, "=>"})
				i += 2
			} else {
				return nil, fmt.Errorf("%w: '=' must be part of '=>'", ErrInvalidToken)
			}

		case ch >= 'a' && ch <= 'z':
			// Any lowercase letter (except 'v' which is handled above)
			tokens = append(tokens, Token{VARIABLE, string(ch)})
			i++

		default:
			return nil, fmt.Errorf("%w: unexpected character '%c'", ErrInvalidToken, ch)
		}
	}

	return tokens, nil
}

// ExtractVariables returns the sorted, unique variable names from a token slice.
func ExtractVariables(tokens []Token) []string {
	seen := make(map[string]bool)
	vars := []string{}
	for _, t := range tokens {
		if t.Type == VARIABLE && !seen[t.Value] {
			seen[t.Value] = true
			vars = append(vars, t.Value)
		}
	}
	// sort alphabetically
	for i := 0; i < len(vars); i++ {
		for j := i + 1; j < len(vars); j++ {
			if vars[j] < vars[i] {
				vars[i], vars[j] = vars[j], vars[i]
			}
		}
	}
	return vars
}
