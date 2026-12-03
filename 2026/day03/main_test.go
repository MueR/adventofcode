package main

import (
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
)

var example = `#...#
.....
.....
.....
#...#`
var example2 = `#..#
.##.
.##.
#..#`

var example3 = `#####
#####
#####
#####
#####`

var example4 = `#######
#######
#######
#######
#######
#######
#######`

var example5 = `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, 1),
		aoctest.Example(example2, 2),
		aoctest.Example(example3, 30),
		aoctest.Input(312), // fill in once solved
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Example(example4, 196),
		aoctest.Example(example5, 6),
		aoctest.Input(1417),
	)
}
