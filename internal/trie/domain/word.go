package domain

// Word is a validated value object: non-empty, lowercase ASCII (a-z) only.
type Word struct {
	value string
}

func NewWord(s string) (Word, error) {
	if s == "" {
		return Word{}, ErrEmptyWord
	}
	for _, r := range s {
		if r < 'a' || r > 'z' {
			return Word{}, ErrInvalidChar
		}
	}
	return Word{value: s}, nil
}

func (w Word) String() string { return w.value }
