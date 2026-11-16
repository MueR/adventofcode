package main

import (
	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/geom"
	"github.com/MueR/adventofcode/pkg/grid"
)

func main() { aoc.Run(part1, part2) }

const (
	paper   = '@'
	removed = 'x'
	empty   = '.'
)

// part1 counts the rolls of paper a forklift can reach: fewer than four
// rolls among their eight neighbours.
func part1(ctx *aoc.Ctx, input string) any {
	return len(accessible(grid.Parse(input)))
}

// part2 keeps removing accessible rolls until none are left to remove.
func part2(ctx *aoc.Ctx, input string) any {
	g := grid.Parse(input)
	total := 0
	for {
		rolls := accessible(g)
		if len(rolls) == 0 {
			return total
		}
		for _, p := range rolls {
			g.Set(p, removed)
		}
		total += len(rolls)
		ctx.Frame(g.String()) // removed rolls show as x for one round
		for p, c := range g.All() {
			if c == removed {
				g.Set(p, empty)
			}
		}
	}
}

func accessible(g *grid.Grid[byte]) (out []geom.Point) {
	for p, c := range g.All() {
		if c != paper {
			continue
		}
		n := 0
		for _, nc := range g.Neighbors8(p) {
			if nc == paper {
				n++
			}
		}
		if n < 4 {
			out = append(out, p)
		}
	}
	return out
}
