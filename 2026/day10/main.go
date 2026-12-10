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
	regions := parse.Sections(input)
	for i, region := range regions {
		product *= minMoves(grid.Parse(region), newViz(ctx, i, len(regions)))
	}
	return product
}

func part2(ctx *aoc.Ctx, input string) any {
	product := 1
	regions := parse.Sections(input)
	for i, region := range regions {
		product *= broadcastMoves(grid.Parse(region), newViz(ctx, i, len(regions)))
	}
	return product
}

type state [16]uint16

type broadcast struct {
	move [4][]uint16
	far  []int
	n    int
	prev map[state]state
}

func broadcastMoves(g *grid.Grid[byte], v *viz) int {
	b, start := newBroadcast(g)
	if v != nil {
		b.prev = map[state]state{}
	}
	cost, goal := b.search(start)
	v.broadcast(g, b, goal)
	return cost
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

func (b broadcast) search(start state) (int, state) {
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
				return cost, s
			}
			for d := range b.move {
				moved := b.step(s, d)
				if old, ok := dist[moved]; ok && old <= cost+1 {
					continue
				}
				dist[moved] = cost + 1
				if b.prev != nil {
					b.prev[moved] = s
				}
				push(moved, cost+1)
			}
		}
		buckets[f] = nil
	}
	return -1, start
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

func minMoves(g *grid.Grid[byte], v *viz) int {
	robots, shelters := grid.FindAll(g, '@'), grid.FindAll(g, 'S')
	cost, assign := cheapest(distances(g, robots, shelters))
	v.walk(g, robots, shelters, assign)
	return cost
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

func cheapest(dist [][]int) (int, []int) {
	robots, shelters := len(dist), len(dist[0])
	best := make([]int, 1<<shelters)
	last := make([]int, 1<<shelters)
	for m := 1; m < len(best); m++ {
		best[m] = math.MaxInt / 2
	}
	result, full := math.MaxInt, 0
	for m := range best {
		i := bits.OnesCount(uint(m))
		if i == robots && best[m] < result {
			result, full = best[m], m
		}
		if i >= robots {
			continue
		}
		for j := range shelters {
			if m&(1<<j) == 0 && best[m]+dist[i][j] < best[m|1<<j] {
				best[m|1<<j] = best[m] + dist[i][j]
				last[m|1<<j] = j
			}
		}
	}

	assign := make([]int, robots)
	for i := robots - 1; i >= 0; i-- {
		assign[i] = last[full]
		full &^= 1 << last[full]
	}
	return result, assign
}
