// Package gifrec turns the text frames of a solution's visualization into an
// animated GIF.
package gifrec

import (
	"errors"
	"image"
	"io"
)

const (
	frameDelay = 3   // 1/100 s per frame: about 33 fps
	finalDelay = 300 // the last frame stays up for 3 s
)

// Recorder collects text frames and writes them as an animated GIF. Only the
// text is kept: the canvas size has to be known before the first frame is
// written, and rendering happens one frame at a time in Encode.
type Recorder struct {
	every  int // keep every Nth frame
	seen   int
	frames []string
	delays []int
}

// NewRecorder returns a recorder that keeps every Nth frame it is given
// (every < 1 counts as 1). Kept frames stay up N times as long, so playback
// keeps its length.
func NewRecorder(every int) *Recorder { return &Recorder{every: max(every, 1)} }

// Add offers a frame. A kept frame identical to the previous one only makes
// that one stay up longer.
func (r *Recorder) Add(frame string) {
	keep := r.seen%r.every == 0
	r.seen++
	if !keep {
		return
	}
	delay := frameDelay * r.every
	if n := len(r.frames); n > 0 && r.frames[n-1] == frame {
		r.delays[n-1] += delay
		return
	}
	r.frames = append(r.frames, frame)
	r.delays = append(r.delays, delay)
}

// Len is the number of distinct frames so far.
func (r *Recorder) Len() int { return len(r.frames) }

// Stats describes a written GIF.
type Stats struct{ Frames, Width, Height int }

// Encode renders every frame and writes the animated GIF to w. Each frame
// after the first only holds the area that changed, with unchanged pixels
// transparent.
func (r *Recorder) Encode(w io.Writer) (Stats, error) {
	if len(r.frames) == 0 {
		return Stats{}, errors.New("no frames to record")
	}
	cols, lines := 0, 0
	for _, f := range r.frames {
		rows, width := parseFrame(f)
		cols, lines = max(cols, width), max(lines, len(rows))
	}
	width, height := canvasSize(cols, lines)
	bounds := image.Rect(0, 0, width, height)
	prev, cur := image.NewPaletted(bounds, palette), image.NewPaletted(bounds, palette)

	g := newGIFWriter(w, width, height, palette)
	for i, f := range r.frames {
		rows, _ := parseFrame(f)
		render(cur, rows)
		delay := r.delays[i]
		if i == len(r.frames)-1 {
			delay = finalDelay
		}
		if i == 0 {
			g.frame(cur, delay)
		} else {
			g.frame(delta(prev, cur), delay)
		}
		prev, cur = cur, prev
	}
	return Stats{Frames: len(r.frames), Width: width, Height: height}, g.close()
}

// delta returns the smallest area of cur that differs from prev, with the
// pixels that didn't change set to transparent. Without changes it is a
// single transparent pixel, since a GIF frame can't be empty.
func delta(prev, cur *image.Paletted) *image.Paletted {
	box := image.Rectangle{}
	w := cur.Rect.Dx()
	for y := range cur.Rect.Dy() {
		a, b := prev.Pix[y*prev.Stride:][:w], cur.Pix[y*cur.Stride:][:w]
		for x := range w {
			if a[x] != b[x] {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if box.Empty() {
		return image.NewPaletted(image.Rect(0, 0, 1, 1), palette)
	}
	out := image.NewPaletted(box, palette)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			if c := cur.Pix[y*cur.Stride+x]; c != prev.Pix[y*prev.Stride+x] {
				out.Pix[out.PixOffset(x, y)] = c
			}
		}
	}
	return out
}
