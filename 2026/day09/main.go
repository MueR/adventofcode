package main

import (
	"math/bits"
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	b := parseBoard(input)
	b.animate(ctx)
	b.deduce(nil)
	b.viz.flush(b)
	return b.printTime()
}

func part2(ctx *aoc.Ctx, input string) any {
	b := parseBoard(input)
	b.animate(ctx)
	solved, ok := b.solve()
	if !ok {
		ctx.Logf("no single loop found")
		return 0
	}
	solved.viz.flush(solved)
	return solved.printTime()
}

// Connection directions, as bits.
const (
	up = 1 << iota
	right
	down
	left
)

var dirs = [...]int{up, right, down, left}

type shape struct {
	char  byte
	conns int
	cost  int
}

var shapes = [...]shape{
	{'|', up | down, 2},
	{'-', left | right, 3},
	{'F', down | right, 5},
	{'7', down | left, 7},
	{'L', up | right, 11},
	{'J', up | left, 13},
}

const allShapes = 1<<len(shapes) - 1

var connMask = func() (m [left + 1]uint8) {
	for k, s := range shapes {
		for _, d := range dirs {
			if s.conns&d != 0 {
				m[d] |= 1 << k
			}
		}
	}
	return m
}()

type board struct {
	w, h   int
	wall   []bool
	cand   []uint8
	traces int
	viz    *viz // nil unless the run is animated
}

func parseBoard(input string) *board {
	lines := parse.Lines(input)
	w, h := len(lines[0]), len(lines)
	b := &board{w: w, h: h, wall: make([]bool, w*h), cand: make([]uint8, w*h)}
	for y, line := range lines {
		for x := range w {
			i := y*w + x
			switch c := line[x]; c {
			case '#':
				b.wall[i] = true
				continue
			case '.':
				b.cand[i] = allShapes
			default:
				for k, s := range shapes {
					if s.char == c {
						b.cand[i] = 1 << k
					}
				}
			}
			b.traces++
		}
	}
	return b
}

func (b *board) clone() *board {
	c := *b
	c.cand = append([]uint8(nil), b.cand...)
	return &c
}

func (b *board) neighbor(i, d int) int {
	x, y := i%b.w, i/b.w
	switch d {
	case up:
		y--
	case down:
		y++
	case left:
		x--
	case right:
		x++
	}
	if x < 0 || y < 0 || x >= b.w || y >= b.h {
		return -1
	}
	return y*b.w + x
}

func opposite(d int) int { return (d<<2 | d>>2) & 0xf }

func (b *board) edgeOptions(i, d int) (canOn, canOff bool) {
	if i < 0 || b.wall[i] {
		return false, true
	}
	return b.cand[i]&connMask[d] != 0, b.cand[i]&^connMask[d] != 0
}

func (b *board) deduce(start []int) bool {
	queued := make([]bool, len(b.cand))
	queue := make([]int, 0, len(b.cand))
	if start == nil {
		for i := range b.cand {
			if !b.wall[i] {
				queue = append(queue, i)
				queued[i] = true
			}
		}
	}
	for _, i := range start {
		if !queued[i] {
			queue = append(queue, i)
			queued[i] = true
		}
	}
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		queued[i] = false

		next := b.cand[i]
		for _, d := range dirs {
			on, off := b.edgeOptions(b.neighbor(i, d), opposite(d))
			if !on {
				next &^= connMask[d]
			}
			if !off {
				next &= connMask[d]
			}
		}
		if next == b.cand[i] {
			continue
		}
		if next == 0 {
			return false
		}
		b.cand[i] = next
		b.viz.touch(b, i)
		for _, d := range dirs {
			if n := b.neighbor(i, d); n >= 0 && !b.wall[n] && !queued[n] {
				queue = append(queue, n)
				queued[n] = true
			}
		}
	}
	return true
}

func (b *board) connected(i, d int) bool { return b.cand[i]&^connMask[d] == 0 }

func (b *board) preventLoops() (changed []int, ok bool) {
	parent := make([]int, len(b.cand))
	size := make([]int, len(b.cand))
	for i := range parent {
		parent[i], size[i] = i, 1
	}
	find := func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	for i := range b.cand {
		if b.wall[i] {
			continue
		}
		for _, d := range [...]int{right, down} {
			n := b.neighbor(i, d)
			if n < 0 || b.wall[n] || !b.connected(i, d) {
				continue
			}
			ri, rn := find(i), find(n)
			if ri == rn {
				// A closed loop: only fine if it is the whole board.
				return nil, size[ri] == b.traces
			}
			if size[ri] < size[rn] {
				ri, rn = rn, ri
			}
			parent[rn] = ri
			size[ri] += size[rn]
		}
	}
	for i := range b.cand {
		if b.wall[i] {
			continue
		}
		for _, d := range [...]int{right, down} {
			n := b.neighbor(i, d)
			if n < 0 || b.wall[n] || b.connected(i, d) || b.cand[i]&connMask[d] == 0 {
				continue
			}
			if r := find(i); r == find(n) && size[r] < b.traces {
				b.cand[i] &^= connMask[d]
				b.cand[n] &^= connMask[opposite(d)]
				if b.cand[i] == 0 || b.cand[n] == 0 {
					return nil, false
				}
				changed = append(changed, i, n)
				b.viz.touch(b, i)
				b.viz.touch(b, n)
			}
		}
	}
	return changed, true
}

func (b *board) propagate(start []int) bool {
	for {
		if !b.deduce(start) {
			return false
		}
		changed, ok := b.preventLoops()
		if !ok {
			return false
		}
		if len(changed) == 0 {
			return true
		}
		start = changed
	}
}

func (b *board) solve() (*board, bool) {
	b = b.clone()
	if !b.propagate(nil) {
		return nil, false
	}
	return b.search()
}

func (b *board) search() (*board, bool) {
	best, bestN := -1, len(shapes)+1
	for i, c := range b.cand {
		if n := bits.OnesCount8(c); !b.wall[i] && n > 1 && n < bestN {
			best, bestN = i, n
		}
	}
	if best < 0 {
		return b, true
	}
	for k := range shapes {
		if b.cand[best]&(1<<k) == 0 {
			continue
		}
		next := b.clone()
		next.cand[best] = 1 << k
		next.viz.guess(next, best, false)
		if !next.propagate(neighborsOf(next, best)) {
			next.viz.guess(next, best, true)
			continue
		}
		if s, ok := next.search(); ok {
			return s, true
		}
	}
	return nil, false
}

func neighborsOf(b *board, i int) []int {
	out := []int{i}
	for _, d := range dirs {
		if n := b.neighbor(i, d); n >= 0 && !b.wall[n] {
			out = append(out, n)
		}
	}
	return out
}

func (b *board) known(i int) int {
	c := b.cand[i]
	if b.wall[i] || bits.OnesCount8(c) != 1 {
		return -1
	}
	return bits.TrailingZeros8(c)
}

func (b *board) printTime() int {
	total := 0
	for i := range b.cand {
		if k := b.known(i); k >= 0 {
			total += shapes[k].cost * (1 + i/b.w + 1000*(i%b.w))
		}
	}
	return total
}

func (b *board) String() string {
	var sb strings.Builder
	for i := range b.cand {
		switch k := b.known(i); {
		case b.wall[i]:
			sb.WriteByte('#')
		case k >= 0:
			sb.WriteByte(shapes[k].char)
		default:
			sb.WriteByte('.')
		}
		if i%b.w == b.w-1 {
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}
