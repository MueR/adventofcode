package main

import (
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
)

var example = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, 6),
		aoctest.Input(1347),
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Example(example, "12,22"),
		aoctest.Input("33,41"),
	)
}
