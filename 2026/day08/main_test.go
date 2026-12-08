package main

import (
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
	"github.com/stretchr/testify/assert"
)

var example = `Seed: abcde
Password start: 60
Password length: 8`

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, "dceacbed"),
		aoctest.Input("pqrpnrkjpnhgkjpq"),
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Example(example, "edebcaac"),
		aoctest.Input("rhgkkrnhgkjpqrhg"),
	)
}

func extend(seed string, n int) string {
	s := []byte(seed)
	for step := 1; len(s) < n; step++ {
		for i := 2*step - 2; i >= step-1; i-- {
			s = append(s, s[i])
		}
	}
	return string(s)
}

func TestExtend(t *testing.T) {
	assert.Equal(t, "abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc", extend("abcde", 71))
}

func TestFillMatchesSimulation(t *testing.T) {
	for _, seed := range []string{"ab", "abcde", "hqrnpjkg"} {
		want := extend(seed, 20000)
		p := puzzle{seed: seed}
		for _, prefixLen := range []int{0, 1, 7, 100, 20000} {
			prefix := p.prefix(prefixLen)
			got := make([]byte, len(want))
			p.fill(got, 0, prefix)
			if !assert.Equalf(t, want, string(got), "seed %q, prefix %d", seed, prefixLen) {
				return
			}
			for _, r := range [][2]int{{0, 1}, {5, 9}, {59, 67}, {123, 4567}, {19990, 20000}} {
				got := make([]byte, r[1]-r[0])
				p.fill(got, r[0], prefix)
				assert.Equalf(t, want[r[0]:r[1]], string(got), "seed %q, prefix %d, letters %v", seed, prefixLen, r)
			}
		}
	}
}

func TestStep(t *testing.T) {
	p := puzzle{seed: "abcde"}
	for i := 5; i < 100_000; i++ {
		n, end := 1, 5+1
		for end <= i {
			n++
			end += n
		}
		if !assert.Equalf(t, n, p.step(i), "index %d", i) {
			return
		}
	}
	for _, i := range []int{1e14, 1e14 + 12345, 1 << 60} {
		n := p.step(i)
		assert.LessOrEqual(t, 5+(n-1)*n/2, i)
		assert.Greater(t, 5+n*(n+1)/2, i)
	}
}
