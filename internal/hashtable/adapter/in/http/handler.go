package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/afwilto/computer-science-mngr/internal/hashtable/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/hashtable/domain"
)

// Handler exposes the three hash-table use cases over HTTP.
// Each use case is injected individually (Interface Segregation).
type Handler struct {
	insertUC in.InsertEntryUseCase
	deleteUC in.DeleteEntryUseCase
	findUC   in.FindEntryUseCase
}

func NewHandler(ins in.InsertEntryUseCase, del in.DeleteEntryUseCase, fin in.FindEntryUseCase) *Handler {
	return &Handler{insertUC: ins, deleteUC: del, findUC: fin}
}

// Insert handles POST /api/v1/hash-table/insert.
func (h *Handler) Insert(w http.ResponseWriter, r *http.Request) {
	var req insertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	table, err := dtoToTable(req.Table)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}
	entry := domain.Entry{Key: req.Entry.Key, Label: req.Entry.Label}
	updated, loc, err := h.insertUC.Execute(table, entry)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, successResponse{
		Data: responseData{
			Table: tableToDTO(updated),
			Operation: operationDTO{Type: "INSERT", Key: req.Entry.Key,
				Location: locationDTO{BucketIndex: loc.BucketIndex, ChainIndex: loc.ChainIndex}},
		},
	})
}

// Delete handles POST /api/v1/hash-table/delete.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	var req deleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	table, err := dtoToTable(req.Table)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}
	updated, loc, err := h.deleteUC.Execute(table, req.Key)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, successResponse{
		Data: responseData{
			Table: tableToDTO(updated),
			Operation: operationDTO{Type: "DELETE", Key: req.Key,
				Location: locationDTO{BucketIndex: loc.BucketIndex, ChainIndex: loc.ChainIndex}},
		},
	})
}

// Find handles POST /api/v1/hash-table/find.
func (h *Handler) Find(w http.ResponseWriter, r *http.Request) {
	var req findRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	table, err := dtoToTable(req.Table)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}
	loc, err := h.findUC.Execute(table, req.Key)
	if err != nil {
		code, status := domainErrToHTTP(err)
		writeError(w, status, code, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, successResponse{
		Data: responseData{
			Table: tableToDTO(table), // unchanged on find
			Operation: operationDTO{Type: "FIND", Key: req.Key,
				Location: locationDTO{BucketIndex: loc.BucketIndex, ChainIndex: loc.ChainIndex}},
		},
	})
}

// ── DTO ↔ domain conversions ──────────────────────────────────────────────────

func dtoToTable(dto tableDTO) (domain.HashTable, error) {
	m, err := domain.NewPrimeModulus(dto.Modulus)
	if err != nil {
		return domain.HashTable{}, err
	}
	buckets := make([]domain.BucketData, len(dto.Buckets))
	for i, b := range dto.Buckets {
		entries := make([]domain.Entry, len(b.Chain))
		for j, e := range b.Chain {
			entries[j] = domain.Entry{Key: e.Key, Label: e.Label}
		}
		buckets[i] = domain.BucketData{BucketIndex: b.BucketIndex, Entries: entries}
	}
	return domain.NewHashTableFromBuckets(m, buckets)
}

func tableToDTO(t domain.HashTable) tableDTO {
	buckets := make([]bucketDTO, 0, t.Modulus())
	for i, chain := range t.Chains() {
		if chain.Len() == 0 {
			continue // sparse: omit empty buckets
		}
		chain_ := make([]entryDTO, chain.Len())
		for j, e := range chain.Entries() {
			chain_[j] = entryDTO{Key: e.Key, Label: e.Label}
		}
		buckets = append(buckets, bucketDTO{BucketIndex: i, Chain: chain_})
	}
	return tableDTO{Modulus: t.Modulus(), Buckets: buckets}
}

// ── HTTP helpers ──────────────────────────────────────────────────────────────

func domainErrToHTTP(err error) (string, int) {
	switch {
	case errors.Is(err, domain.ErrNotPrime):
		return "NOT_PRIME", http.StatusBadRequest
	case errors.Is(err, domain.ErrKeyExists):
		return "KEY_EXISTS", http.StatusConflict
	case errors.Is(err, domain.ErrKeyNotFound):
		return "KEY_NOT_FOUND", http.StatusNotFound
	case errors.Is(err, domain.ErrInvalidKey):
		return "INVALID_KEY", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidTable):
		return "INVALID_TABLE", http.StatusBadRequest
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
