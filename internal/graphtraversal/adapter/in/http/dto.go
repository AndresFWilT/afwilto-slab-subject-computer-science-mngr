package http

type traversalRequest struct {
	VertexCount   int              `json:"vertexCount"`
	AdjacencyList map[string][]int `json:"adjacencyList"`
	Source        int              `json:"source"`
}

type spanningTreeNodeDTO struct {
	Vertex   int                   `json:"vertex"`
	Children []spanningTreeNodeDTO `json:"children"`
}

type traversalEdgeDTO struct {
	From int `json:"from"`
	To   int `json:"to"`
}

type traversalData struct {
	Algorithm         string               `json:"algorithm"`
	Source            int                  `json:"source"`
	TraversalOrder    []int                `json:"traversalOrder"`
	SpanningTree      spanningTreeNodeDTO  `json:"spanningTree"`
	SpanningTreeEdges []traversalEdgeDTO   `json:"spanningTreeEdges"`
}

type traversalResponse struct {
	Data traversalData `json:"data"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}
