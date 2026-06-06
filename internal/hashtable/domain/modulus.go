package domain

import (
	"fmt"
	"math"
)

// MaxModulus caps the prime modulus to prevent abuse.
const MaxModulus = 997

// PrimeModulus is a validated prime integer used as the hash table's modulus.
// Immutable value object — the constructor is the only source of truth for primality.
type PrimeModulus struct {
	value int
}

// NewPrimeModulus returns a PrimeModulus or ErrNotPrime.
// Correctness over the legacy esPrimo (which excluded 4 as a literal but
// mishandled 2, 3, and numbers close to their half-values).
func NewPrimeModulus(n int) (PrimeModulus, error) {
	if n <= 1 || n > MaxModulus {
		return PrimeModulus{}, fmt.Errorf("%w: %d", ErrNotPrime, n)
	}
	if !isPrime(n) {
		return PrimeModulus{}, fmt.Errorf("%w: %d", ErrNotPrime, n)
	}
	return PrimeModulus{value: n}, nil
}

func (m PrimeModulus) Value() int { return m.value }

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 || n == 3 {
		return true
	}
	if n%2 == 0 || n%3 == 0 {
		return false
	}
	for i := 5; i <= int(math.Sqrt(float64(n))); i += 6 {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
	}
	return true
}
