package domain

import "sort"

// TrieNode is immutable. The root node has Character == 0 (no character).
// Children are always kept sorted by Character.
type TrieNode struct {
	Character   rune
	Children    []TrieNode
	IsTerminal  bool
	Translation string
}

func newNode(c rune) TrieNode {
	return TrieNode{Character: c}
}

func (n TrieNode) findChild(c rune) (TrieNode, bool) {
	for _, child := range n.Children {
		if child.Character == c {
			return child, true
		}
	}
	return TrieNode{}, false
}

// withChild returns a new node with the given child inserted or replaced (sorted).
func (n TrieNode) withChild(child TrieNode) TrieNode {
	children := make([]TrieNode, 0, len(n.Children)+1)
	replaced := false
	for _, c := range n.Children {
		if c.Character == child.Character {
			children = append(children, child)
			replaced = true
		} else {
			children = append(children, c)
		}
	}
	if !replaced {
		children = append(children, child)
		sort.Slice(children, func(i, j int) bool {
			return children[i].Character < children[j].Character
		})
	}
	return TrieNode{
		Character:   n.Character,
		Children:    children,
		IsTerminal:  n.IsTerminal,
		Translation: n.Translation,
	}
}

// withoutChild returns a new node with the child for character c removed.
func (n TrieNode) withoutChild(c rune) TrieNode {
	children := make([]TrieNode, 0, len(n.Children))
	for _, child := range n.Children {
		if child.Character != c {
			children = append(children, child)
		}
	}
	return TrieNode{
		Character:   n.Character,
		Children:    children,
		IsTerminal:  n.IsTerminal,
		Translation: n.Translation,
	}
}

// isPrunable reports whether this node can be removed during deletion
// (not a terminal and has no children).
func (n TrieNode) isPrunable() bool {
	return !n.IsTerminal && len(n.Children) == 0
}
