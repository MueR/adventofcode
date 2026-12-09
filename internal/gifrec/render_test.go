package gifrec

import (
	"image"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func countIndexes(img *image.Paletted, r image.Rectangle) map[uint8]int {
	out := map[uint8]int{}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			out[img.ColorIndexAt(x, y)]++
		}
	}
	return out
}

func TestCanvasSize(t *testing.T) {
	w, h := canvasSize(140, 140)
	assert.Equal(t, 140*7+14, w)
	assert.Equal(t, 140*13+26, h)
}

func TestRenderColoursAndGlyphs(t *testing.T) {
	rows, cols := parseFrame("\x1b[1;30;43m|\x1b[0m ")
	w, h := canvasSize(cols, len(rows))
	img := image.NewPaletted(image.Rect(0, 0, w, h), palette)
	render(img, rows)
	assert.Equal(t, uint8(idxBackground), img.ColorIndexAt(0, 0), "margin is background")
	inCell := countIndexes(img, image.Rect(marginX, marginY, marginX+cellW, marginY+cellH))
	assert.Positive(t, inCell[idxANSI+3], "yellow background")
	assert.Positive(t, inCell[idxANSI+8], "the | glyph in bright black")
	space := countIndexes(img, image.Rect(marginX+cellW, marginY, marginX+2*cellW, marginY+cellH))
	assert.Equal(t, map[uint8]int{idxBackground: cellW * cellH}, space)
}

func TestRenderUnknownRune(t *testing.T) {
	rows, cols := parseFrame("中🎄")
	w, h := canvasSize(cols, len(rows))
	img := image.NewPaletted(image.Rect(0, 0, w, h), palette)
	assert.NotPanics(t, func() { render(img, rows) })
}

func pixels(g *glyph) (n int) {
	for _, on := range g {
		if on {
			n++
		}
	}
	return n
}

func TestGlyphShapes(t *testing.T) {
	assert.Equal(t, cellW*cellH, pixels(glyphFor('█')), "full block fills the cell")
	assert.Equal(t, cellW*(cellH/2), pixels(glyphFor('▀')), "upper half block")
	dot := glyphFor('·')
	assert.True(t, dot[(cellH/2)*cellW+cellW/2], "middle dot is centred")
	assert.False(t, dot[0], "middle dot leaves the corners empty")
	assert.Less(t, pixels(dot), pixels(glyphFor('●')))
	h := glyphFor('─')
	for x := range cellW {
		assert.True(t, h[(cellH/2)*cellW+x], "horizontal line spans the cell")
	}
	assert.Equal(t, cellH, pixels(glyphFor('│')))
	for _, r := range "◆◇▲▶◀★┼" {
		assert.Positive(t, pixels(glyphFor(r)), string(r))
	}
	assert.Equal(t, glyphFor('x'), glyphFor('×'))
	assert.Equal(t, glyphFor('-'), glyphFor('−'))
}

func TestGlyphFallback(t *testing.T) {
	assert.Equal(t, glyphFor('�'), glyphFor('中'), "unknown runes use the font's replacement glyph")
	assert.NotEqual(t, glyphFor('?'), glyphFor('中'))
}

func TestGlyphConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := rune(0x2500 + i*16); r < rune(0x2500+i*16+16); r++ {
				glyphFor(r)
			}
		}()
	}
	wg.Wait()
}
