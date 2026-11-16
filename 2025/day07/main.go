package main

import (
	"bytes"
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

// part1 counts how often a beam is split.
func part1(ctx *aoc.Ctx, input string) any {
	splits, _ := simulate(ctx, input)
	return splits
}

// part2 counts the timelines: every split doubles the paths through it.
func part2(ctx *aoc.Ctx, input string) any {
	_, timelines := simulate(ctx, input)
	return timelines
}

// simulate sends the beam down from S, tracking how many paths reach each
// column. Every ^ with paths arriving on it splits them left and right.
func simulate(ctx *aoc.Ctx, input string) (splits, timelines int) {
	rows := parse.Lines(input)
	paths := make([]int, len(rows[0]))
	paths[strings.IndexByte(rows[0], 'S')] = 1

	// trail is the manifold with the beams drawn in so far, for visualization.
	trail := make([][]byte, len(rows))
	for y, row := range rows {
		trail[y] = []byte(row)
	}

	for y := 1; y < len(rows); y++ {
		row := rows[y]
		for x := range paths {
			if row[x] != '^' || paths[x] == 0 {
				continue
			}
			splits++
			paths[x-1] += paths[x]
			paths[x+1] += paths[x]
			paths[x] = 0
		}
		for x, n := range paths {
			if n > 0 && trail[y][x] == '.' {
				trail[y][x] = '|'
			}
		}
		ctx.FrameFunc(func() string { return string(bytes.Join(trail, []byte("\n"))) })
	}
	for _, n := range paths {
		timelines += n
	}
	return splits, timelines
}
