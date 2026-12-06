package main

import (
	"fmt"
	"iter"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/geom"
	"github.com/MueR/adventofcode/pkg/search"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	return middle(ctx, parseWires(input))
}

type anchor struct {
	id  int
	pos geom.Point
}

func part2(ctx *aoc.Ctx, input string) any {
	anchors := [3]anchor{{1, geom.P(47, 30)}, {2, geom.P(29, 59)}, {3, geom.P(56, 35)}}
	target := 2026
	if ctx.Example() {
		anchors = [3]anchor{{1, geom.P(11, 20)}, {2, geom.P(10, 22)}, {3, geom.P(12, 20)}}
		target = 7
	}
	lay := layout(parseWires(input))
	t := fit(lay.pos, anchors)
	answer := t.world(lay.pos[target])
	if ctx.Visualizing() {
		animateLayout(ctx, lay, t, anchors, target, answer)
	}
	return answer
}

type wires struct {
	nb    [][4]int32 // up to 4 neighbours per light
	deg   []uint8    // wires per light; 0 means no such light
	count int        // lights with at least one wire
}

func parseWires(input string) *wires {
	w := &wires{}
	head, num, inNum, first := 0, 0, false, true
	for i := 0; i <= len(input); i++ {
		c := byte('\n')
		if i < len(input) {
			c = input[i]
		}
		if c >= '0' && c <= '9' {
			num, inNum = num*10+int(c-'0'), true
			continue
		}
		if inNum {
			if first {
				head, first = num, false
			} else {
				w.add(head, num)
				w.add(num, head)
			}
			num, inNum = 0, false
		}
		if c == '\n' {
			first = true
		}
	}
	return w
}

func (w *wires) add(a, b int) {
	if a >= len(w.nb) {
		n := max(a+1, 2*len(w.nb), 1024)
		w.nb = append(w.nb, make([][4]int32, n-len(w.nb))...)
		w.deg = append(w.deg, make([]uint8, n-len(w.deg))...)
	}
	d := w.deg[a]
	for _, o := range w.nb[a][:d] {
		if int(o) == b {
			return
		}
	}
	if d == 4 {
		panic(fmt.Sprintf("light %d has more than 4 wires", a))
	}
	if d == 0 {
		w.count++
	}
	w.nb[a][d] = int32(b)
	w.deg[a]++
}

// lights yields every light ID with its number of wires.
func (w *wires) lights() iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for id, d := range w.deg {
			if d > 0 && !yield(id, int(d)) {
				return
			}
		}
	}
}

func neighbours(w *wires) func(int) iter.Seq[int] {
	return func(id int) iter.Seq[int] {
		return func(yield func(int) bool) {
			if id >= len(w.deg) {
				return
			}
			for _, o := range w.nb[id][:w.deg[id]] {
				if !yield(int(o)) {
					return
				}
			}
		}
	}
}

func middle(ctx *aoc.Ctx, adj *wires) int {
	lay := layout(adj)
	if lay.w%2 == 0 || lay.h%2 == 0 {
		panic(fmt.Sprintf("a %dx%d grid has no single middle light", lay.w, lay.h))
	}
	mid := geom.P((lay.w-1)/2, (lay.h-1)/2)
	centre := 0
	for id, p := range lay.pos {
		if p == mid {
			centre = id
			break
		}
	}
	if ctx.Visualizing() {
		var border []int
		for id, deg := range adj.lights() {
			if deg < 4 {
				border = append(border, id)
			}
		}
		animateFlood(ctx, lay, search.BFSMulti(border, neighbours(adj), nil).Dist, centre)
	}
	return centre
}

type gridLayout struct {
	pos     map[int]geom.Point // light ID
	w, h    int                // lights per row, lights per column
	corners [2]int             // corner A at (0,0), corner B at (w-1,0)
	dist    [2]map[int]int     // wire distance from corner A and from corner B
}

func layout(adj *wires) gridLayout {
	var corners []int
	for id, deg := range adj.lights() {
		if deg == 2 {
			corners = append(corners, id)
		}
	}
	if len(corners) != 4 {
		panic(fmt.Sprintf("expected 4 corners, found %d", len(corners)))
	}
	lay := gridLayout{pos: make(map[int]geom.Point, adj.count)}
	lay.corners[0] = corners[0]
	lay.dist[0] = search.BFS(corners[0], neighbours(adj), nil).Dist
	// the nearest other corner shares a side with A; the opposite one is always farther
	lay.corners[1] = corners[1]
	for _, c := range corners[2:] {
		if lay.dist[0][c] < lay.dist[0][lay.corners[1]] {
			lay.corners[1] = c
		}
	}
	n := lay.dist[0][lay.corners[1]]
	lay.w = n + 1
	lay.h = adj.count / lay.w
	if lay.w*lay.h != adj.count {
		panic(fmt.Sprintf("%d lights don't fill a %d-wide grid", adj.count, lay.w))
	}
	lay.dist[1] = search.BFS(lay.corners[1], neighbours(adj), nil).Dist
	for id, dA := range lay.dist[0] {
		dB := lay.dist[1][id]
		lay.pos[id] = geom.P((dA-dB+n)/2, (dA+dB-n)/2)
	}
	return lay
}

type transform struct {
	origin, g0       geom.Point
	u, v, bigU, bigV geom.Point
	det              int
}

func fit(pos map[int]geom.Point, anchors [3]anchor) transform {
	g0 := pos[anchors[0].id]
	t := transform{
		origin: anchors[0].pos,
		g0:     g0,
		u:      pos[anchors[1].id].Sub(g0),
		v:      pos[anchors[2].id].Sub(g0),
		bigU:   anchors[1].pos.Sub(anchors[0].pos),
		bigV:   anchors[2].pos.Sub(anchors[0].pos),
	}
	t.det = t.u.X*t.v.Y - t.u.Y*t.v.X
	if t.det == 0 {
		panic("anchor lights are collinear on the grid")
	}
	return t
}

func (t transform) linear(w geom.Point) geom.Point {
	a := t.v.Y*w.X - t.v.X*w.Y
	b := -t.u.Y*w.X + t.u.X*w.Y
	return t.bigU.Scale(a).Add(t.bigV.Scale(b))
}

func (t transform) world(g geom.Point) string {
	num := t.origin.Scale(t.det).Add(t.linear(g.Sub(t.g0)))
	return ratio(num.X, t.det) + "," + ratio(num.Y, t.det)
}

func ratio(num, den int) string {
	if den < 0 {
		num, den = -num, -den
	}
	if num%den == 0 {
		return fmt.Sprint(num / den)
	}
	return fmt.Sprintf("%d/%d", num, den)
}
