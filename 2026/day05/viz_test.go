package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderPanel(t *testing.T) {
	btns := parseButtons(strings.Split(example, " "))
	frame := ansi.Strip(renderPanel(btns, panelState{display: 89, total: 4268, path: []int{0, 1, 3}, cooking: true, isNew: true}))

	for _, b := range btns {
		assert.Contains(t, frame, b.Label)
	}
	assert.Contains(t, frame, "[9][*9][1->9]")
	assert.Contains(t, frame, "+89  new value!")
	assert.Contains(t, frame, "COOK")
}

func TestRenderBFS(t *testing.T) {
	btns := parseButtons(strings.Split(example, " "))
	outcomes := []pressOutcome{discovered, tooBig, alreadySeen, alreadySeen, discovered, alreadySeen}
	require.Len(t, outcomes, len(btns))
	frame := ansi.Strip(renderBFS(btns, bfsState{display: 99, total: 1234, outcomes: outcomes, found: []int{0, 9, 99, 999, 9999}, recent: 3, queued: 2}))

	assert.Contains(t, frame, "5 found · 2 queued")
	assert.Contains(t, frame, "+2 new · 3 seen · 1 over 9999")
	assert.Contains(t, frame, "0 … 9999")
}
