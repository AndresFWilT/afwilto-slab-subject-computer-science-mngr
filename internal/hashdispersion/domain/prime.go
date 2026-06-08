package domain

// IsPrime reports whether n is prime. Correctly handles 0, 1, 2, 3 and all
// edge cases that the legacy esPrimo() missed (it returned true for 0 and 1).
func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n == 2 {
		return true
	}
	if n%2 == 0 {
		return false
	}
	for i := 3; i*i <= n; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}
