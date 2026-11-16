package maths

// IsPrime reports whether n is prime, by trial division.
func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	if n%2 == 0 {
		return n == 2
	}
	for i := 3; i*i <= n; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// Primes returns all primes <= limit (sieve of Eratosthenes).
func Primes(limit int) []int {
	if limit < 2 {
		return nil
	}
	composite := make([]bool, limit+1)
	primes := []int{2}
	for i := 3; i <= limit; i += 2 {
		if composite[i] {
			continue
		}
		primes = append(primes, i)
		for j := i * i; j <= limit; j += 2 * i {
			composite[j] = true
		}
	}
	return primes
}

// NthPrime returns the n-th prime, 1-based: NthPrime(1) == 2.
func NthPrime(n int) int {
	if n < 1 {
		panic("maths: NthPrime needs n >= 1")
	}
	limit := 16
	for {
		if p := Primes(limit); len(p) >= n {
			return p[n-1]
		}
		limit *= 2
	}
}

// Factorize returns the prime factors of n (n >= 2) with multiplicity, ascending.
func Factorize(n int) (factors []int) {
	for p := 2; p*p <= n; p++ {
		for n%p == 0 {
			factors = append(factors, p)
			n /= p
		}
	}
	if n > 1 {
		factors = append(factors, n)
	}
	return factors
}
