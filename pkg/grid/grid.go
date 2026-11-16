// Package grid is a dense, bounded 2D grid backed by a single slice.
package grid

import (
	"fmt"
	"iter"
	"strings"

	"github.com/MueR/adventofcode/pkg/geom"
)

// Grid is a W×H grid of T. Cells are stored row by row.
type Grid[T any] struct {
	W, H  int
	Cells []T
}

// New returns a w×h grid of zero values.
func New[T any](w, h int) *Grid[T] {
	return &Grid[T]{W: w, H: h, Cells: make([]T, w*h)}
}

// Filled returns a w×h grid with every cell set to v.
func Filled[T any](w, h int, v T) *Grid[T] {
	g := New[T](w, h)
	for i := range g.Cells {
		g.Cells[i] = v
	}
	return g
}

// Parse reads puzzle input into a byte grid. Rows shorter than the widest row
// are padded with spaces; a trailing newline is ignored.
func Parse(input string) *Grid[byte] {
	return ParseFunc(input, func(b byte) byte { return b })
}

// ParseFunc reads puzzle input, converting every character with convert.
// Padding cells of short rows are convert(' ').
func ParseFunc[T any](input string, convert func(byte) T) *Grid[T] {
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(input, "\r\n", "\n"), "\n"), "\n")
	w := 0
	for _, l := range lines {
		w = max(w, len(l))
	}
	g := New[T](w, len(lines))
	for y, l := range lines {
		for x := range w {
			c := byte(' ')
			if x < len(l) {
				c = l[x]
			}
			g.Cells[y*w+x] = convert(c)
		}
	}
	return g
}

// Digits parses a grid of single digits, e.g. a height map. Non-digits become -1.
func Digits(input string) *Grid[int] {
	return ParseFunc(input, func(b byte) int {
		if b >= '0' && b <= '9' {
			return int(b - '0')
		}
		return -1
	})
}

// In reports whether p lies inside the grid.
func (g *Grid[T]) In(p geom.Point) bool {
	return p.X >= 0 && p.Y >= 0 && p.X < g.W && p.Y < g.H
}

// At returns the cell at p and whether p is inside the grid.
func (g *Grid[T]) At(p geom.Point) (T, bool) {
	if !g.In(p) {
		var zero T
		return zero, false
	}
	return g.Cells[p.Y*g.W+p.X], true
}

// Get returns the cell at p, or the zero value outside the grid.
func (g *Grid[T]) Get(p geom.Point) T {
	v, _ := g.At(p)
	return v
}

// Set stores v at p. It panics when p is outside the grid.
func (g *Grid[T]) Set(p geom.Point, v T) {
	if !g.In(p) {
		panic(fmt.Sprintf("grid: Set %v outside %dx%d grid", p, g.W, g.H))
	}
	g.Cells[p.Y*g.W+p.X] = v
}

// Ptr returns a pointer to the cell at p, for in-place updates of struct cells.
func (g *Grid[T]) Ptr(p geom.Point) *T {
	if !g.In(p) {
		panic(fmt.Sprintf("grid: Ptr %v outside %dx%d grid", p, g.W, g.H))
	}
	return &g.Cells[p.Y*g.W+p.X]
}

// All iterates every cell row by row.
func (g *Grid[T]) All() iter.Seq2[geom.Point, T] {
	return func(yield func(geom.Point, T) bool) {
		for i, v := range g.Cells {
			if !yield(geom.Point{X: i % g.W, Y: i / g.W}, v) {
				return
			}
		}
	}
}

// Neighbors4 iterates the orthogonal neighbours of p that are inside the grid.
func (g *Grid[T]) Neighbors4(p geom.Point) iter.Seq2[geom.Point, T] {
	return g.inBounds(p.Neighbors4())
}

// Neighbors8 iterates all neighbours of p that are inside the grid.
func (g *Grid[T]) Neighbors8(p geom.Point) iter.Seq2[geom.Point, T] {
	return g.inBounds(p.Neighbors8())
}

