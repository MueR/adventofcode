package gifrec

import (
	"image"
	"sync"

	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// Every character is drawn in a cellW×cellH box, with a margin of one cell
// around the whole frame.
const (
	cellW, cellH     = 7, 13
	marginX, marginY = cellW, cellH
)

// canvasSize returns the pixel size of a frame of cols×rows cells.
func canvasSize(cols, rows int) (w, h int) {
	return cols*cellW + 2*marginX, rows*cellH + 2*marginY
}

// glyph is a character's pixel mask, row by row.
type glyph [cellW * cellH]bool

var (
	glyphMu sync.Mutex
	glyphs  = map[rune]*glyph{}
)

// lookalikes are drawn as an ASCII character the font has.
var lookalikes = map[rune]rune{'−': '-', '×': 'x', '★': '*', '☆': '*'}

// glyphFor returns the mask of r: drawn by shape for common block, box and
// symbol characters the font lacks, else from the font, else the font's
// replacement character.
func glyphFor(r rune) *glyph {
	glyphMu.Lock()
	defer glyphMu.Unlock()
	if g, ok := glyphs[r]; ok {
		return g
	}
	g := new(glyph)
	if f := shape(r); f != nil {
		for y := range cellH {
			for x := range cellW {
				g[y*cellW+x] = f(x-cellW/2, y-cellH/2)
			}
		}
	} else {
		fontGlyph(g, r)
	}
	glyphs[r] = g
	return g
}

func fontGlyph(g *glyph, r rune) {
	if a, ok := lookalikes[r]; ok {
		r = a
	}
	face := basicfont.Face7x13
	dot := fixed.P(0, face.Ascent)
	dr, mask, mp, _, ok := face.Glyph(dot, r)
	if !ok {
		dr, mask, mp, _, _ = face.Glyph(dot, '\ufffd')
	}
	for y := dr.Min.Y; y < dr.Max.Y; y++ {
		for x := dr.Min.X; x < dr.Max.X; x++ {
			if x < 0 || y < 0 || x >= cellW || y >= cellH {
				continue
			}
			_, _, _, a := mask.At(mp.X+x-dr.Min.X, mp.Y+y-dr.Min.Y).RGBA()
			g[y*cellW+x] = a >= 0x8000
		}
	}
}

// Arms of box-drawing characters.
const (
	armUp = 1 << iota
	armRight
	armDown
	armLeft
)

// boxArms covers the light, heavy, double and rounded box-drawing lines,
// all drawn as single-pixel lines.
var boxArms = map[rune]int{
	'─': armLeft | armRight, '━': armLeft | armRight, '═': armLeft | armRight,
	'│': armUp | armDown, '┃': armUp | armDown, '║': armUp | armDown,
	'┌': armRight | armDown, '┏': armRight | armDown, '╔': armRight | armDown, '╭': armRight | armDown,
	'┐': armLeft | armDown, '┓': armLeft | armDown, '╗': armLeft | armDown, '╮': armLeft | armDown,
	'└': armUp | armRight, '┗': armUp | armRight, '╚': armUp | armRight, '╰': armUp | armRight,
	'┘': armUp | armLeft, '┛': armUp | armLeft, '╝': armUp | armLeft, '╯': armUp | armLeft,
	'├': armUp | armDown | armRight, '┣': armUp | armDown | armRight, '╠': armUp | armDown | armRight,
	'┤': armUp | armDown | armLeft, '┫': armUp | armDown | armLeft, '╣': armUp | armDown | armLeft,
	'┬': armLeft | armRight | armDown, '┳': armLeft | armRight | armDown, '╦': armLeft | armRight | armDown,
	'┴': armLeft | armRight | armUp, '┻': armLeft | armRight | armUp, '╩': armLeft | armRight | armUp,
	'┼': armUp | armDown | armLeft | armRight, '╋': armUp | armDown | armLeft | armRight, '╬': armUp | armDown | armLeft | armRight,
}

// shape returns, for characters drawn without the font, whether the pixel
// at (dx, dy) from the cell centre is set.
func shape(r rune) func(dx, dy int) bool {
	abs := func(v int) int { return max(v, -v) }
	if arms, ok := boxArms[r]; ok {
		return func(dx, dy int) bool {
			return dy == 0 && (dx <= 0 && arms&armLeft != 0 || dx >= 0 && arms&armRight != 0) ||
				dx == 0 && (dy <= 0 && arms&armUp != 0 || dy >= 0 && arms&armDown != 0)
		}
	}
	switch r {
	case '█':
		return func(int, int) bool { return true }
	case '▀':
		return func(_, dy int) bool { return dy < 0 }
	case '▄':
		return func(_, dy int) bool { return dy >= 0 }
	case '▌':
		return func(dx, _ int) bool { return dx <= 0 }
	case '▐':
		return func(dx, _ int) bool { return dx >= 0 }
	case '░':
		return func(dx, dy int) bool { return (dx+dy)%4 == 0 && dy%2 == 0 }
	case '▒':
		return func(dx, dy int) bool { return (dx+dy)%2 == 0 }
	case '▓':
		return func(dx, dy int) bool { return (dx+dy)%4 != 0 || dy%2 != 0 }
	case '·':
		return func(dx, dy int) bool { return dx*dx+dy*dy <= 1 }
	case '•':
		return func(dx, dy int) bool { return abs(dx) <= 1 && abs(dy) <= 1 }
	case '●':
		return func(dx, dy int) bool { return dx*dx+dy*dy <= 9 }
	case '○':
		return func(dx, dy int) bool { d := dx*dx + dy*dy; return d <= 9 && d >= 5 }
	case '◆':
		return func(dx, dy int) bool { return abs(dx)+abs(dy) <= 3 }
	case '◇':
		return func(dx, dy int) bool { return abs(dx)+abs(dy) == 3 }
	case '▲':
		return func(dx, dy int) bool { return abs(dy) <= 3 && abs(dx) <= (dy+3)/2 }
	case '▼':
		return func(dx, dy int) bool { return abs(dy) <= 3 && abs(dx) <= (3-dy)/2 }
	case '▶':
		return func(dx, dy int) bool { return abs(dy) <= (dx+3)/2 }
	case '◀':
		return func(dx, dy int) bool { return abs(dy) <= (3-dx)/2 }
	case '…':
		return func(dx, dy int) bool { return dy == 4 && abs(dx)%3 == 0 }
	}
	return nil
}

// render draws rows of cells onto dst, which must cover the canvas from (0, 0).
// Everything outside the cells is background.
func render(dst *image.Paletted, rows [][]cell) {
	for i := range dst.Pix {
		dst.Pix[i] = idxBackground
	}
	for y, row := range rows {
		for x, c := range row {
			px, py := marginX+x*cellW, marginY+y*cellH
			if c.bg == idxBackground && (c.r == 0 || c.r == ' ') {
				continue
			}
			var g *glyph
			if c.r != 0 && c.r != ' ' {
				g = glyphFor(c.r)
			}
			for gy := range cellH {
				line := dst.Pix[(py+gy)*dst.Stride+px:][:cellW]
				for gx := range cellW {
					if g != nil && g[gy*cellW+gx] {
						line[gx] = c.fg
					} else {
						line[gx] = c.bg
					}
				}
			}
		}
	}
}
