package domain

import "fmt"

// TruthTableRow holds one row: variable assignments and the evaluated result.
type TruthTableRow struct {
	Assignments map[string]bool
	Result      bool
}

// TruthTable is the aggregate returned by the truth table generator.
type TruthTable struct {
	Formula        string
	Variables      []string
	Rows           []TruthTableRow
	Classification string // "tautology", "contradiction", or "contingency"
}

// Generate is the domain entry point: lex → parse → generate all 2ⁿ rows → classify.
func Generate(formula string) (TruthTable, error) {
	tokens, err := Tokenize(formula)
	if err != nil {
		return TruthTable{}, err
	}

	vars := ExtractVariables(tokens)
	if len(vars) == 0 {
		return TruthTable{}, fmt.Errorf("%w: formula contains no variables", ErrInvalidExpression)
	}
	if len(vars) > 8 {
		return TruthTable{}, ErrTooManyVariables
	}

	postfix, err := ToPostfix(tokens)
	if err != nil {
		return TruthTable{}, err
	}

	n := len(vars)
	total := 1 << n
	rows := make([]TruthTableRow, 0, total)

	for i := 0; i < total; i++ {
		assignments := make(map[string]bool, n)
		for j, v := range vars {
			// Bit at position (n-1-j) of i: 0 → true, 1 → false.
			// This produces: first variable cycles slowest (TTT...FFF pattern).
			bit := (i >> (n - 1 - j)) & 1
			assignments[v] = bit == 0
		}

		result, err := Evaluate(postfix, assignments)
		if err != nil {
			return TruthTable{}, err
		}

		rows = append(rows, TruthTableRow{Assignments: assignments, Result: result})
	}

	return TruthTable{
		Formula:        formula,
		Variables:      vars,
		Rows:           rows,
		Classification: Classify(rows),
	}, nil
}
