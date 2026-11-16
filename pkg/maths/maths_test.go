package maths

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBasics(t *testing.T) {
	assert.Equal(t, 10, Sum(1, 2, 3, 4))
	assert.Equal(t, 24, Product(1, 2, 3, 4))
	assert.Equal(t, 1, Product[int](), "empty product is 1")
	assert.Equal(t, 3, Abs(-3))
	assert.Equal(t, 2.5, Abs(-2.5))
	assert.Equal(t, -1, Sign(-7))
	assert.Equal(t, 0, Sign(0))
	assert.Equal(t, 1024, Pow(2, 10))
	assert.Equal(t, int64(1), Pow(int64(7), 0))
}

func TestMod(t *testing.T) {
	assert.Equal(t, 2, Mod(-8, 10))
	assert.Equal(t, 0, Mod(-10, 10))
	assert.Equal(t, 3, Mod(13, 10))
}

func TestGCDLCM(t *testing.T) {
	assert.Equal(t, 6, GCD(12, 18))
	assert.Equal(t, 6, GCD(-12, 18))
	assert.Equal(t, 36, LCM(12, 18))
	assert.Equal(t, 60, LCM(3, 4, 5))
	assert.Equal(t, 1, LCM[int]())
}

func TestConcatDigits(t *testing.T) {
	assert.Equal(t, 12345, Concat(12, 345))
	assert.Equal(t, 10, Concat(1, 0))
	assert.Equal(t, 1, Digits(0))
	assert.Equal(t, 3, Digits(-100))
}

func TestCRT(t *testing.T) {
	x, m, ok := CRT([]int{2, 3, 2}, []int{3, 5, 7})
	assert.True(t, ok)
	assert.Equal(t, 23, x)
	assert.Equal(t, 105, m)

	// Non-coprime but compatible moduli.
	x, m, ok = CRT([]int{2, 4}, []int{4, 6})
	assert.True(t, ok)
	assert.Equal(t, 10, x)
	assert.Equal(t, 12, m)

	_, _, ok = CRT([]int{1, 2}, []int{4, 6})
	assert.False(t, ok)
}

func TestPrimes(t *testing.T) {
	assert.Equal(t, []int{2, 3, 5, 7, 11, 13, 17, 19}, Primes(20))
	assert.Nil(t, Primes(1))
	for n, want := range map[int]int{1: 2, 2: 3, 5: 11, 8: 19, 1000: 7919} {
		assert.Equal(t, want, NthPrime(n), "prime #%d", n)
	}
	assert.True(t, IsPrime(7919))
	assert.False(t, IsPrime(7917))
	assert.False(t, IsPrime(1))
	assert.Equal(t, []int{2, 2, 3, 7}, Factorize(84))
	assert.Equal(t, []int{97}, Factorize(97))
}

func BenchmarkPrimes1M(b *testing.B) {
	for b.Loop() {
		Primes(1_000_000)
	}
}