func (g *Grid[T]) inBounds(points iter.Seq[geom.Point]) iter.Seq2[geom.Point, T] {
	return func(yield func(geom.Point, T) bool) {
		for q := range points {
			if v, ok := g.At(q); ok && !yield(q, v) {
				return
			}
		}
	}
}

// Ray iterates the cells from p (exclusive) in direction d until the edge.
func (g *Grid[T]) Ray(p geom.Point, d geom.Dir) iter.Seq2[geom.Point, T] {
	return func(yield func(geom.Point, T) bool) {
		for q := p.Step(d); g.In(q); q = q.Step(d) {
			if !yield(q, g.Get(q)) {
				return
			}
		}
	}
}

// FindFunc returns the first cell (row by row) matching pred.
func (g *Grid[T]) FindFunc(pred func(T) bool) (geom.Point, bool) {
	for p, v := range g.All() {
		if pred(v) {
			return p, true
		}
	}
	return geom.Point{}, false
}

// Find returns the first cell equal to v, e.g. the 'S' start tile.
func Find[T comparable](g *Grid[T], v T) (geom.Point, bool) {
	return g.FindFunc(func(c T) bool { return c == v })
}

// FindAll returns every cell equal to v, row by row.
func FindAll[T comparable](g *Grid[T], v T) (out []geom.Point) {
	for p, c := range g.All() {
		if c == v {
			out = append(out, p)
		}
	}
	return out
}

// Count returns how many cells equal v.
func Count[T comparable](g *Grid[T], v T) (n int) {
	for _, c := range g.Cells {
		if c == v {
			n++
		}
	}
	return n
}

// Row returns a copy of row y.
func (g *Grid[T]) Row(y int) []T {
	return append([]T(nil), g.Cells[y*g.W:(y+1)*g.W]...)
}

// Col returns a copy of column x.
func (g *Grid[T]) Col(x int) []T {
	out := make([]T, g.H)
	for y := range g.H {
		out[y] = g.Cells[y*g.W+x]
	}
	return out
}

// Clone returns a deep copy (of the cell slice; cells themselves are copied by value).
func (g *Grid[T]) Clone() *Grid[T] {
	return &Grid[T]{W: g.W, H: g.H, Cells: append([]T(nil), g.Cells...)}
}

// Transpose returns a new grid mirrored along the main diagonal.
func (g *Grid[T]) Transpose() *Grid[T] {
	out := New[T](g.H, g.W)
	for p, v := range g.All() {
		out.Cells[p.X*out.W+p.Y] = v
	}
	return out
}

// RotateCW returns a new grid rotated 90° clockwise.
func (g *Grid[T]) RotateCW() *Grid[T] {
	out := New[T](g.H, g.W)
	for p, v := range g.All() {
		out.Cells[p.X*out.W+(g.H-1-p.Y)] = v
	}
	return out
}

// RotateCCW returns a new grid rotated 90° counter-clockwise.
func (g *Grid[T]) RotateCCW() *Grid[T] {
	out := New[T](g.H, g.W)
	for p, v := range g.All() {
		out.Cells[(g.W-1-p.X)*out.W+p.Y] = v
	}
	return out
}

// Render draws the grid one character per cell using cell.
func (g *Grid[T]) Render(cell func(geom.Point, T) rune) string {
	var sb strings.Builder
	sb.Grow((g.W + 1) * g.H)
	for p, v := range g.All() {
		if p.X == 0 && p.Y > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteRune(cell(p, v))
	}
	return sb.String()
}

// String draws byte and rune grids as text, and anything else with fmt per
// cell. It makes a grid directly usable with aoc.Ctx.Frame.
func (g *Grid[T]) String() string {
	return g.Render(func(_ geom.Point, v T) rune {
		switch c := any(v).(type) {
		case byte:
			return rune(c)
		case rune:
			return c
		case bool:
			if c {
				return '#'
			}
			return '.'
		}
		s := []rune(fmt.Sprint(v))
		if len(s) == 0 {
			return ' '
		}
		return s[0]
	})
}
