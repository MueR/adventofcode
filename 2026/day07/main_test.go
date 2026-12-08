package main

import (
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
	"github.com/stretchr/testify/assert"
)

var example = `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, "10185,13797"),
		aoctest.Input("14174,16656"),
	)
}

// Q is needed to place P and P to place Q, so the locations must be solved together.
var example2 = `X is between P and Q
P is between A and Q
Q is +6,+2 from P
A is at 0,0`

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Example(example2, "9,3"),
		aoctest.Input("11427,19352"),
	)
}

func TestLocate(t *testing.T) {
	s := solve(example)
	assert.Equal(t, "10623,13546", s.locate("B"))
	assert.Equal(t, "10501,13717", s.locate("D"))
	assert.Equal(t, "10410,13777", s.locate("C"))
	assert.Panics(t, func() { s.locate("G") }, "H is never described")
	assert.Panics(t, func() { s.locate("NOPE") }, "never mentioned")

	backwards := solve("B is +2,+2 from A\nB is between A and C\nC is at 5,5")
	assert.Equal(t, "1,1", backwards.locate("A"))
	assert.Equal(t, "3,3", backwards.locate("B"))

	assert.Equal(t, "1/2,0", solve("A is at 0,0\nB is at 1,0\nC is between A and B").locate("C"))

	assert.Panics(t, func() { solve("A is at 1,1\nA is +1,+0 from B\nB is at 1,1") }, "contradiction")
	assert.NotPanics(t, func() { solve("A is at 1,1\nA is +0,+0 from B\nB is at 1,1") }, "agreeing descriptions")
}
