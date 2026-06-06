package http

import "github.com/afwilto/computer-science-mngr/internal/lcrs/domain"

// ── Wire types ─────────────────────────────────────────────────────────────────

type naryChildDTO struct {
	Label  string `json:"label"`
	Weight int    `json:"weight"`
}

type naryNodeDTO struct {
	Label    string         `json:"label"`
	Children []naryChildDTO `json:"children"`
}

type naryTreeDTO struct {
	Root  string        `json:"root"`
	Nodes []naryNodeDTO `json:"nodes"`
}

type binaryNodeDTO struct {
	Label  string         `json:"label"`
	Weight int            `json:"weight"`
	Left   *binaryNodeDTO `json:"left"`
	Right  *binaryNodeDTO `json:"right"`
}

type binaryTreeDTO struct {
	Root *binaryNodeDTO `json:"root"`
}

type pathResultDTO struct {
	Leaf            string   `json:"leaf"`
	TotalPathWeight int      `json:"totalWeight"`
	Path            []string `json:"path"`
	PathWeights     []int    `json:"pathWeights"`
}

type traversalStepDTO struct {
	Label  string `json:"label"`
	Weight int    `json:"weight"`
}

type traversalResultDTO struct {
	Order    string             `json:"order"`
	Sequence []traversalStepDTO `json:"sequence"`
}

// ── Requests ───────────────────────────────────────────────────────────────────

type transformRequest struct {
	NaryTree naryTreeDTO `json:"naryTree"`
}

type shortestPathRequest struct {
	NaryTree naryTreeDTO `json:"naryTree"`
}

type traverseRequest struct {
	BinaryTree binaryTreeDTO `json:"binaryTree"`
	Order      string        `json:"order"`
}

// ── Envelopes ──────────────────────────────────────────────────────────────────

type transformResponseData struct {
	NaryTree   naryTreeDTO   `json:"naryTree"`
	BinaryTree binaryTreeDTO `json:"binaryTree"`
}

type shortestPathResponseData struct {
	NaryTree     naryTreeDTO   `json:"naryTree"`
	BinaryTree   binaryTreeDTO `json:"binaryTree"`
	ShortestPath pathResultDTO `json:"shortestPath"`
}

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

func toDomainNaryTree(dto naryTreeDTO) (domain.NaryTree, error) {
	if len(dto.Root) != 1 {
		return domain.NaryTree{}, domain.ErrInvalidTreeStructure
	}
	root := rune(dto.Root[0])
	nodes := make([]domain.NaryNode, 0, len(dto.Nodes))
	for _, n := range dto.Nodes {
		if len(n.Label) != 1 {
			return domain.NaryTree{}, domain.ErrInvalidTreeStructure
		}
		children := make([]domain.NaryChild, 0, len(n.Children))
		for _, c := range n.Children {
			if len(c.Label) != 1 {
				return domain.NaryTree{}, domain.ErrInvalidTreeStructure
			}
			children = append(children, domain.NaryChild{Label: rune(c.Label[0]), Weight: c.Weight})
		}
		nodes = append(nodes, domain.NaryNode{Label: rune(n.Label[0]), Children: children})
	}
	return domain.NaryTree{Root: root, Nodes: nodes}, nil
}

func toDomainBinaryTree(dto binaryTreeDTO) domain.BinaryTree {
	return domain.BinaryTree{Root: toDomainBinaryNode(dto.Root)}
}

func toDomainBinaryNode(dto *binaryNodeDTO) *domain.BinaryNode {
	if dto == nil || len(dto.Label) == 0 {
		return nil
	}
	return &domain.BinaryNode{
		Label:  rune(dto.Label[0]),
		Weight: dto.Weight,
		Left:   toDomainBinaryNode(dto.Left),
		Right:  toDomainBinaryNode(dto.Right),
	}
}

// ── Mapping: domain → wire ─────────────────────────────────────────────────────

func toNaryTreeDTO(nary domain.NaryTree) naryTreeDTO {
	nodes := make([]naryNodeDTO, 0, len(nary.Nodes))
	for _, n := range nary.Nodes {
		children := make([]naryChildDTO, 0, len(n.Children))
		for _, c := range n.Children {
			children = append(children, naryChildDTO{Label: string(c.Label), Weight: c.Weight})
		}
		nodes = append(nodes, naryNodeDTO{Label: string(n.Label), Children: children})
	}
	return naryTreeDTO{Root: string(nary.Root), Nodes: nodes}
}

func toBinaryTreeDTO(tree domain.BinaryTree) binaryTreeDTO {
	return binaryTreeDTO{Root: toBinaryNodeDTO(tree.Root)}
}

func toBinaryNodeDTO(node *domain.BinaryNode) *binaryNodeDTO {
	if node == nil {
		return nil
	}
	return &binaryNodeDTO{
		Label:  string(node.Label),
		Weight: node.Weight,
		Left:   toBinaryNodeDTO(node.Left),
		Right:  toBinaryNodeDTO(node.Right),
	}
}

func toPathResultDTO(p domain.PathResult) pathResultDTO {
	path := make([]string, len(p.Path))
	for i, r := range p.Path {
		path[i] = string(r)
	}
	weights := p.PathWeights
	if weights == nil {
		weights = []int{}
	}
	return pathResultDTO{
		Leaf:            string(p.Leaf),
		TotalPathWeight: p.TotalPathWeight,
		Path:            path,
		PathWeights:     weights,
	}
}

func toTraversalResultDTO(r domain.TraversalResult) traversalResultDTO {
	seq := make([]traversalStepDTO, 0, len(r.Sequence))
	for _, s := range r.Sequence {
		seq = append(seq, traversalStepDTO{Label: string(s.Label), Weight: s.Weight})
	}
	return traversalResultDTO{Order: string(r.Order), Sequence: seq}
}
