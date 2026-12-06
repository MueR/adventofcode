package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/MueR/adventofcode/aoc/aoctest"
	"github.com/MueR/adventofcode/pkg/geom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func rectangle(w, h int) (string, map[geom.Point]int) {
	ids := rand.New(rand.NewPCG(1, 2)).Perm(w * h)
	at := map[geom.Point]int{}
	for y := range h {
		for x := range w {
			at[geom.P(x, y)] = ids[y*w+x] + 1
		}
	}
	var b strings.Builder
	for p, id := range at {
		var nb []string
		for _, q := range []geom.Point{p.Add(geom.P(1, 0)), p.Add(geom.P(0, 1))} {
			if o, ok := at[q]; ok {
				nb = append(nb, strconv.Itoa(o))
			}
		}
		if len(nb) > 0 {
			fmt.Fprintf(&b, "%d-%s\n", id, strings.Join(nb, ","))
		}
	}
	return b.String(), at
}

func TestRectangle(t *testing.T) {
	input, at := rectangle(9, 5)

	lay := layout(parseWires(input))
	assert.ElementsMatch(t, []int{9, 5}, []int{lay.w, lay.h}, "either orientation")
	assert.Equal(t, lay.w*lay.h, len(lay.pos))

	for range 20 { // map order differs per call; the answer must not
		require.Equal(t, at[geom.P(4, 2)], part1(nil, input))
	}

	even, _ := rectangle(4, 5)
	assert.Panics(t, func() { part1(nil, even) }, "4×5 has no single middle light")
}

func TestParseWires(t *testing.T) {
	w := parseWires("10-2000,3\n3-10\n\n2000-10")

	assert.Equal(t, 3, w.count)
	got := map[int]int{}
	for id, deg := range w.lights() {
		got[id] = deg
	}
	assert.Equal(t, map[int]int{3: 1, 10: 2, 2000: 1}, got)
	assert.ElementsMatch(t, []int{2000, 3}, slices.Collect(neighbours(w)(10)))
	assert.Empty(t, slices.Collect(neighbours(w)(99999)), "unknown light")

	assert.Panics(t, func() { parseWires("1-2,3,4,5,6") }, "a grid light has at most 4 wires")
}
