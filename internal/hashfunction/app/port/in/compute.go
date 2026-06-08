package in

// HashComputeRequest carries the method discriminator and all possible parameters.
// Method-specific fields are zero-valued when not needed.
type HashComputeRequest struct {
	Method    string // DIVISION | MID_SQUARE | FOLDING | TRANSFORMATION
	Key       int
	Prime     int // Division
	BitWidth  int // MidSquare, Folding
	Base      int // Transformation
	ArraySize int // Transformation
}

// HashComputeResult carries the unified hash output for all methods.
type HashComputeResult struct {
	Method    string
	HashIndex int
	Steps     map[string]any
}

// ComputeHashUseCase is the inbound port for all hash function methods.
type ComputeHashUseCase interface {
	Execute(req HashComputeRequest) (HashComputeResult, error)
}
