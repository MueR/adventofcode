package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/geom"
	"github.com/MueR/adventofcode/pkg/grid"
	"github.com/MueR/adventofcode/pkg/search"
)

const (
	ansiReset   = "\x1b[0m"
	ansiWall    = "\x1b[90m"
	ansiShelter = "\x1b[1;32m"
	ansiRobot   = "\x1b[1;33m"
	ansiSafe    = "\x1b[1;30;42m"
	ansiTrail   = "\x1b[36m"
)

type viz struct {
	ctx             *aoc.Ctx
	region, regions int
}

func newViz(ctx *aoc.Ctx, region, regions int) *viz {
	if !ctx.Visualizing() {
		return nil
	}
	return &viz{ctx: ctx, region: region + 1, regions: regions}
}

func (v *viz) walk(g *grid.Grid[byte], robots, shelters []geom.Point, assign []int) {
	if v == nil {
		return
	}
	pos := slices.Clone(robots)
	trail := map[geom.Point]bool{}
	total, moves := 0, 0
	routes := make([][]geom.Point, len(robots))
	for i, r := range robots {
		routes[i] = search.BFS(r, paths(g), nil).Path(shelters[assign[i]])
		total += len(routes[i]) - 1
	}
	v.frame(g, pos, trail, 0, total)
	for i, route := range routes {
		for _, p := range route[1:] {
			trail[pos[i]] = true
			pos[i] = p
			moves++
			v.frame(g, pos, trail, moves, total)
		}
	}
}

func (v *viz) broadcast(g *grid.Grid[byte], b broadcast, goal state) {
	if v == nil {
		return
	}
	states := []state{goal}
	for s, ok := b.prev[goal]; ok; s, ok = b.prev[s] {
		states = append(states, s)
	}
	slices.Reverse(states)

	trail := map[geom.Point]bool{}
	var pos []geom.Point
	for i, s := range states {
		for _, p := range pos {
			trail[p] = true
		}
		pos = pos[:0]
		for _, c := range s[:b.n] {
			pos = append(pos, geom.P(int(c)%g.W, int(c)/g.W))
		}
		v.frame(g, pos, trail, i, len(states)-1)
	}
}

func (v *viz) frame(g *grid.Grid[byte], robots []geom.Point, trail map[geom.Point]bool, moves, total int) {
	v.ctx.FrameFunc(func() string {
		var sb strings.Builder
		fmt.Fprintf(&sb, "region %d/%d  moves %d/%d\n", v.region, v.regions, moves, total)
		for y := range g.H {
			for x := range g.W {
				p := geom.P(x, y)
				c := g.Get(p)
				ch, style := '.', ""
				switch {
				case slices.Contains(robots, p) && c == 'S':
					ch, style = '@', ansiSafe
				case slices.Contains(robots, p):
					ch, style = '@', ansiRobot
				case c == '#':
					ch, style = '#', ansiWall
				case c == 'S':
					ch, style = 'S', ansiShelter
				case trail[p]:
					style = ansiTrail
				}
				sb.WriteString(style)
				sb.WriteRune(ch)
				if style != "" {
					sb.WriteString(ansiReset)
				}
			}
			sb.WriteByte('\n')
		}
		return sb.String()
	})
}
