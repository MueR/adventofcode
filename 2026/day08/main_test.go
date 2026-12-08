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

func TestLetterMatchesSimulation(t *testing.T) {
	for _, seed := range []string{"ab", "abcde", "hqrnpjkg"} {
		want := extend(seed, 20000)
		p := puzzle{seed: seed}
		for i := range len(want) {
			if !assert.Equalf(t, want[i], p.letter(i), "seed %q, index %d", seed, i) {
				return
			}
		}
	}
}
