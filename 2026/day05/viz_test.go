package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderBFS(t *testing.T) {
	btns := parseButtons(strings.Split(example, " "))
	outcomes := []pressOutcome{discovered, tooBig, alreadySeen, alreadySeen, discovered, alreadySeen}
	require.Len(t, outcomes, len(btns))

	t.Run("press cap, no display limit", func(t *testing.T) {
		frame := ansi.Strip(renderBFS(btns, bfsState{
			display: 99, presses: 2, maxPress: 3, total: 1234, outcomes: outcomes,
			found: []int{0, 9, 99, 999, 12345}, recent: 3, queued: 2,
		}))
		for _, b := range btns {
			assert.Contains(t, frame, b.Label)
		}
		assert.Contains(t, frame, "presses 2/3 · 5 found · 2 queued")
		assert.Contains(t, frame, "+2 new · 3 seen")
		assert.NotContains(t, frame, "over", "no display limit in this mode")
		assert.Contains(t, frame, "COOK")
	})

	t.Run("display limit, no press cap", func(t *testing.T) {
		frame := ansi.Strip(renderBFS(btns, bfsState{
			display: 99, presses: 7, limit: 9999, total: 1234, outcomes: outcomes,
			found: []int{0, 9, 99, 999, 9999}, recent: 3, queued: 2,
		}))
		assert.Contains(t, frame, "7 presses · 5 found · 2 queued")
		assert.Contains(t, frame, "+2 new · 3 seen · 1 over 9999")
	})
}
