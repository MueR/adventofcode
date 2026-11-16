package main

import (
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
)

var example = `123 328  51 64 
 45 64  387 23 
  6 98  215 314
*   +   *   +  `

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, 4277556),
		aoctest.Input(5595593539811),
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Example(example, 3263827),
		aoctest.Input(10153315705125),
	)
}

func TestColumnWithGap(t *testing.T) {
	// The middle number is shorter, so the middle column reads "4 1": that is 41.
	// Columns right to left: 4, 41, 623.
	aoctest.Run(t, part2, aoctest.Example("64 \n2  \n314\n+  ", 4+41+623))
}
