package api

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePuzzle(t *testing.T) {
	page, err := os.ReadFile("testdata/puzzle_part2.html")
	require.NoError(t, err)
	p, err := ParsePuzzle(page)
	require.NoError(t, err)

	assert.Equal(t, "Day 1: Test Entrance", p.Title)
	assert.Equal(t, 2, p.Parts)
	assert.Equal(t, []string{"L68\nR48\na < b\n", "x`y"}, p.Samples)
	assert.Equal(t, []string{"1034", "6166"}, p.Answers)
	for _, s := range []string{"Day 1: Test Entrance", "*password*", "Part Two"} {
		assert.Contains(t, p.Markdown, s)
	}
}

func TestParsePuzzleRejectsOtherPages(t *testing.T) {
	_, err := ParsePuzzle([]byte("<html><body>Please log in</body></html>"))
	assert.Error(t, err)
}
