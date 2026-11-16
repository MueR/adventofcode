// Package geom has 2D/3D integer points and compass directions.
//
// Convention: X grows to the right, Y grows downwards (row index), matching
// how puzzle grids are read. Up is therefore Y-1.
package geom

import (
	"fmt"
	"iter"
)

// Point is a 2D integer coordinate. Use it as a map key freely.
type Point struct{ X, Y int }

// P is shorthand for Point{x, y}.
func P(x, y int) Point { return Point{x, y} }

func (p Point) Add(q Point) Point       { return Point{p.X + q.X, p.Y + q.Y} }
func (p Point) Sub(q Point) Point       { return Point{p.X - q.X, p.Y - q.Y} }
func (p Point) Scale(n int) Point       { return Point{p.X * n, p.Y * n} }
func (p Point) Move(d Dir, n int) Point { return p.Add(d.Delta().Scale(n)) }
func (p Point) Step(d Dir) Point        { return p.Add(d.Delta()) }
func (p Point) String() string          { return fmt.Sprintf("(%d,%d)", p.X, p.Y) }

// Manhattan returns the taxicab distance between p and q.
func (p Point) Manhattan(q Point) int { return abs(p.X-q.X) + abs(p.Y-q.Y) }

// Chebyshev returns the king-move distance between p and q.
func (p Point) Chebyshev(q Point) int { return max(abs(p.X-q.X), abs(p.Y-q.Y)) }

// RotateCW rotates p 90° clockwise around the origin (in Y-down coordinates).
func (p Point) RotateCW() Point { return Point{-p.Y, p.X} }

// RotateCCW rotates p 90° counter-clockwise around the origin.
func (p Point) RotateCCW() Point { return Point{p.Y, -p.X} }

// Neighbors4 yields the four orthogonal neighbours, clockwise from Up.
func (p Point) Neighbors4() iter.Seq[Point] { return p.neighbors(Cardinals[:]) }

// Neighbors8 yields all eight neighbours, clockwise from Up.
func (p Point) Neighbors8() iter.Seq[Point] { return p.neighbors(All[:]) }

func (p Point) neighbors(dirs []Dir) iter.Seq[Point] {
	return func(yield func(Point) bool) {
		for _, d := range dirs {
			if !yield(p.Step(d)) {
				return
			}
		}
	}
}

// Dir is one of eight compass directions, numbered clockwise from Up so that
// turning is arithmetic. The zero value is Up.
type Dir int

const (
	Up Dir = iota
	UpRight
	Right
	DownRight
	Down
	DownLeft
	Left
	UpLeft
)

// Aliases for puzzles that talk in compass terms.
const (
	N  = Up
	NE = UpRight
	E  = Right
	SE = DownRight
	S  = Down
	SW = DownLeft
	W  = Left
	NW = UpLeft
)

var (
	Cardinals = [4]Dir{Up, Right, Down, Left}
	Diagonals = [4]Dir{UpRight, DownRight, DownLeft, UpLeft}
	All       = [8]Dir{Up, UpRight, Right, DownRight, Down, DownLeft, Left, UpLeft}
)

var deltas = [8]Point{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}

// Delta returns the unit step for d.
func (d Dir) Delta() Point { return deltas[d.norm()] }

func (d Dir) Right() Dir             { return (d + 2).norm() } // turn 90° clockwise
func (d Dir) Left() Dir              { return (d + 6).norm() } // turn 90° counter-clockwise
func (d Dir) Opposite() Dir          { return (d + 4).norm() }
func (d Dir) Rotate(eighths int) Dir { return (d + Dir(eighths)).norm() }

func (d Dir) norm() Dir { return ((d % 8) + 8) % 8 }

func (d Dir) String() string {
	return [8]string{"Up", "UpRight", "Right", "DownRight", "Down", "DownLeft", "Left", "UpLeft"}[d.norm()]
}

// ParseDir understands the usual puzzle notations: U/D/L/R, N/E/S/W and ^>v<.
func ParseDir(c byte) (Dir, bool) {
	switch c {
	case 'U', 'N', '^', 'u', 'n':
		return Up, true
	case 'R', 'E', '>', 'r', 'e':
		return Right, true
	case 'D', 'S', 'v', 'V', 'd', 's':
		return Down, true
	case 'L', 'W', '<', 'l', 'w':
		return Left, true
	}
	return 0, false
}

// MustDir is ParseDir that panics on unknown input.
func MustDir(c byte) Dir {
	d, ok := ParseDir(c)
	if !ok {
		panic(fmt.Sprintf("geom: unknown direction %q", c))
	}
	return d
}

// Pose is a position plus heading: the classic "walker" state. It is
// comparable, so it works as a visited-set key.
type Pose struct {
	Pos Point
	Dir Dir
}

func (p Pose) Forward(n int) Pose { return Pose{p.Pos.Move(p.Dir, n), p.Dir} }
func (p Pose) TurnRight() Pose    { return Pose{p.Pos, p.Dir.Right()} }
func (p Pose) TurnLeft() Pose     { return Pose{p.Pos, p.Dir.Left()} }
func (p Pose) Reverse() Pose      { return Pose{p.Pos, p.Dir.Opposite()} }
func (p Pose) Ahead() Point       { return p.Pos.Step(p.Dir) }
func (p Pose) String() string     { return fmt.Sprintf("%v facing %v", p.Pos, p.Dir) }

// Point3 is a 3D integer coordinate.
type Point3 struct{ X, Y, Z int }

func (p Point3) Add(q Point3) Point3 { return Point3{p.X + q.X, p.Y + q.Y, p.Z + q.Z} }
func (p Point3) Sub(q Point3) Point3 { return Point3{p.X - q.X, p.Y - q.Y, p.Z - q.Z} }
func (p Point3) Manhattan(q Point3) int {
	return abs(p.X-q.X) + abs(p.Y-q.Y) + abs(p.Z-q.Z)
}

// DistSq returns the squared Euclidean distance; compare these instead of
// taking square roots.
func (p Point3) DistSq(q Point3) int {
	d := p.Sub(q)
	return d.X*d.X + d.Y*d.Y + d.Z*d.Z
}

// Neighbors6 yields the six face-adjacent neighbours.
func (p Point3) Neighbors6() iter.Seq[Point3] {
	return func(yield func(Point3) bool) {
		for _, d := range [6]Point3{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
			if !yield(p.Add(d)) {
				return
			}
		}
	}
}

func (p Point3) String() string { return fmt.Sprintf("(%d,%d,%d)", p.X, p.Y, p.Z) }

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
