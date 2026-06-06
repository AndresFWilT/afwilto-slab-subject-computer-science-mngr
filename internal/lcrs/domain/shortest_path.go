package domain

// PathResult is the output of FindShortestLeafPath.
type PathResult struct {
	Leaf            rune
	TotalPathWeight int
	Path            []rune
	PathWeights     []int
}

// FindShortestLeafPath walks the N-ary tree and returns the leaf node whose
// root-to-leaf edge-weight sum is minimal. DFS left-first; first encountered
// wins on ties.
//
// The algorithm operates on the N-ary tree directly so path semantics are clear:
// only parent→child edges add weight; sibling traversal does not.
func FindShortestLeafPath(nary NaryTree) (PathResult, error) {
	if len(nary.Nodes) == 0 {
		return PathResult{}, ErrEmptyTree
	}
	nodeMap := nary.NodeMap()
	result, found := dfsLeaf(nary.Root, 0, []rune{}, []int{}, nodeMap)
	if !found {
		return PathResult{}, ErrEmptyTree
	}
	return result, nil
}

func dfsLeaf(label rune, sumSoFar int, path []rune, weights []int, nodeMap map[rune]NaryNode) (PathResult, bool) {
	newPath := make([]rune, len(path)+1)
	copy(newPath, path)
	newPath[len(path)] = label

	node := nodeMap[label]
	if len(node.Children) == 0 {
		return PathResult{
			Leaf:            label,
			TotalPathWeight: sumSoFar,
			Path:            newPath,
			PathWeights:     weights,
		}, true
	}

	var best PathResult
	found := false
	for _, child := range node.Children {
		newWeights := make([]int, len(weights)+1)
		copy(newWeights, weights)
		newWeights[len(weights)] = child.Weight

		result, ok := dfsLeaf(child.Label, sumSoFar+child.Weight, newPath, newWeights, nodeMap)
		if ok && (!found || result.TotalPathWeight < best.TotalPathWeight) {
			best = result
			found = true
		}
	}
	return best, found
}
