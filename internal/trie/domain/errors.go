package domain

import "errors"

var (
	ErrEmptyWord    = errors.New("word cannot be empty")
	ErrWordExists   = errors.New("word already exists in the trie")
	ErrWordNotFound = errors.New("word not found in the trie")
	ErrInvalidChar  = errors.New("word must contain only lowercase letters (a-z)")
	ErrInvalidTrie  = errors.New("invalid trie structure")
	ErrInvalidOrder = errors.New("traversal order not recognized")
)
