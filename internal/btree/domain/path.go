package domain

// PathStep records one node visited during a tree traversal.
// ChildIndex is the index of the child descended into (-1 if the key was found at this node).
type PathStep struct {
	NodeKeys   []string
	ChildIndex int
}

// Path is the sequence of steps from the root to the node where the key was found (or not).
type Path []PathStep
