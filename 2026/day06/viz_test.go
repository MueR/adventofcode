package main

import (
	"strings"
	"testing"

	"github.com/MueR/adventofcode/pkg/geom"
	"github.com/MueR/adventofcode/pkg/search"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var exampleAnchors = [3]anchor{{1, geom.P(11, 20)}, {2, geom.P(10, 22)}, {3, geom.P(12, 20)}}

func TestRenderWave(t *testing.T) {
	adj := parseWires(example)
	lay := layout(adj)
	dist := search.BFSMulti([]int{1, 2, 3, 4, 5, 7, 8, 9}, neighbours(adj), nil).Dist // the border: all but 6

	t.Run("mid-flood", func(t *testing.T) {
		frame := ansi.Strip(renderWave(lay, wave{title: "BORDER FLOOD", dist: dist, depth: 0, maxDepth: 1}))
		assert.Contains(t, frame, "BORDER FLOOD")
		assert.Contains(t, frame, "distance 0/1 · 8/9 lights reached")
		assert.Equal(t, 8, strings.Count(gridText(frame), "●"))
		assert.Equal(t, 1, strings.Count(gridText(frame), "·"), "the centre is not reached yet")
	})

	t.Run("centre marked", func(t *testing.T) {
		frame := ansi.Strip(renderWave(lay, wave{
			title: "BORDER FLOOD", dist: dist, depth: 1, maxDepth: 1, mark: 6, status: "◆ centre: light 6",
		}))
		assert.Contains(t, frame, "9/9 lights reached")
		assert.Equal(t, 2, strings.Count(frame, "◆"), "marker in the grid and in the status line")
		assert.NotContains(t, gridText(frame), "·")
	})
}

func TestRenderPlaced(t *testing.T) {
	lay := layout(parseWires(example))

	t.Run("rotation or flip", func(t *testing.T) {
		tr := fit(lay.pos, exampleAnchors)
		frame := ansi.Strip(renderPlaced(lay, tr, exampleAnchors, 7, "12,22"))
		assert.Contains(t, frame, "spacing 1")
		assert.Contains(t, frame, "top-left 10,20 · bottom-right 12,22")
		assert.Contains(t, frame, "anchors: 1 at 11,20 · 2 at 10,22 · 3 at 12,20")
		assert.Contains(t, frame, "★ light 7 at 12,22")
		assert.Equal(t, 2, strings.Count(frame, "★"))
	})

	t.Run("shear has no world view", func(t *testing.T) {
		// world = (x+y, y): wired lights end up unevenly spaced
		var sheared [3]anchor
		for i, id := range []int{1, 2, 3} {
			g := lay.pos[id]
			sheared[i] = anchor{id, geom.P(g.X+g.Y, g.Y)}
		}
		tr := fit(lay.pos, sheared)
		_, _, ok := tr.orientation()
		require.False(t, ok)
		frame := ansi.Strip(renderPlaced(lay, tr, sheared, 7, tr.world(lay.pos[7])))
		assert.Contains(t, frame, "no world view")
		assert.Contains(t, frame, "★ light 7 at")
	})
}

func TestSpacing(t *testing.T) {
	lay := layout(parseWires(example))
	// double the example's spacing around anchor 1
	var doubled [3]anchor
	for i, a := range exampleAnchors {
		doubled[i] = anchor{a.id, exampleAnchors[0].pos.Add(a.pos.Sub(exampleAnchors[0].pos).Scale(2))}
	}
	tr := fit(lay.pos, doubled)
	_, _, ok := tr.orientation()
	assert.True(t, ok)
	assert.Equal(t, "2", tr.spacing())
	assert.Equal(t, "13,24", tr.world(lay.pos[7]))
}

// gridText keeps only the rows inside the grid's box, dropping captions.
func gridText(frame string) string {
	var rows []string
	for _, line := range strings.Split(frame, "\n") {
		if strings.HasPrefix(line, "│") {
			rows = append(rows, line)
		}
	}
	return strings.Join(rows, "\n")
}
