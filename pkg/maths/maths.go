// Package maths has the number helpers puzzles keep needing. Use the min/max
// builtins and slices.Min/Max for extremes.
package maths

// Integer is any integer type.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Signed is any signed integer type.
type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// Number is any integer or float type.
type Number interface {
	Integer | ~float32 | ~float64
}

// Sum adds all values.
func Sum[T Number](values ...T) (sum T) {
	for _, v := range values {
		sum += v
	}
	return sum
}

// Product multiplies all values; the product of nothing is 1.
func Product[T Number](values ...T) T {
	product := T(1)
	for _, v := range values {
		product *= v
	}
	return product
}

// Abs returns |v|.
func Abs[T Signed | ~float32 | ~float64](v T) T {
	if v < 0 {
		return -v
	}
	return v
}

// Sign returns -1, 0 or 1.
func Sign[T Number](v T) int {
	switch {
	case v < 0:
		return -1
	case v > 0:
		return 1
	}
	return 0
}

// Mod returns a modulo m in [0, m) even for negative a: the one you want for
// wrapping around dials and toroidal grids.
func Mod[T Integer](a, m T) T {
	return (a%m + m) % m
}

// Pow returns base**exp for exp >= 0 by repeated squaring.
func Pow[T Integer](base T, exp int) T {
	result := T(1)
	for exp > 0 {
		if exp&1 == 1 {
			result *= base
		}
		base *= base
		exp >>= 1
	}
	return result
}

// GCD returns the greatest common divisor (always non-negative).
func GCD[T Integer](a, b T) T {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

// LCM returns the least common multiple of all values (1 for none).
func LCM[T Integer](values ...T) T {
	result := T(1)
	for _, v := range values {
		result = result / GCD(result, v) * v
	}
	return result
}

// Concat glues the decimal digits of b after a: Concat(12, 345) == 12345.
func Concat[T Integer](a, b T) T {
	pow := T(10)
	for b >= pow {
		pow *= 10
	}
	return a*pow + b
}

// Digits returns the number of decimal digits in n (1 for 0).
func Digits[T Integer](n T) int {
	if n < 0 {
		n = -n
	}
	d := 1
	for n >= 10 {
		n /= 10
		d++
	}
	return d
}

// ExtGCD returns g, x, y with a*x + b*y == g == gcd(a, b).
func ExtGCD(a, b int) (g, x, y int) {
	if b == 0 {
		return a, 1, 0
	}
	g, x1, y1 := ExtGCD(b, a%b)
	return g, y1, x1 - (a/b)*y1
}

// CRT solves x ≡ remainders[i] (mod moduli[i]) for pairwise-compatible moduli.
// It returns the smallest non-negative x and the combined modulus, or ok=false
// when the system has no solution.
func CRT(remainders, moduli []int) (x, m int, ok bool) {
	x, m = 0, 1
	for i := range remainders {
		r, n := Mod(remainders[i], moduli[i]), moduli[i]
		g, p, _ := ExtGCD(m, n)
		if (r-x)%g != 0 {
			return 0, 0, false
		}
		lcm := m / g * n
		x = Mod(x+m*Mod((r-x)/g*p, n/g), lcm)
		m = lcm
	}
	return x, m, true
}
