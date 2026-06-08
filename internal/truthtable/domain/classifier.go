package domain

// Classify inspects the result column and returns:
//   - "tautology"    — all rows are true
//   - "contradiction" — all rows are false
//   - "contingency"  — mixed truth values
func Classify(rows []TruthTableRow) string {
	allTrue  := true
	allFalse := true
	for _, r := range rows {
		if !r.Result { allTrue  = false }
		if  r.Result { allFalse = false }
	}
	switch {
	case allTrue:  return "tautology"
	case allFalse: return "contradiction"
	default:       return "contingency"
	}
}
