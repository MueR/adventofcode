package main

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/geom"
)

var (
	caption  = lipgloss.NewStyle().Foreground(lipgloss.Color("#8a8f98"))
	heading  = lipgloss.NewStyle().Foreground(lipgloss.Color("#e8eaed")).Bold(true)
	unlit    = lipgloss.NewStyle().Foreground(lipgloss.Color("#2f3542"))
	frontier = lipgloss.NewStyle().Foreground(lipgloss.Color("#ffffff")).Bold(true)
	gold     = lipgloss.NewStyle().Foreground(lipgloss.Color("#ffd166")).Bold(true)
	teal     = lipgloss.NewStyle().Foreground(lipgloss.Color("#06d6a0")).Bold(true)
	placed   = lipgloss.NewStyle().Foreground(lipgloss.Color("#3d5a80"))
	gridBox  = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#9aa0a6")).
			Padding(0, 1)
)

const (
	classUnlit = iota
	classFrontier
	classGold
	classTeal
	classPlaced
	classLit
)

var baseStyles = []lipgloss.Style{unlit, frontier, gold, teal, placed}

func gradient(n int) []lipgloss.Style {
	from, to := [3]float64{0x1d, 0x3b, 0x8f}, [3]float64{0xff, 0x9f, 0x1c}
	styles := make([]lipgloss.Style, n)
	for i := range n {
		f := 0.0
		if n > 1 {
			f = float64(i) / float64(n-1)
		}
		var c [3]int
		for k := range c {
			c[k] = int(from[k] + (to[k]-from[k])*f)
		}
		styles[i] = lipgloss.NewStyle().Foreground(lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2])))
	}
	return styles
}

func drawGrid(w, h int, at map[int]geom.Point, look func(id int) (rune, int), styles []lipgloss.Style) string {
	glyph := make([][]rune, h)
	class := make([][]int, h)
	for r := range h {
		glyph[r] = []rune(strings.Repeat(" ", w))
		class[r] = make([]int, w)
	}
	for id, p := range at {
		glyph[p.Y][p.X], class[p.Y][p.X] = look(id)
	}
	lines := make([]string, h)
	for r := range h {
		var b strings.Builder
		for c := 0; c < w; {
			var run strings.Builder
			end := c
			for ; end < w && class[r][end] == class[r][c]; end++ {
				if end > c {
					run.WriteByte(' ')
				}
				run.WriteRune(glyph[r][end])
			}
			b.WriteString(styles[class[r][c]].Render(run.String()))
			if end < w {
				b.WriteByte(' ')
			}
			c = end
		}
		lines[r] = b.String()
	}
	return gridBox.Render(strings.Join(lines, "\n"))
}

type wave struct {
	title    string
	dist     map[int]int // final distances of the whole search
	depth    int         // lights up to this distance are lit
	maxDepth int         // largest distance in dist
	mark     int         // light drawn as a gold ◆, 0 for none (IDs start at 1)
	status   string      // extra line under the grid
}

