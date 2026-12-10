package main

import (
	"iter"
	"math"
	"math/bits"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/geom"
	"github.com/MueR/adventofcode/pkg/grid"
	"github.com/MueR/adventofcode/pkg/parse"
	"github.com/MueR/adventofcode/pkg/search"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	product := 1
	for _, region := range parse.Sections(input) {
		product *= minMoves(grid.Parse(region))
	}
	return product
}

func part2(ctx *aoc.Ctx, input string) any {
	product := 1
	for _, region := range parse.Sections(input) {
		product *= broadcastMoves(grid.Parse(region))
	}
	return product
}

type state [16]uint16

type broadcast struct {
	move [4][]uint16
	far  []int
	n    int
}

func broadcastMoves(g *grid.Grid[byte]) int {
	b, start := newBroadcast(g)
	return b.search(start)
}

func newBroadcast(g *grid.Grid[byte]) (broadcast, state) {
	index := func(p geom.Point) uint16 { return uint16(p.Y*g.W + p.X) }
	b := broadcast{far: make([]int, len(g.Cells))}

	for d, dir := range geom.Cardinals {
		b.move[d] = make([]uint16, len(g.Cells))
		for p, c := range g.All() {
			b.move[d][index(p)] = index(p)
			if q := p.Step(dir); c != '#' && g.Get(q) != '#' {
				b.move[d][index(p)] = index(q)
			}
		}
	}
	for p, d := range search.BFSMulti(grid.FindAll(g, 'S'), paths(g), nil).Dist {
		b.far[index(p)] = d
	}

	var start state
	for i, r := range grid.FindAll(g, '@') {
		start[i] = index(r)
		b.n++
	}
	return b, start
}

func (b broadcast) heuristic(s state) int {
	m := 0
	for _, c := range s[:b.n] {
		m = max(m, b.far[c])
	}
	return m
}

func (b broadcast) step(s state, d int) state {
	for i := range b.n {
		s[i] = b.move[d][s[i]]
	}
	return s
}

func (b broadcast) search(start state) int {
	dist := map[state]int{start: 0}
	var buckets [][]state
	push := func(s state, cost int) {
		f := cost + b.heuristic(s)
		for len(buckets) <= f {
			buckets = append(buckets, nil)
		}
		buckets[f] = append(buckets[f], s)
	}
	push(start, 0)
	for f := 0; f < len(buckets); f++ {
		for k := 0; k < len(buckets[f]); k++ {
			s := buckets[f][k]
			hs := b.heuristic(s)
			cost := f - hs
			if dist[s] < cost {
				continue
			}
			if hs == 0 {
				return cost
			}
			for d := range b.move {
				moved := b.step(s, d)
				if old, ok := dist[moved]; ok && old <= cost+1 {
					continue
				}
				dist[moved] = cost + 1
				push(moved, cost+1)
			}
		}
		buckets[f] = nil
	}
	return -1
}

func paths(g *grid.Grid[byte]) func(geom.Point) iter.Seq[geom.Point] {
	return func(p geom.Point) iter.Seq[geom.Point] {
		return func(yield func(geom.Point) bool) {
			for n, c := range g.Neighbors4(p) {
				if c != '#' && !yield(n) {
					return
				}
			}
		}
	}
}

func minMoves(g *grid.Grid[byte]) int {
	return cheapest(distances(g, grid.FindAll(g, '@'), grid.FindAll(g, 'S')))
}

func distances(g *grid.Grid[byte], robots, shelters []geom.Point) [][]int {
	dist := make([][]int, len(robots))
	for i, r := range robots {
		d := search.BFS(r, paths(g), nil).Dist
		dist[i] = make([]int, len(shelters))
		for j, s := range shelters {
			if v, ok := d[s]; ok {
				dist[i][j] = v
			} else {
				dist[i][j] = math.MaxInt / 2
			}
		}
	}
	return dist
}

func cheapest(dist [][]int) int {
	robots, shelters := len(dist), len(dist[0])
	best := make([]int, 1<<shelters)
	for m := 1; m < len(best); m++ {
		best[m] = math.MaxInt / 2
	}
	result := math.MaxInt
	for m := range best {
		i := bits.OnesCount(uint(m))
		if i == robots {
			result = min(result, best[m])
		}
		if i >= robots {
			continue
		}
		for j := range shelters {
			if m&(1<<j) == 0 {
				best[m|1<<j] = min(best[m|1<<j], best[m]+dist[i][j])
			}
		}
	}
	return result
}
