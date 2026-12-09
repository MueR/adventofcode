package gifrec

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseFramePlain(t *testing.T) {
	rows, w := parseFrame("ab\nc")
	assert.Equal(t, 2, w)
	require.Len(t, rows, 2)
	assert.Equal(t, cell{'a', idxForeground, idxBackground}, rows[0][0])
	assert.Equal(t, []cell{{'c', idxForeground, idxBackground}}, rows[1])
}

func TestParseFrameColours(t *testing.T) {
	rows, _ := parseFrame("\x1b[32mg\x1b[1;32mG\x1b[0mx\x1b[90md\x1b[1;30;43mY\x1b[7mR\x1b[0m")
	require.Len(t, rows[0], 6)
	assert.Equal(t, uint8(idxANSI+2), rows[0][0].fg, "green")
	assert.Equal(t, uint8(idxANSI+10), rows[0][1].fg, "bold green is bright green")
	assert.Equal(t, cell{'x', idxForeground, idxBackground}, rows[0][2], "reset")
	assert.Equal(t, uint8(idxANSI+8), rows[0][3].fg, "90 is bright black")
	assert.Equal(t, cell{'Y', idxANSI + 8, idxANSI + 3}, rows[0][4], "bold black on yellow")
	assert.Equal(t, cell{'R', idxANSI + 3, idxANSI + 8}, rows[0][5], "reverse swaps")
}

func TestParseFrameExtendedColours(t *testing.T) {
	rows, _ := parseFrame("\x1b[38;5;196ma\x1b[38;2;255;0;0mb\x1b[48;5;4mc\x1b[39;49md")
	require.Len(t, rows[0], 4)
	assert.Equal(t, nearest(255, 0, 0), rows[0][0].fg)
	assert.Equal(t, nearest(255, 0, 0), rows[0][1].fg)
	assert.Equal(t, uint8(idxANSI+4), rows[0][2].bg, "256-colour 0–15 are the ANSI colours")
	assert.Equal(t, cell{'d', idxForeground, idxBackground}, rows[0][3])
}

func TestParseFrameWidths(t *testing.T) {
	rows, w := parseFrame("a\n█·中\n")
	assert.Equal(t, 4, w, "中 is two cells wide")
	require.Len(t, rows, 2, "trailing newline adds no row")
	assert.Equal(t, '中', rows[1][2].r)
	assert.Equal(t, rune(0), rows[1][3].r, "continuation cell of a wide rune")
}

func TestNearestExact(t *testing.T) {
	assert.Equal(t, uint8(idxANSI+15), nearest(0xff, 0xff, 0xff))
	assert.Equal(t, uint8(idxBackground), nearest(0x1e, 0x1e, 0x1e))
}