func renderWave(lay gridLayout, w wave) string {
	styles := append(append([]lipgloss.Style{}, baseStyles...), gradient(w.maxDepth+1)...)
	lit := 0
	look := func(id int) (rune, int) {
		d := w.dist[id]
		switch {
		case id == w.mark:
			return '◆', classGold
		case d > w.depth:
			return '·', classUnlit
		case d == w.depth:
			return '●', classFrontier
		}
		return '●', classLit + d
	}
	for _, d := range w.dist {
		if d <= w.depth {
			lit++
		}
	}
	parts := []string{
		heading.Render(w.title),
		caption.Render(fmt.Sprintf("distance %d/%d · %d/%d lights reached", w.depth, w.maxDepth, lit, len(w.dist))),
		drawGrid(lay.w, lay.h, lay.pos, look, styles),
	}
	if w.status != "" {
		parts = append(parts, w.status)
	}
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func animateFlood(ctx *aoc.Ctx, lay gridLayout, dist map[int]int, centre int) {
	maxDepth := dist[centre]
	for d := 0; d <= maxDepth; d++ {
		ctx.FrameFunc(func() string {
			return renderWave(lay, wave{
				title: "BORDER FLOOD", dist: dist, depth: d, maxDepth: maxDepth,
			})
		})
	}
	ctx.FrameFunc(func() string {
		return renderWave(lay, wave{
			title: "BORDER FLOOD", dist: dist, depth: maxDepth, maxDepth: maxDepth, mark: centre,
			status: gold.Render(fmt.Sprintf("◆ centre: light %d", centre)),
		})
	})
}

func animateLayout(ctx *aoc.Ctx, lay gridLayout, t transform, anchors [3]anchor, target int, answer string) {
	maxDepth := lay.w - 1 + lay.h - 1
	for i, name := range []string{"A", "B"} {
		title := fmt.Sprintf("SWEEP FROM CORNER %s (light %d)", name, lay.corners[i])
		status := caption.Render("distance from A = column + row")
		if i == 1 {
			status = caption.Render("distance from B = (n − column) + row")
		}
		for d := 0; d <= maxDepth; d++ {
			ctx.FrameFunc(func() string {
				return renderWave(lay, wave{
					title: title, dist: lay.dist[i], depth: d, maxDepth: maxDepth,
					mark: lay.corners[i], status: status,
				})
			})
		}
	}
	ctx.FrameFunc(func() string { return renderPlaced(lay, t, anchors, target, answer) })
}

func (t transform) orientation() (ex, ey geom.Point, ok bool) {
	unit := func(p geom.Point) (geom.Point, bool) {
		s := sign(t.det)
		u := geom.P(sign(p.X)*s, sign(p.Y)*s)
		return u, (u.X == 0) != (u.Y == 0)
	}
	mx, my := t.linear(geom.P(1, 0)), t.linear(geom.P(0, 1))
	ex, okX := unit(mx)
	ey, okY := unit(my)
	ok = okX && okY && ex.X*ey.X+ex.Y*ey.Y == 0 &&
		max(abs(mx.X), abs(mx.Y)) == max(abs(my.X), abs(my.Y))
	return ex, ey, ok
}

func (t transform) spacing() string {
	m := t.linear(geom.P(1, 0))
	return ratio(max(abs(m.X), abs(m.Y)), abs(t.det))
}

func axisName(p geom.Point) string {
	switch p {
	case geom.P(1, 0):
		return "+x"
	case geom.P(-1, 0):
		return "−x"
	case geom.P(0, 1):
		return "+y"
	}
	return "−y"
}

func renderPlaced(lay gridLayout, t transform, anchors [3]anchor, target int, answer string) string {
	ex, ey, ok := t.orientation()
	if !ok {
		return heading.Render("PLACED") + "\n" +
			caption.Render("the anchors don't describe a rotation or flip; no world view") + "\n" +
			gold.Render(fmt.Sprintf("★ light %d at %s", target, answer))
	}
	screen := make(map[int]geom.Point, len(lay.pos))
	minX, minY, maxX, maxY := 0, 0, 0, 0
	for id, g := range lay.pos {
		p := ex.Scale(g.X).Add(ey.Scale(g.Y))
		screen[id] = p
		minX, minY = min(minX, p.X), min(minY, p.Y)
		maxX, maxY = max(maxX, p.X), max(maxY, p.Y)
	}
	w, h := maxX-minX+1, maxY-minY+1
	var topLeft, bottomRight int
	for id, p := range screen {
		p = p.Sub(geom.P(minX, minY))
		screen[id] = p
		switch p {
		case geom.P(0, 0):
			topLeft = id
		case geom.P(w-1, h-1):
			bottomRight = id
		}
	}

	isAnchor := map[int]bool{}
	for _, a := range anchors {
		isAnchor[a.id] = true
	}
	look := func(id int) (rune, int) {
		switch {
		case id == target:
			return '★', classGold
		case isAnchor[id] && id < 10:
			return rune('0' + id), classTeal
		case isAnchor[id]:
			return '◇', classTeal
		}
		return '●', classPlaced
	}

	mirrored := ""
	if ex.X*ey.Y-ex.Y*ey.X < 0 {
		mirrored = " (mirrored)"
	}
	var pins []string
	for _, a := range anchors {
		pins = append(pins, fmt.Sprintf("%d at %d,%d", a.id, a.pos.X, a.pos.Y))
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		heading.Render("PLACED IN THE WORLD"),
		caption.Render(fmt.Sprintf("columns run %s, rows run %s%s · spacing %s",
			axisName(ex), axisName(ey), mirrored, t.spacing())),
		drawGrid(w, h, screen, look, baseStyles),
		caption.Render(fmt.Sprintf("top-left %s · bottom-right %s",
			t.world(lay.pos[topLeft]), t.world(lay.pos[bottomRight]))),
		teal.Render("anchors: "+strings.Join(pins, " · ")),
		gold.Render(fmt.Sprintf("★ light %d at %s", target, answer)),
	)
}

func sign(x int) int {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return -1
	}
	return 0
}

func abs(x int) int { return max(x, -x) }
