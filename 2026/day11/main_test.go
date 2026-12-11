package main

import (
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
)

var example = `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, 3545),
		aoctest.Input(13059428), // fill in once solved
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Example(example, 40),
		aoctest.Input(142216182003510),
	)
}
