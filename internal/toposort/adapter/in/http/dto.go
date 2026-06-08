package http

type sortRequest struct {
	VertexCount   int              `json:"vertexCount"`
	AdjacencyList map[string][]int `json:"adjacencyList"`
}

type inDegreeDTO struct {
	Vertex          int `json:"vertex"`
	InitialInDegree int `json:"initialInDegree"`
}

type sortData struct {
	TopologicalOrder []int         `json:"topologicalOrder"`
	InDegrees        []inDegreeDTO `json:"inDegrees"`
	HasCycle         bool          `json:"hasCycle"`
}

type sortResponse struct {
	Data sortData `json:"data"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}
