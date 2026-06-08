package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/afwilto/computer-science-mngr/internal/hashdispersion/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/hashdispersion/domain"
)

// Handler wires HTTP requests to the hash dispersion inbound ports.
type Handler struct {
	disperse in.DisperseUseCase
	remove   in.RemoveUseCase
	search   in.SearchUseCase
}

func NewHandler(disperse in.DisperseUseCase, remove in.RemoveUseCase, search in.SearchUseCase) *Handler {
	return &Handler{disperse: disperse, remove: remove, search: search}
}

func (h *Handler) Disperse(w http.ResponseWriter, r *http.Request) {
	var req disperseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}

	entries := make([]domain.Entry, len(req.Entries))
	for i, e := range req.Entries {
		entries[i] = domain.Entry{Key: e.Key, Value: e.Value}
	}

	result, err := h.disperse.Execute(req.Modulus, entries)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, tableResponse{Data: tableToDTO(result)})
}

func (h *Handler) Remove(w http.ResponseWriter, r *http.Request) {
	var req removeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}

	result, err := h.remove.Execute(dtoToTable(req.Table), req.Key)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, tableResponse{Data: tableToDTO(result)})
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	var req searchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}

	result := h.search.Execute(dtoToTable(req.Table), req.Key)

	path := result.TraversalPath
	if path == nil {
		path = []int{}
	}
	writeJSON(w, http.StatusOK, searchResponse{
		Data: searchData{
			Found:         result.Found,
			BucketModule:  result.BucketModule,
			TraversalPath: path,
			SlotPosition:  result.SlotPosition,
		},
	})
}

// ── conversions ───────────────────────────────────────────────────────────────

func dtoToTable(dto dispersionTableDTO) domain.DispersionTable {
	dataArray := make([]domain.Slot, len(dto.DataArray))
	for i, s := range dto.DataArray {
		dataArray[i] = domain.Slot{Position: s.Position, Key: s.Key, Value: s.Value, NextCursor: s.NextCursor}
	}
	bucketHeads := make([]domain.BucketHead, len(dto.BucketHeads))
	for i, bh := range dto.BucketHeads {
		chain := make([]int, len(bh.Chain))
		copy(chain, bh.Chain)
		bucketHeads[i] = domain.BucketHead{Module: bh.Module, HeadPosition: bh.HeadPosition, Chain: chain}
	}
	return domain.DispersionTable{
		Modulus:       dto.Modulus,
		BucketHeads:   bucketHeads,
		DataArray:     dataArray,
		NextAvailable: dto.NextAvailable,
		Capacity:      dto.Capacity,
	}
}

func tableToDTO(t domain.DispersionTable) dispersionTableDTO {
	dataArray := make([]slotDTO, len(t.DataArray))
	for i, s := range t.DataArray {
		dataArray[i] = slotDTO{Position: s.Position, Key: s.Key, Value: s.Value, NextCursor: s.NextCursor}
	}
	bucketHeads := make([]bucketHeadDTO, len(t.BucketHeads))
	for i, bh := range t.BucketHeads {
		chain := make([]int, len(bh.Chain))
		copy(chain, bh.Chain)
		bucketHeads[i] = bucketHeadDTO{Module: bh.Module, HeadPosition: bh.HeadPosition, Chain: chain}
	}
	return dispersionTableDTO{
		Modulus:       t.Modulus,
		BucketHeads:   bucketHeads,
		DataArray:     dataArray,
		NextAvailable: t.NextAvailable,
		Capacity:      t.Capacity,
	}
}

func domainErrToHTTP(err error) (string, int) {
	switch {
	case errors.Is(err, domain.ErrNotPrime):
		return "NOT_PRIME", http.StatusBadRequest
	case errors.Is(err, domain.ErrDuplicateKey):
		return "DUPLICATE_KEY", http.StatusConflict
	case errors.Is(err, domain.ErrKeyNotFound):
		return "KEY_NOT_FOUND", http.StatusNotFound
	case errors.Is(err, domain.ErrTableFull):
		return "TABLE_FULL", http.StatusBadRequest
	default:
		return "INTERNAL_ERROR", http.StatusInternalServerError
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, errorResponse{Error: errorDetail{Code: code, Message: msg}})
}
