package http

type computeRequest struct {
	Method    string `json:"method"`
	Key       int    `json:"key"`
	Prime     int    `json:"prime"`
	BitWidth  int    `json:"bitWidth"`
	Base      int    `json:"base"`
	ArraySize int    `json:"arraySize"`
}

type computeData struct {
	Method    string         `json:"method"`
	HashIndex int            `json:"hashIndex"`
	Steps     map[string]any `json:"steps"`
}

type computeResponse struct {
	Data computeData `json:"data"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}
