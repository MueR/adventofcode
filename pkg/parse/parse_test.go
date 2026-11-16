package parse

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInts(t *testing.T) {
	assert.Equal(t, []int{-3, 12, 7}, Ints("x=-3, y=12 (7)"))
	assert.Equal(t, []int{3, -5}, Ints("3-5"))
	assert.Equal(t, []int{3, 5}, UInts("3-5"))
	assert.Empty(t, Ints("none"))
	assert.Equal(t, [][]int{{1, 2}, {-3}}, IntLines("1 2\n-3"))
}

func TestInt(t *testing.T) {
	assert.Equal(t, 42, Int(" 42 "))
	assert.Panics(t, func() { Int("4x") })
}

func TestSplitting(t *testing.T) {
	assert.Equal(t, []string{"a", "b"}, Lines("a\nb"))
	assert.Equal(t, []string{"a\nb", "c"}, Sections("a\nb\r\n\r\nc"))
	assert.Equal(t, []int{1, 2, 3}, Digits("1a23"))

	name, rest := Cut("Game 1: 3 red", ": ")
	assert.Equal(t, "Game 1", name)
	assert.Equal(t, "3 red", rest)
	assert.Panics(t, func() { Cut("abc", ":") })
}
