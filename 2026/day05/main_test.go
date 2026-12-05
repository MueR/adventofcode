package main

import (
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
)

var example = `[9] [*9] [/2] [1->9] [oct] [bksp]`

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, 4268),
		aoctest.Input(22560), // fill in once solved
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Example(example, 35332647),
		aoctest.Input(nil),
	)
}
