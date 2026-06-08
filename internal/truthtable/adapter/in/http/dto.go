package http

import "github.com/afwilto/computer-science-mngr/internal/truthtable/domain"

// ── Request ────────────────────────────────────────────────────────────────────

type generateRequest struct {
	Formula string `json:"formula"`
}

// ── Response data ──────────────────────────────────────────────────────────────

type truthTableRowDTO struct {
	Assignments map[string]bool `json:"assignments"`
	Result      bool            `json:"result"`
}

type generateResponseData struct {
	Formula        string             `json:"formula"`
	Variables      []string           `json:"variables"`
	Rows           []truthTableRowDTO `json:"rows"`
	Classification string             `json:"classification"`
}

// ── Envelopes ──────────────────────────────────────────────────────────────────

type responseEnvelope struct {
	Data any `json:"data"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ── Mapping ────────────────────────────────────────────────────────────────────

func toResponseData(tbl domain.TruthTable) generateResponseData {
	rows := make([]truthTableRowDTO, len(tbl.Rows))
	for i, r := range tbl.Rows {
		rows[i] = truthTableRowDTO{Assignments: r.Assignments, Result: r.Result}
	}
	vars := tbl.Variables
	if vars == nil {
		vars = []string{}
	}
	return generateResponseData{
		Formula:        tbl.Formula,
		Variables:      vars,
		Rows:           rows,
		Classification: tbl.Classification,
	}
}
