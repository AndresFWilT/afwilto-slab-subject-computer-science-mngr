package http

import "github.com/afwilto/computer-science-mngr/internal/btree/domain"

// ── Wire types ─────────────────────────────────────────────────────────────────

type nodeDTO struct {
	Keys     []string  `json:"keys"`
	Children []nodeDTO `json:"children"`
}

type treeDTO struct {
	Order int     `json:"order"`
	Root  nodeDTO `json:"root"`
}

type pathStepDTO struct {
	NodeKeys   []string `json:"nodeKeys"`
	ChildIndex int      `json:"childIndex"`
}

type operationDTO struct {
	Type         string        `json:"type"`
	Key          string        `json:"key"`
	AffectedPath []pathStepDTO `json:"affectedPath"`
}

type operationResultDTO struct {
	Tree      treeDTO      `json:"tree"`
	Operation operationDTO `json:"operation"`
}

// ── Requests ───────────────────────────────────────────────────────────────────

type keyRequest struct {
	Tree treeDTO `json:"tree"`
	Key  string  `json:"key"`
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

func toDomainNode(dto nodeDTO) domain.BTreeNode {
	children := make([]domain.BTreeNode, 0, len(dto.Children))
	for _, c := range dto.Children {
		children = append(children, toDomainNode(c))
	}
	if len(children) == 0 {
		children = nil
	}
	keys := dto.Keys
	if len(keys) == 0 {
		keys = nil
	}
	return domain.BTreeNode{Keys: keys, Children: children}
}

// ── Mapping: domain → wire ─────────────────────────────────────────────────────

func toNodeDTO(node domain.BTreeNode) nodeDTO {
	children := make([]nodeDTO, 0, len(node.Children))
	for _, c := range node.Children {
		children = append(children, toNodeDTO(c))
	}
	keys := node.Keys
	if keys == nil {
		keys = []string{}
	}
	return nodeDTO{Keys: keys, Children: children}
}

func toTreeDTO(tree domain.BTree) treeDTO {
	return treeDTO{Order: tree.Order.Value(), Root: toNodeDTO(tree.Root)}
}

func toPathDTO(path domain.Path) []pathStepDTO {
	steps := make([]pathStepDTO, 0, len(path))
	for _, s := range path {
		keys := s.NodeKeys
		if keys == nil {
			keys = []string{}
		}
		steps = append(steps, pathStepDTO{NodeKeys: keys, ChildIndex: s.ChildIndex})
	}
	return steps
}
