package gifrec

import (
	"bytes"
	"image"
	"image/gif"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func decode(t *testing.T, r *Recorder) (*gif.GIF, Stats) {
	t.Helper()
	var buf bytes.Buffer
	st, err := r.Encode(&buf)
	require.NoError(t, err)
	g, err := gif.DecodeAll(&buf)
	require.NoError(t, err)
	return g, st
}

// composite replays frames 0..n onto a canvas, honouring transparency, like a viewer.
func composite(g *gif.GIF, n int) *image.Paletted {
	out := image.NewPaletted(image.Rect(0, 0, g.Config.Width, g.Config.Height), palette)
	for _, f := range g.Image[:n+1] {
		for y := f.Rect.Min.Y; y < f.Rect.Max.Y; y++ {
			for x := f.Rect.Min.X; x < f.Rect.Max.X; x++ {
				if i := f.ColorIndexAt(x, y); i != idxTransparent {
					out.SetColorIndex(x, y, i)
				}
			}
		}
	}
	return out
}

func rendered(frame string, w, h int) *image.Paletted {
	img := image.NewPaletted(image.Rect(0, 0, w, h), palette)
	rows, _ := parseFrame(frame)
	render(img, rows)
	return img
}

func TestRecorderRoundTrip(t *testing.T) {
	r := NewRecorder(1)
	r.Add("ab\ncd")
	r.Add("ab\nc\x1b[32mX\x1b[0m")
	g, st := decode(t, r)
	assert.Equal(t, Stats{Frames: 2, Width: 2*7 + 14, Height: 2*13 + 26}, st)
	assert.Equal(t, st.Width, g.Config.Width)
	assert.Equal(t, st.Height, g.Config.Height)
	assert.Equal(t, 0, g.LoopCount)
	assert.Equal(t, []int{3, 300}, g.Delay)
	changedCell := image.Rect(marginX+cellW, marginY+cellH, marginX+2*cellW, marginY+2*cellH)
	assert.False(t, g.Image[1].Rect.Empty())
	assert.True(t, g.Image[1].Rect.In(changedCell), "only the changed pixels, inside the changed cell")
	assert.Equal(t, rendered("ab\ncd", st.Width, st.Height).Pix, composite(g, 0).Pix)
	assert.Equal(t, rendered("ab\nc\x1b[32mX\x1b[0m", st.Width, st.Height).Pix, composite(g, 1).Pix)
}

func TestRecorderDedupesFrames(t *testing.T) {
	r := NewRecorder(1)
	r.Add("a")
	r.Add("a")
	r.Add("a")
	r.Add("b")
	assert.Equal(t, 2, r.Len())
	g, _ := decode(t, r)
	assert.Equal(t, []int{9, 300}, g.Delay)
}

func TestRecorderGrowingFrames(t *testing.T) {
	r := NewRecorder(1)
	r.Add("abc\nabc")
	r.Add("a")
	g, st := decode(t, r)
	assert.Equal(t, 3*7+14, st.Width)
	assert.Equal(t, rendered("a", st.Width, st.Height).Pix, composite(g, 1).Pix, "cells beyond the smaller frame become background")
}

func TestRecorderUnchangedFrame(t *testing.T) {
	r := NewRecorder(1)
	r.Add("a")
	r.Add("a\x1b[0m") // different text, same pixels
	g, _ := decode(t, r)
	require.Len(t, g.Image, 2)
	assert.Equal(t, 1, g.Image[1].Rect.Dx()*g.Image[1].Rect.Dy(), "a 1×1 transparent frame")
}

func TestRecorderLargeFrame(t *testing.T) {
	// big enough that LZW output spans many 255-byte sub-blocks
	var b bytes.Buffer
	for y := range 60 {
		for x := range 80 {
			b.WriteByte("|-FJL7.#"[(x*y+x)%8])
		}
		b.WriteByte('\n')
	}
	r := NewRecorder(1)
	r.Add(b.String())
	g, st := decode(t, r)
	assert.Equal(t, rendered(b.String(), st.Width, st.Height).Pix, composite(g, 0).Pix)
}

func TestRecorderEmpty(t *testing.T) {
	_, err := NewRecorder(1).Encode(io.Discard)
	assert.Error(t, err)
}

func TestRecorderKeepEvery(t *testing.T) {
	r := NewRecorder(3)
	for _, f := range []string{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9"} {
		r.Add(f)
	}
	assert.Equal(t, 4, r.Len(), "frames 0, 3, 6 and 9")
	g, _ := decode(t, r)
	assert.Equal(t, []int{9, 9, 9, 300}, g.Delay, "kept frames stay up 3× as long, so playback keeps its length")
}
