package http

type estimateRequest struct {
	AdjacencyMatrix [][]int `json:"adjacencyMatrix"`
	StartVertex     int     `json:"startVertex"`
	Symmetrize      bool    `json:"symmetrize"`
}

type vertexColorDTO struct {
	VertexID   int `json:"vertexId"`
	ColorIndex int `json:"colorIndex"`
}

type estimateData struct {
	ColorsUsed     int              `json:"colorsUsed"`
	VertexColors   []vertexColorDTO `json:"vertexColors"`
	TraversalOrder []int            `json:"traversalOrder"`
}

type successResponse struct {
	Data estimateData `json:"data"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}
