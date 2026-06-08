package domain

import "testing"

// ── Lexer tests ──────────────────────────────────────────────────────────────

func TestLexer_BasicFormula(t *testing.T) {
	tokens, err := Tokenize("(p^q)=>r")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []TokenType{LPAREN, VARIABLE, AND, VARIABLE, RPAREN, IMPLIES, VARIABLE}
	if len(tokens) != len(want) {
		t.Fatalf("token count %d, want %d", len(tokens), len(want))
	}
	for i, w := range want {
		if tokens[i].Type != w {
			t.Errorf("token[%d].Type = %v, want %v", i, tokens[i].Type, w)
		}
	}
}

func TestLexer_Biconditional(t *testing.T) {
	tokens, err := Tokenize("p<=>q")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tokens) != 3 || tokens[1].Type != BICONDITIONAL {
		t.Errorf("expected BICONDITIONAL, got %v", tokens)
	}
}

func TestLexer_Negation(t *testing.T) {
	tokens, err := Tokenize("-p")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tokens) != 2 || tokens[0].Type != NOT {
		t.Errorf("expected [NOT, VAR], got %v", tokens)
	}
}

func TestLexer_InvalidCharacter(t *testing.T) {
	_, err := Tokenize("p&q")
	if err == nil {
		t.Error("expected error for invalid character '&'")
	}
}

func TestLexer_EmptyFormula(t *testing.T) {
	_, err := Tokenize("")
	if err != ErrEmptyFormula {
		t.Errorf("expected ErrEmptyFormula, got %v", err)
	}
}

// ── Parser tests ─────────────────────────────────────────────────────────────

func TestParser_PrecedenceANDoverOR(t *testing.T) {
	// p^qvr with proper precedence → (p^q)vr → postfix: p q ^ r v
	tokens, _ := Tokenize("p^qvr")
	postfix, err := ToPostfix(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Expected: p q AND r OR
	want := []TokenType{VARIABLE, VARIABLE, AND, VARIABLE, OR}
	if len(postfix) != len(want) {
		t.Fatalf("postfix len %d, want %d: %v", len(postfix), len(want), postfix)
	}
	for i, w := range want {
		if postfix[i].Type != w {
			t.Errorf("postfix[%d] = %v, want %v", i, postfix[i].Type, w)
		}
	}
}

func TestParser_ParenthesesOverridePrecedence(t *testing.T) {
	// pv(q^r) → different from p^qvr
	tokens, _ := Tokenize("pv(q^r)")
	postfix, err := ToPostfix(tokens)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Expected: p q r AND OR
	want := []TokenType{VARIABLE, VARIABLE, VARIABLE, AND, OR}
	for i, w := range want {
		if postfix[i].Type != w {
			t.Errorf("postfix[%d] = %v, want %v", i, postfix[i].Type, w)
		}
	}
}

func TestParser_UnmatchedParen(t *testing.T) {
	tokens, _ := Tokenize("(p^q")
	_, err := ToPostfix(tokens)
	if err != ErrUnmatchedParenthesis {
		t.Errorf("expected ErrUnmatchedParenthesis, got %v", err)
	}
}

// ── Evaluator tests ──────────────────────────────────────────────────────────

func TestEvaluator_ANDOperations(t *testing.T) {
	cases := []struct{ p, q, want bool }{
		{true, true, true}, {true, false, false},
		{false, true, false}, {false, false, false},
	}
	tokens, _ := Tokenize("p^q")
	postfix, _ := ToPostfix(tokens)
	for _, c := range cases {
		result, err := Evaluate(postfix, map[string]bool{"p": c.p, "q": c.q})
		if err != nil || result != c.want {
			t.Errorf("p=%v q=%v: got %v err %v, want %v", c.p, c.q, result, err, c.want)
		}
	}
}

func TestEvaluator_Implication(t *testing.T) {
	// p=>q is false only when p=T, q=F
	tokens, _ := Tokenize("p=>q")
	postfix, _ := ToPostfix(tokens)
	result, _ := Evaluate(postfix, map[string]bool{"p": true, "q": false})
	if result {
		t.Error("T=>F should be false")
	}
	result, _ = Evaluate(postfix, map[string]bool{"p": false, "q": false})
	if !result {
		t.Error("F=>F should be true")
	}
}

// ── Full table golden tests ───────────────────────────────────────────────────

func TestTable_Conjunction_4Rows_Contingency(t *testing.T) {
	tbl, err := Generate("p^q")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tbl.Rows) != 4 {
		t.Errorf("rows = %d, want 4", len(tbl.Rows))
	}
	if tbl.Classification != "contingency" {
		t.Errorf("classification = %q, want contingency", tbl.Classification)
	}
}

func TestTable_ExcludedMiddle_Tautology(t *testing.T) {
	// p v -p is always true (law of excluded middle)
	tbl, err := Generate("pv-p")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tbl.Rows) != 2 {
		t.Errorf("rows = %d, want 2", len(tbl.Rows))
	}
	if tbl.Classification != "tautology" {
		t.Errorf("classification = %q, want tautology", tbl.Classification)
	}
}

func TestTable_Contradiction(t *testing.T) {
	// p ^ -p is always false (contradiction)
	tbl, err := Generate("p^-p")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tbl.Classification != "contradiction" {
		t.Errorf("classification = %q, want contradiction", tbl.Classification)
	}
}

func TestTable_HypotheticalSyllogism_Tautology(t *testing.T) {
	// (p=>q)^(q=>r)=>(p=>r) — 8 rows, tautology
	tbl, err := Generate("(p=>q)^(q=>r)=>(p=>r)")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tbl.Rows) != 8 {
		t.Errorf("rows = %d, want 8", len(tbl.Rows))
	}
	if tbl.Classification != "tautology" {
		t.Errorf("classification = %q, want tautology", tbl.Classification)
	}
}

func TestTable_SingleVariable(t *testing.T) {
	tbl, err := Generate("p")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tbl.Variables) != 1 || len(tbl.Rows) != 2 {
		t.Errorf("single variable: vars=%v rows=%d", tbl.Variables, len(tbl.Rows))
	}
	if tbl.Classification != "contingency" {
		t.Errorf("single variable is contingency, got %q", tbl.Classification)
	}
}

func TestTable_VariablesAutoDetected(t *testing.T) {
	// Legacy hardcoded p,q,r — new implementation auto-detects any letters
	tbl, err := Generate("a^b")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tbl.Variables) != 2 || tbl.Variables[0] != "a" || tbl.Variables[1] != "b" {
		t.Errorf("unexpected variables: %v", tbl.Variables)
	}
}

func TestTable_EmptyFormula(t *testing.T) {
	_, err := Generate("")
	if err != ErrEmptyFormula {
		t.Errorf("expected ErrEmptyFormula, got %v", err)
	}
}

func TestTable_TooManyVariables(t *testing.T) {
	// 9 variables → error
	_, err := Generate("a^b^c^d^e^f^g^h^i")
	if err != ErrTooManyVariables {
		t.Errorf("expected ErrTooManyVariables, got %v", err)
	}
}
