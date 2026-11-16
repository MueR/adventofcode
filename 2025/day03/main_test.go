package main

import (
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
)

var example = `987654321111111
811111111111119
234234234234278
818181911112111`

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, 357),
		aoctest.Input(17445),
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Example(example, 3121910778619),
		aoctest.Input(173229689350551),
	)
}
