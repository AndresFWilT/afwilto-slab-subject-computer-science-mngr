package http

type edgeDTO struct {
	From   int `json:"from"`
	To     int `json:"to"`
	Weight int `json:"weight"`
}

type shortestPathRequest struct {
	VertexCount int       `json:"vertexCount"`
	Edges       []edgeDTO `json:"edges"`
	Source      int       `json:"source"`
}

type mstRequest struct {
	VertexCount int       `json:"vertexCount"`
	Edges       []edgeDTO `json:"edges"`
}

type shortestPathData struct {
	Source           int            `json:"source"`
	Distances        map[string]int `json:"distances"`
	Parents          map[string]int `json:"parents"`
	ShortestPathTree []edgeDTO      `json:"shortestPathTree"`
}

type shortestPathResponse struct {
	Data shortestPathData `json:"data"`
}

type mstData struct {
	Edges       []edgeDTO `json:"edges"`
	TotalWeight int       `json:"totalWeight"`
}

type mstResponse struct {
	Data mstData `json:"data"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}
