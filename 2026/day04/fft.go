//go:build ignore

// Standalone FFT solver for day 4, independent of the aoc runner.
//
//	go run fft.go [input-file]   (default: input.txt)
package main

import (
	"fmt"
	"math"
	"math/bits"
	"math/cmplx"
	"os"
	"strings"
	"time"
)

func main() {
	path := "input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	input := strings.TrimRight(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")

	start := time.Now()
	p1 := part1(input)
	t1 := time.Since(start)

	start = time.Now()
	p2 := part2(input)
	t2 := time.Since(start)

	fmt.Printf("Part 1: %d  (%v)\n", p1, t1.Round(time.Microsecond))
	fmt.Printf("Part 2: %d  (%v)\n", p2, t2.Round(time.Microsecond))
	fmt.Printf("Total:  (%v)\n", (t1 + t2).Round(time.Microsecond))
}

func part1(input string) int {
	total := 0
	for _, line := range strings.Split(input, "\n") {
		total += patternFFT(line)
	}
	return total
}

func part2(input string) int {
	return patternFFT(strings.ReplaceAll(input, "\n", ""))
}

func patternFFT(barcode string) int {
	n := len(barcode)
	if n <= 1 {
		return n
	}

	size := 1
	for size < 2*n {
		size <<= 1
	}

	codes := map[byte]float64{}
	p := make([]complex128, size)
	pa := make([]complex128, size)
	pa2 := make([]complex128, size)
	for i := range n {
		c := barcode[i]
		if c == '?' {
			continue
		}
		a, ok := codes[c]
		if !ok {
			a = float64(len(codes) + 1)
			codes[c] = a
		}
		p[i] = 1
		pa[i] = complex(a, 0)
		pa2[i] = complex(a*a, 0)
	}

	fft(p, false)
	fft(pa, false)
	fft(pa2, false)

	m := p // reuse buffer
	for k := range size {
		pk, pak, pa2k := p[k], pa[k], pa2[k]
		m[k] = cmplx.Conj(pa2k)*pk + cmplx.Conj(pk)*pa2k - 2*cmplx.Conj(pak)*pak
	}
	fft(m, true)

	bad := make([]bool, n)
	for d := 1; d < n; d++ {
		bad[d] = math.Round(real(m[d])) > 0
	}

	for l := 1; l < n; l++ {
		ok := true
		for d := l; d < n; d += l {
			if bad[d] {
				ok = false
				break
			}
		}
		if ok {
			return l
		}
	}
	return n
}

func fft(a []complex128, invert bool) {
	n := len(a)
	shift := 64 - bits.TrailingZeros(uint(n))
	for i := range n {
		j := int(bits.Reverse64(uint64(i)) >> shift)
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}

	for length := 2; length <= n; length <<= 1 {
		ang := 2 * math.Pi / float64(length)
		if invert {
			ang = -ang
		}
		half := length / 2
		w := make([]complex128, half)
		for k := range half {
			w[k] = cmplx.Rect(1, ang*float64(k))
		}
		for i := 0; i < n; i += length {
			for k := range half {
				u := a[i+k]
				v := a[i+k+half] * w[k]
				a[i+k] = u + v
				a[i+k+half] = u - v
			}
		}
	}

	if invert {
		inv := complex(1/float64(n), 0)
		for i := range a {
			a[i] *= inv
		}
	}
}
