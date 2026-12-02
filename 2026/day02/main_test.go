package main

import (
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
)

var example = `obbvb`

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, 16),
		aoctest.Example(`vbgyor`, 30),
		aoctest.Example(`vvvvvv`, 35),
		aoctest.Input(3756), // fill in once solved
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Input(6247),
	)
}
