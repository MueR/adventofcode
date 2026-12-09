package gifrec

import (
	"image"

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

var glyphs = map[rune]*glyph{}

// glyphFor returns the mask of r, or of the font's fallback for characters it
// doesn't have.
func glyphFor(r rune) *glyph {
	if g, ok := glyphs[r]; ok {
		return g
	}
	face := basicfont.Face7x13
	dot := fixed.P(0, face.Ascent)
	dr, mask, mp, _, ok := face.Glyph(dot, r)
	if !ok {
		dr, mask, mp, _, _ = face.Glyph(dot, '?')
	}
	g := new(glyph)
	for y := dr.Min.Y; y < dr.Max.Y; y++ {
		for x := dr.Min.X; x < dr.Max.X; x++ {
			if x < 0 || y < 0 || x >= cellW || y >= cellH {
				continue
			}
			_, _, _, a := mask.At(mp.X+x-dr.Min.X, mp.Y+y-dr.Min.Y).RGBA()
			g[y*cellW+x] = a >= 0x8000
		}
	}
	glyphs[r] = g
	return g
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
