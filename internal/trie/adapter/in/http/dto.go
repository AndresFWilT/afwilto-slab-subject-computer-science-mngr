package http

import "github.com/afwilto/computer-science-mngr/internal/trie/domain"

// ── Wire types ─────────────────────────────────────────────────────────────────

type trieNodeDTO struct {
	Character   *string       `json:"character"`
	IsTerminal  bool          `json:"isTerminal"`
	Translation *string       `json:"translation"`
	Children    []trieNodeDTO `json:"children"`
}

type trieDTO struct {
	Root trieNodeDTO `json:"root"`
}

type operationDTO struct {
	Type         string   `json:"type"`
	Word         string   `json:"word"`
	Translation  string   `json:"translation,omitempty"`
	AffectedPath []string `json:"affectedPath"`
}

type operationResultDTO struct {
	Trie      trieDTO      `json:"trie"`
	Operation operationDTO `json:"operation"`
}

type dictionaryEntryDTO struct {
	Word        string `json:"word"`
	Translation string `json:"translation"`
}

type searchResultDTO struct {
	Prefix  string               `json:"prefix"`
	Matches []dictionaryEntryDTO `json:"matches"`
}

type traversalResultDTO struct {
	Order    string   `json:"order"`
	Sequence []string `json:"sequence"`
}

// ── Requests ───────────────────────────────────────────────────────────────────

type insertRequest struct {
	Trie        trieDTO `json:"trie"`
	Word        string  `json:"word"`
	Translation string  `json:"translation"`
}

type wordRequest struct {
	Trie trieDTO `json:"trie"`
	Word string  `json:"word"`
}

type searchRequest struct {
	Trie   trieDTO `json:"trie"`
	Prefix string  `json:"prefix"`
}

type traverseRequest struct {
	Trie  trieDTO `json:"trie"`
	Order string  `json:"order"`
}

// ── Envelopes ──────────────────────────────────────────────────────────────────

type responseEnvelope struct {
	Data any `json:"data"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ── Mapping: wire → domain ─────────────────────────────────────────────────────

func toDomainNode(dto trieNodeDTO) domain.TrieNode {
	var char rune
	if dto.Character != nil && len(*dto.Character) > 0 {
		char = rune((*dto.Character)[0])
	}
	var translation string
	if dto.Translation != nil {
		translation = *dto.Translation
	}
	children := make([]domain.TrieNode, 0, len(dto.Children))
	for _, c := range dto.Children {
		children = append(children, toDomainNode(c))
	}
	return domain.TrieNode{
		Character:   char,
		Children:    children,
		IsTerminal:  dto.IsTerminal,
		Translation: translation,
	}
}

// ── Mapping: domain → wire ─────────────────────────────────────────────────────

func toNodeDTO(node domain.TrieNode) trieNodeDTO {
	var char *string
	if node.Character != 0 {
		s := string(node.Character)
		char = &s
	}
	var translation *string
	if node.Translation != "" {
		t := node.Translation
		translation = &t
	}
	children := make([]trieNodeDTO, 0, len(node.Children))
	for _, c := range node.Children {
		children = append(children, toNodeDTO(c))
	}
	return trieNodeDTO{
		Character:   char,
		IsTerminal:  node.IsTerminal,
		Translation: translation,
		Children:    children,
	}
}

func ensureStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
