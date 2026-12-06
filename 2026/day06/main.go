package main

import (
	"fmt"
	"iter"
	"maps"
	"math"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/geom"
	"github.com/MueR/adventofcode/pkg/parse"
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

func parseWires(input string) map[int]map[int]bool {
	adj := map[int]map[int]bool{}
	link := func(a, b int) {
		if adj[a] == nil {
			adj[a] = map[int]bool{}
		}
		adj[a][b] = true
	}
	for _, line := range parse.Lines(input) {
		ids := parse.UInts(line)
		if len(ids) == 0 {
			continue
		}
		for _, o := range ids[1:] {
			link(ids[0], o)
			link(o, ids[0])
		}
	}
	return adj
}

func neighbours(adj map[int]map[int]bool) func(int) iter.Seq[int] {
	return func(id int) iter.Seq[int] { return maps.Keys(adj[id]) }
}

func middle(ctx *aoc.Ctx, adj map[int]map[int]bool) int {
	var border []int
	for id, nb := range adj {
		if len(nb) < 4 {
			border = append(border, id)
		}
	}
	flood := search.BFSMulti(border, neighbours(adj), nil)
	centre := flood.Order[len(flood.Order)-1]
	if ctx.Visualizing() {
		animateFlood(ctx, layout(adj), flood.Dist, centre)
	}
	return centre
}

type gridLayout struct {
	pos     map[int]geom.Point // light ID
	side    int                // lights per row
	corners [2]int             // corner A at (0,0), corner B at (side-1,0)
	dist    [2]map[int]int     // wire distance from corner A and from corner B
}

func layout(adj map[int]map[int]bool) gridLayout {
	side := int(math.Round(math.Sqrt(float64(len(adj)))))
	if side*side != len(adj) {
		panic(fmt.Sprintf("%d lights is not a square grid", len(adj)))
	}
	n := side - 1
	var corners []int
	for id, nb := range adj {
		if len(nb) == 2 {
			corners = append(corners, id)
		}
	}
	if len(corners) != 4 {
		panic(fmt.Sprintf("expected 4 corners, found %d", len(corners)))
	}
	lay := gridLayout{pos: make(map[int]geom.Point, len(adj)), side: side}
	lay.corners[0] = corners[0]
	lay.dist[0] = search.BFS(corners[0], neighbours(adj), nil).Dist
	for _, c := range corners[1:] {
		if lay.dist[0][c] == n {
			lay.corners[1] = c
			lay.dist[1] = search.BFS(c, neighbours(adj), nil).Dist
			break
		}
	}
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
