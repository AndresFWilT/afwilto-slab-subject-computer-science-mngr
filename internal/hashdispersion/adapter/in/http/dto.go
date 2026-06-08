package http

type entryDTO struct {
	Key   int    `json:"key"`
	Value string `json:"value"`
}

type slotDTO struct {
	Position   int    `json:"position"`
	Key        int    `json:"key"`
	Value      string `json:"value"`
	NextCursor int    `json:"nextCursor"`
}

type bucketHeadDTO struct {
	Module       int   `json:"module"`
	HeadPosition int   `json:"headPosition"`
	Chain        []int `json:"chain"`
}

type dispersionTableDTO struct {
	Modulus       int             `json:"modulus"`
	BucketHeads   []bucketHeadDTO `json:"bucketHeads"`
	DataArray     []slotDTO       `json:"dataArray"`
	NextAvailable int             `json:"nextAvailable"`
	Capacity      int             `json:"capacity"`
}

type disperseRequest struct {
	Modulus int        `json:"modulus"`
	Entries []entryDTO `json:"entries"`
}

type removeRequest struct {
	Table dispersionTableDTO `json:"table"`
	Key   int                `json:"key"`
}

type searchRequest struct {
	Table dispersionTableDTO `json:"table"`
	Key   int                `json:"key"`
}

type tableResponse struct {
	Data dispersionTableDTO `json:"data"`
}

type searchData struct {
	Found         bool  `json:"found"`
	BucketModule  int   `json:"bucketModule"`
	TraversalPath []int `json:"traversalPath"`
	SlotPosition  int   `json:"slotPosition"`
}

type searchResponse struct {
	Data searchData `json:"data"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}
