package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/afwilto/computer-science-mngr/internal/trie/app/port/in"
	"github.com/afwilto/computer-science-mngr/internal/trie/domain"
)

// Handler exposes the four Trie use cases over HTTP.
type Handler struct {
	insertUC   in.InsertWordUseCase
	deleteUC   in.DeleteWordUseCase
	searchUC   in.SearchPrefixUseCase
	traverseUC in.TraverseUseCase
}

func NewHandler(ins in.InsertWordUseCase, del in.DeleteWordUseCase, search in.SearchPrefixUseCase, trav in.TraverseUseCase) *Handler {
	return &Handler{insertUC: ins, deleteUC: del, searchUC: search, traverseUC: trav}
}

// Insert handles POST /api/v1/trie/insert.
func (h *Handler) Insert(w http.ResponseWriter, r *http.Request) {
	var req insertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	word, err := domain.NewWord(req.Word)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	trie := domain.Trie{Root: toDomainNode(req.Trie.Root)}
	if err := domain.ValidateTrie(trie.Root, true); err != nil {
		writeDomainError(w, err)
		return
	}
	newTrie, path, err := h.insertUC.Execute(trie, word, req.Translation)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, responseEnvelope{Data: operationResultDTO{
		Trie: trieDTO{Root: toNodeDTO(newTrie.Root)},
		Operation: operationDTO{
			Type:         "INSERT",
			Word:         req.Word,
			Translation:  req.Translation,
			AffectedPath: ensureStrings(path),
		},
	}})
}

// Delete handles POST /api/v1/trie/delete.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	var req wordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	word, err := domain.NewWord(req.Word)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	trie := domain.Trie{Root: toDomainNode(req.Trie.Root)}
	if err := domain.ValidateTrie(trie.Root, true); err != nil {
		writeDomainError(w, err)
		return
	}
	newTrie, path, err := h.deleteUC.Execute(trie, word)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, responseEnvelope{Data: operationResultDTO{
		Trie: trieDTO{Root: toNodeDTO(newTrie.Root)},
		Operation: operationDTO{
			Type:         "DELETE",
			Word:         req.Word,
			AffectedPath: ensureStrings(path),
		},
	}})
}

// Search handles POST /api/v1/trie/search.
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	var req searchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	trie := domain.Trie{Root: toDomainNode(req.Trie.Root)}
	result, err := h.searchUC.Execute(trie, req.Prefix)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	matches := make([]dictionaryEntryDTO, 0, len(result.Matches))
	for _, m := range result.Matches {
		matches = append(matches, dictionaryEntryDTO{Word: m.Word, Translation: m.Translation})
	}
	writeJSON(w, http.StatusOK, responseEnvelope{Data: searchResultDTO{
		Prefix:  result.Prefix,
		Matches: matches,
	}})
}

// Traverse handles POST /api/v1/trie/traverse.
func (h *Handler) Traverse(w http.ResponseWriter, r *http.Request) {
	var req traverseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "request body is not valid JSON")
		return
	}
	trie := domain.Trie{Root: toDomainNode(req.Trie.Root)}
	result, err := h.traverseUC.Execute(trie, domain.TraversalOrder(req.Order))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, responseEnvelope{Data: traversalResultDTO{
		Order:    string(result.Order),
		Sequence: ensureStrings(result.Sequence),
	}})
}

func writeDomainError(w http.ResponseWriter, err error) {
	code, status := mapError(err)
	writeError(w, status, code, err.Error())
}

func mapError(err error) (code string, status int) {
	switch {
	case errors.Is(err, domain.ErrWordExists):
		return "WORD_EXISTS", http.StatusConflict
	case errors.Is(err, domain.ErrWordNotFound):
		return "WORD_NOT_FOUND", http.StatusNotFound
	case errors.Is(err, domain.ErrEmptyWord):
		return "EMPTY_WORD", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidChar):
		return "INVALID_CHARACTER", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidTrie):
		return "INVALID_TRIE", http.StatusBadRequest
	case errors.Is(err, domain.ErrInvalidOrder):
		return "INVALID_ORDER", http.StatusBadRequest
	default:
		return "INTERNAL_ERROR", http.StatusInternalServerError
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorEnvelope{Error: errorBody{Code: code, Message: message}})
}
