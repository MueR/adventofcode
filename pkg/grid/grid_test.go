package grid

import (
	"maps"
	"slices"
	"testing"

	"github.com/MueR/adventofcode/pkg/geom"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const maze = "#S.\n.#.\n..E\n"

func TestParse(t *testing.T) {
	g := Parse(maze)
	require.Equal(t, 3, g.W)
	require.Equal(t, 3, g.H)
	assert.Equal(t, byte('S'), g.Get(geom.P(1, 0)))
	assert.Equal(t, "#S.\n.#.\n..E", g.String())

	_, ok := g.At(geom.P(3, 0))
	assert.False(t, ok)
	assert.Equal(t, byte(0), g.Get(geom.P(-1, 0)), "out of bounds gives zero value")
	assert.Panics(t, func() { g.Set(geom.P(0, 3), 'x') })

	ragged := Parse("ab\na\n")
	assert.Equal(t, "ab\na ", ragged.String(), "short rows are padded")

	d := Digits("19\n2x")
	assert.Equal(t, []int{1, 9, 2, -1}, d.Cells)
}

func TestFind(t *testing.T) {
	g := Parse(maze)
	s, ok := Find(g, 'S')
	assert.True(t, ok)
	assert.Equal(t, geom.P(1, 0), s)
	_, ok = Find(g, 'Z')
	assert.False(t, ok)
	assert.Equal(t, []geom.Point{geom.P(0, 0), geom.P(1, 1)}, FindAll(g, '#'))
	assert.Equal(t, 5, Count(g, '.'))
}

func TestNeighbors(t *testing.T) {
	g := Parse(maze)
	corner := maps.Collect(g.Neighbors4(geom.P(0, 0)))
	assert.Equal(t, map[geom.Point]byte{geom.P(1, 0): 'S', geom.P(0, 1): '.'}, corner)
	assert.Len(t, maps.Collect(g.Neighbors8(geom.P(1, 1))), 8)
	assert.Len(t, maps.Collect(g.Neighbors8(geom.P(0, 0))), 3)

	var ray []byte
	for _, v := range g.Ray(geom.P(0, 2), geom.Right) {
		ray = append(ray, v)
	}
	assert.Equal(t, []byte(".E"), ray)
}

func TestTransforms(t *testing.T) {
	g := Parse("ab\ncd\nef")
	assert.Equal(t, "ace\nbdf", g.Transpose().String())
	assert.Equal(t, "eca\nfdb", g.RotateCW().String())
	assert.Equal(t, "bdf\nace", g.RotateCCW().String())
	assert.Equal(t, g.String(), g.RotateCW().RotateCCW().String())
	assert.Equal(t, []byte("cd"), g.Row(1))
	assert.Equal(t, []byte("bdf"), g.Col(1))

	c := g.Clone()
	c.Set(geom.P(0, 0), 'z')
	assert.Equal(t, byte('a'), g.Get(geom.P(0, 0)), "Clone must not share storage")
}

func TestStringAndPtr(t *testing.T) {
	b := New[bool](2, 1)
	*b.Ptr(geom.P(1, 0)) = true
	assert.Equal(t, ".#", b.String())

	n := Filled(3, 1, 7)
	assert.Equal(t, "777", n.String())
	assert.Equal(t, []int{7, 7, 7}, slices.Collect(maps.Values(maps.Collect(n.All()))))
}
