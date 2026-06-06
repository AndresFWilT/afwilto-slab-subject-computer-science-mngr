package domain

// Trie is the aggregate root.
type Trie struct {
	Root TrieNode
}

// DictionaryEntry is a matched word + its translation.
type DictionaryEntry struct {
	Word        string
	Translation string
}

// SearchResult is returned by SearchPrefix.
type SearchResult struct {
	Prefix  string
	Matches []DictionaryEntry
}

// ── Insert ────────────────────────────────────────────────────────────────────

// Insert adds word+translation to the trie. Returns ErrWordExists if already terminal.
// The second return value is the character path from root to the inserted node.
func (t Trie) Insert(word Word, translation string) (Trie, []string, error) {
	newRoot, path, err := insertNode(t.Root, word.String(), 0, translation)
	if err != nil {
		return t, nil, err
	}
	return Trie{Root: newRoot}, path, nil
}

func insertNode(n TrieNode, word string, depth int, translation string) (TrieNode, []string, error) {
	if depth == len(word) {
		if n.IsTerminal {
			return n, nil, ErrWordExists
		}
		return TrieNode{
			Character:   n.Character,
			Children:    n.Children,
			IsTerminal:  true,
			Translation: translation,
		}, []string{}, nil
	}
	c := rune(word[depth])
	child, exists := n.findChild(c)
	if !exists {
		child = newNode(c)
	}
	newChild, path, err := insertNode(child, word, depth+1, translation)
	if err != nil {
		return n, nil, err
	}
	return n.withChild(newChild), append([]string{string(c)}, path...), nil
}

// ── Delete ────────────────────────────────────────────────────────────────────

// Delete removes word from the trie with proper node pruning.
// Returns ErrWordNotFound if the word is not terminal.
func (t Trie) Delete(word Word) (Trie, []string, error) {
	newRoot, path, err := deleteNode(t.Root, word.String(), 0)
	if err != nil {
		return t, nil, err
	}
	return Trie{Root: newRoot}, path, nil
}

func deleteNode(n TrieNode, word string, depth int) (TrieNode, []string, error) {
	if depth == len(word) {
		if !n.IsTerminal {
			return n, nil, ErrWordNotFound
		}
		return TrieNode{
			Character: n.Character,
			Children:  n.Children,
		}, []string{}, nil
	}
	c := rune(word[depth])
	child, exists := n.findChild(c)
	if !exists {
		return n, nil, ErrWordNotFound
	}
	newChild, path, err := deleteNode(child, word, depth+1)
	if err != nil {
		return n, nil, err
	}
	if newChild.isPrunable() {
		return n.withoutChild(c), append([]string{string(c)}, path...), nil
	}
	return n.withChild(newChild), append([]string{string(c)}, path...), nil
}

// ── Search ────────────────────────────────────────────────────────────────────

// SearchPrefix returns all words (up to 50) that start with prefix.
// An empty prefix returns all words in the trie.
func (t Trie) SearchPrefix(prefix string) SearchResult {
	node := t.Root
	for _, c := range prefix {
		child, exists := node.findChild(c)
		if !exists {
			return SearchResult{Prefix: prefix, Matches: []DictionaryEntry{}}
		}
		node = child
	}
	var matches []DictionaryEntry
	collectWords(node, prefix, &matches)
	if len(matches) > 50 {
		matches = matches[:50]
	}
	return SearchResult{Prefix: prefix, Matches: matches}
}

func collectWords(n TrieNode, current string, results *[]DictionaryEntry) {
	if n.IsTerminal {
		*results = append(*results, DictionaryEntry{Word: current, Translation: n.Translation})
	}
	for _, child := range n.Children {
		collectWords(child, current+string(child.Character), results)
	}
}

// ── Traverse ──────────────────────────────────────────────────────────────────

// Traverse returns the character sequence for the given traversal order.
func (t Trie) Traverse(order TraversalOrder) (TraversalResult, error) {
	var seq []string
	switch order {
	case Preorder:
		preorderVisit(t.Root, &seq)
	case Inorder:
		inorderVisit(t.Root, &seq)
	case Postorder:
		postorderVisit(t.Root, &seq)
	default:
		return TraversalResult{}, ErrInvalidOrder
	}
	return TraversalResult{Order: order, Sequence: seq}, nil
}

func preorderVisit(n TrieNode, seq *[]string) {
	if n.Character != 0 {
		*seq = append(*seq, string(n.Character))
	}
	for _, child := range n.Children {
		preorderVisit(child, seq)
	}
}

// inorderVisit: visit first child, then current node, then remaining children.
func inorderVisit(n TrieNode, seq *[]string) {
	if len(n.Children) == 0 {
		if n.Character != 0 {
			*seq = append(*seq, string(n.Character))
		}
		return
	}
	inorderVisit(n.Children[0], seq)
	if n.Character != 0 {
		*seq = append(*seq, string(n.Character))
	}
	for _, child := range n.Children[1:] {
		inorderVisit(child, seq)
	}
}

func postorderVisit(n TrieNode, seq *[]string) {
	for _, child := range n.Children {
		postorderVisit(child, seq)
	}
	if n.Character != 0 {
		*seq = append(*seq, string(n.Character))
	}
}

// ── Validation ────────────────────────────────────────────────────────────────

// ValidateTrie checks that all node characters are valid a-z runes (or 0 for root).
func ValidateTrie(n TrieNode, isRoot bool) error {
	if !isRoot && (n.Character < 'a' || n.Character > 'z') {
		return ErrInvalidTrie
	}
	for _, child := range n.Children {
		if err := ValidateTrie(child, false); err != nil {
			return err
		}
	}
	return nil
}
