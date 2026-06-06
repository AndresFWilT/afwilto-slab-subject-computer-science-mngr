package http

// ── Request shapes ─────────────────────────────────────────────────────────────

type entryDTO struct {
	Key   int    `json:"key"`
	Label string `json:"label"`
}

type bucketDTO struct {
	BucketIndex int        `json:"bucketIndex"`
	Chain       []entryDTO `json:"chain"`
}

type tableDTO struct {
	Modulus int         `json:"modulus"`
	Buckets []bucketDTO `json:"buckets"`
}

type insertRequest struct {
	Table tableDTO `json:"table"`
	Entry entryDTO `json:"entry"`
}

type deleteRequest struct {
	Table tableDTO `json:"table"`
	Key   int      `json:"key"`
}

type findRequest struct {
	Table tableDTO `json:"table"`
	Key   int      `json:"key"`
}

// ── Response shapes ────────────────────────────────────────────────────────────

type locationDTO struct {
	BucketIndex int `json:"bucketIndex"`
	ChainIndex  int `json:"chainIndex"`
}

type operationDTO struct {
	Type     string      `json:"type"`
	Key      int         `json:"key"`
	Location locationDTO `json:"location"`
}

type responseData struct {
	Table     tableDTO     `json:"table"`
	Operation operationDTO `json:"operation"`
}

type successResponse struct {
	Data responseData `json:"data"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}
