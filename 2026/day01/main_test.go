package main

import (
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
)

var example = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, 186276),
		aoctest.Input(261880080), // fill in once solved
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Example(example, 193050),
		aoctest.Input(80366627),
	)
}
