package gifrec

import (
	"image"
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
