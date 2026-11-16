package geom

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDirTurns(t *testing.T) {
	assert.Equal(t, Right, Up.Right())
	assert.Equal(t, Left, Up.Left())
	assert.Equal(t, Up, Left.Right())
	assert.Equal(t, Down, Up.Opposite())
	assert.Equal(t, DownLeft, UpRight.Opposite())
	assert.Equal(t, UpLeft, Up.Rotate(-1))
	for _, d := range All {
		assert.Equal(t, d, d.Right().Right().Right().Right(), "four right turns from %v", d)
		assert.Equal(t, P(0, 0), d.Delta().Add(d.Opposite().Delta()))
	}
}

func TestPointMoves(t *testing.T) {
	p := P(3, 4)
	assert.Equal(t, P(3, 1), p.Move(Up, 3))
	assert.Equal(t, P(5, 6), p.Move(DownRight, 2))
	assert.Equal(t, 7, p.Manhattan(P(0, 0)))
	assert.Equal(t, 4, p.Chebyshev(P(0, 0)))
	assert.Equal(t, P(-4, 3), p.RotateCW())
	assert.Equal(t, p, p.RotateCW().RotateCCW())
	assert.Equal(t, []Point{{3, 3}, {4, 4}, {3, 5}, {2, 4}}, slices.Collect(p.Neighbors4()))
	assert.Len(t, slices.Collect(p.Neighbors8()), 8)
}

func TestParseDir(t *testing.T) {
	for in, want := range map[byte]Dir{'U': Up, '^': Up, 'N': Up, '>': Right, 'v': Down, 'W': Left} {
		got, ok := ParseDir(in)
		assert.True(t, ok)
		assert.Equal(t, want, got, "%q", in)
	}
	_, ok := ParseDir('x')
	assert.False(t, ok)
	assert.Panics(t, func() { MustDir('x') })
}

func TestPose(t *testing.T) {
	p := Pose{P(0, 0), Up}
	p = p.Forward(2).TurnRight().Forward(3)
	assert.Equal(t, Pose{P(3, -2), Right}, p)
	assert.Equal(t, P(4, -2), p.Ahead())
	assert.Equal(t, Left, p.Reverse().Dir)
}

func TestPoint3(t *testing.T) {
	p := Point3{1, 2, 3}
	assert.Equal(t, 6, p.Manhattan(Point3{}))
	assert.Equal(t, 14, p.DistSq(Point3{}))
	assert.Len(t, slices.Collect(p.Neighbors6()), 6)
}
