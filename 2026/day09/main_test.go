package main

import (
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var example = `...#..
......
F...F.
L..7..
......
...#..`

var exampleSmall = `F-7
|#|
L-J`

var exampleLarge = `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, 290521),
		aoctest.Example(exampleSmall, 50104),
		aoctest.Example(exampleLarge, 1853455),
		aoctest.Input(7991196083),
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Example(example, 662985),
		aoctest.Example(exampleSmall, 50104),
		aoctest.Example(exampleLarge, 2663193),
		aoctest.Input(8684207471),
	)
}

func TestDeduceExamples(t *testing.T) {
	for in, want := range map[string]string{
		example: `F-7#F7
L.....
F..JF.
L..7..
F.....
L-J#LJ
`,
		exampleLarge: `F7F-.....7
|||F..|L..
..||FJL-..
...LJF-..J
L..7#L..-7
F..JF-.F7|
|F7#L..|||
|||F...JLJ
||||..---7
LJLJL----J
`,
	} {
		b := parseBoard(in)
		b.deduce(nil)
		assert.Equal(t, want, b.String())
	}
}

func TestSolveExampleLarge(t *testing.T) {
	solved, ok := parseBoard(exampleLarge).solve()
	require.True(t, ok)
	assert.Equal(t, `F7F-7F7F-7
|||FJ||L7|
||||FJL-J|
|LJLJF---J
L--7#L---7
F--JF-7F7|
|F7#L7||||
|||F7|LJLJ
|||||L---7
LJLJL----J
`, solved.String())
}
