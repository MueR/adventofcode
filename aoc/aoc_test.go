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
	assert.False(t, (&Ctx{emit: func(Event) {}}).Visualizing(), "normal TUI run (r)")
	assert.True(t, (&Ctx{emit: func(Event) {}, animate: true}).Visualizing(), "animated TUI run (R)")
}

func TestNoFramesUnlessAnimated(t *testing.T) {
	events, renders := 0, 0
	c := &Ctx{emit: func(Event) { events++ }}
	for range 1000 {
		c.FrameFunc(func() string { renders++; return "" })
	}
	c.Frame("x")
	assert.Zero(t, events)
	assert.Zero(t, renders, "frames that aren't sent must not be rendered")
}

func TestAnimatePacesFrames(t *testing.T) {
	var got []string
	c := &Ctx{animate: true, emit: func(e Event) { got = append(got, e.Frame) }}
	start := time.Now()
	for i := range 4 {
		c.FrameFunc(func() string { return fmt.Sprint(i) })
	}
	assert.Equal(t, []string{"0", "1", "2", "3"}, got, "animated runs drop nothing")
	assert.GreaterOrEqual(t, time.Since(start), 3*FrameInterval, "frames are paced")
}

func TestTrim(t *testing.T) {
	assert.Equal(t, "  a\nb", Trim("  a\r\nb\r\n\n"))
}

func TestUnpacedSkipsPacing(t *testing.T) {
	var got []string
	c := &Ctx{animate: true, unpaced: true, emit: func(e Event) { got = append(got, e.Frame) }}
	start := time.Now()
	for i := range 30 {
		c.FrameFunc(func() string { return fmt.Sprint(i) })
	}
	assert.Len(t, got, 30, "unpaced runs drop nothing")
	assert.Less(t, time.Since(start), 5*FrameInterval, "frames are not paced")
}
