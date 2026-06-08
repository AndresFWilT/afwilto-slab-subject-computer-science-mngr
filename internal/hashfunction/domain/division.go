package domain

import "fmt"

// DivisionResult is the output of the Division hash method.
type DivisionResult struct {
	HashIndex   int
	Key         int
	Prime       int
	Computation string
}

// Division computes h(key) = key % prime.
func Division(key, prime int) (DivisionResult, error) {
	if key < 0 {
		return DivisionResult{}, ErrNegativeKey
	}
	if !IsPrime(prime) {
		return DivisionResult{}, ErrNotPrime
	}
	hashIndex := key % prime
	return DivisionResult{
		HashIndex:   hashIndex,
		Key:         key,
		Prime:       prime,
		Computation: fmt.Sprintf("%d %% %d = %d", key, prime, hashIndex),
	}, nil
}
