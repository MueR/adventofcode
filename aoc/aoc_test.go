package aoc

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNilCtx(t *testing.T) {
	var c *Ctx
	assert.NotPanics(t, func() {
		c.Logf("x %d", 1)
		c.Frame("f")
		c.Progress(1, 2)
	})
	assert.False(t, c.Example())
	assert.Zero(t, c.Part())
	assert.True(t, Example().Example())
}

func TestVisualizing(t *testing.T) {
	var nilCtx *Ctx
	assert.False(t, nilCtx.Visualizing())
	assert.False(t, Example().Visualizing())
	assert.False(t, (&Ctx{}).Visualizing(), "plain mode: no emitter")
	assert.True(t, (&Ctx{emit: func(Event) {}}).Visualizing())
}

func TestFrameThrottle(t *testing.T) {
	frames, renders := 0, 0
	c := &Ctx{emit: func(e Event) {
		if e.T == EventFrame {
			frames++
		}
	}}
	for range 1000 {
		c.FrameFunc(func() string { renders++; return "" })
	}
	assert.Equal(t, 1, frames)
	assert.Equal(t, 1, renders, "throttled frames must not be rendered")

	c.flush()
	assert.Equal(t, 2, frames, "the newest dropped frame is sent at the end")
	assert.Equal(t, 2, renders)
	c.flush()
	assert.Equal(t, 2, frames, "a frame is flushed once")
}

func TestFlushRendersFinalState(t *testing.T) {
	var got []string
	c := &Ctx{emit: func(e Event) { got = append(got, e.Frame) }}
	state := 0
	for range 100 {
		state++
		c.FrameFunc(func() string { return fmt.Sprint(state) })
	}
	c.flush()
	assert.Equal(t, []string{"1", "100"}, got, "first frame, then the final state")
}

func TestAnimatePacesFrames(t *testing.T) {
	frames := 0
	c := &Ctx{animate: true, emit: func(Event) { frames++ }}
	start := time.Now()
	for range 4 {
		c.Frame("x")
	}
	assert.Equal(t, 4, frames, "animated runs drop nothing")
	assert.GreaterOrEqual(t, time.Since(start), 3*FrameInterval, "frames are paced")
}

func TestTrim(t *testing.T) {
	assert.Equal(t, "  a\nb", Trim("  a\r\nb\r\n\n"))
}
