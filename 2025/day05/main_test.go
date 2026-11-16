package main

import (
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
)

var example = `3-5
10-14
16-20
12-18

1
5
8
11
17
32`

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, 3),
		aoctest.Input(511),
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Example(example, 14),
		aoctest.Input(350939902751909),
	)
}
