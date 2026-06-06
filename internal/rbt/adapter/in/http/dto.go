package http

// ── Requests ──────────────────────────────────────────────────────────────────

type insertRequest struct {
	Key int `json:"key"`
}

// ── Responses ─────────────────────────────────────────────────────────────────

type response struct {
	Data any    `json:"data,omitempty"`
	Err  string `json:"error,omitempty"`
}

type searchResponse struct {
	Key   int  `json:"key"`
	Found bool `json:"found"`
}

type traversalResponse struct {
	Order string `json:"order"`
	Keys  []int  `json:"keys"`
}

type extremesResponse struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

type snapshotResponse struct {
	Root any `json:"root"` // *domain.NodeSnapshot or nil
	Size int `json:"size"`
}
