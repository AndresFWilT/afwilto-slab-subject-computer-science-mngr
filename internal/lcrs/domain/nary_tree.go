package domain

import "fmt"

// NaryChild is a labeled, weighted edge to a child node.
type NaryChild struct {
	Label  rune
	Weight int
}

// NaryNode is a node in the general N-ary tree.
type NaryNode struct {
	Label    rune
	Children []NaryChild
}

// NaryTree is the validated general tree input.
type NaryTree struct {
	Root  rune
	Nodes []NaryNode
}

// Validate checks structural invariants: no duplicates, no orphans, no negative weights,
// all child references resolved.
func (t NaryTree) Validate() error {
	if len(t.Nodes) == 0 {
		return ErrEmptyTree
	}

	seen := make(map[rune]bool, len(t.Nodes))
	nodeMap := make(map[rune]NaryNode, len(t.Nodes))
	for _, n := range t.Nodes {
		if seen[n.Label] {
			return fmt.Errorf("%w: %q", ErrDuplicateLabel, string(n.Label))
		}
		seen[n.Label] = true
		nodeMap[n.Label] = n
	}

	if _, ok := nodeMap[t.Root]; !ok {
		return fmt.Errorf("%w: root %q not found in nodes", ErrInvalidTreeStructure, string(t.Root))
	}

	for _, n := range t.Nodes {
		for _, child := range n.Children {
			if child.Weight < 0 {
				return fmt.Errorf("%w: weight %d on child %q of %q", ErrInvalidWeight, child.Weight, string(child.Label), string(n.Label))
			}
			if _, ok := nodeMap[child.Label]; !ok {
				return fmt.Errorf("%w: child %q of %q is not defined", ErrInvalidTreeStructure, string(child.Label), string(n.Label))
			}
		}
	}

	reachable := make(map[rune]bool, len(t.Nodes))
	var dfs func(rune)
	dfs = func(label rune) {
		reachable[label] = true
		for _, child := range nodeMap[label].Children {
			if !reachable[child.Label] {
				dfs(child.Label)
			}
		}
	}
	dfs(t.Root)

	for _, n := range t.Nodes {
		if !reachable[n.Label] {
			return fmt.Errorf("%w: %q", ErrOrphanNode, string(n.Label))
		}
	}

	return nil
}

// NodeMap returns a label-keyed map of nodes for convenient lookups.
func (t NaryTree) NodeMap() map[rune]NaryNode {
	m := make(map[rune]NaryNode, len(t.Nodes))
	for _, n := range t.Nodes {
		m[n.Label] = n
	}
	return m
}
