package search

import (
	"iter"
	"testing"

	"github.com/MueR/adventofcode/pkg/geom"
	"github.com/MueR/adventofcode/pkg/grid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const maze = `S.#.....
.##.###.
....#...
.####.#.
......#E`

func open(g *grid.Grid[byte]) func(geom.Point) iter.Seq[geom.Point] {
	return func(p geom.Point) iter.Seq[geom.Point] {
		return func(yield func(geom.Point) bool) {
			for q, c := range g.Neighbors4(p) {
				if c != '#' && !yield(q) {
					return
				}
			}
		}
	}
}

func TestBFS(t *testing.T) {
	g := grid.Parse(maze)
	start, _ := grid.Find(g, 'S')
	end, _ := grid.Find(g, 'E')

	r := BFS(start, open(g), func(p geom.Point) bool { return p == end })
	require.True(t, r.OK)
	assert.Equal(t, 15, r.Cost())

	path := r.Path(end)
	require.Len(t, path, 16)
	assert.Equal(t, start, path[0])
	assert.Equal(t, end, path[len(path)-1])
	for i := 1; i < len(path); i++ {
		assert.Equal(t, 1, path[i].Manhattan(path[i-1]), "path must be contiguous")
	}

	flood := BFS(start, open(g), nil)
	assert.False(t, flood.OK)
	assert.Equal(t, -1, flood.Cost())
	assert.Equal(t, 15, flood.Dist[end])
	assert.Equal(t, grid.Count(g, '.')+2, len(flood.Dist), "every open cell reached")
}

func TestBFSMulti(t *testing.T) {
	g := grid.Parse(maze)
	r := BFSMulti([]geom.Point{geom.P(0, 0), geom.P(7, 4)}, open(g), nil)
	assert.Equal(t, 0, r.Dist[geom.P(7, 4)])
	assert.Equal(t, 1, r.Dist[geom.P(7, 3)])
}

func TestDijkstraAndAStar(t *testing.T) {
	g := grid.Parse(maze)
	start, _ := grid.Find(g, 'S')
	end, _ := grid.Find(g, 'E')
	isEnd := func(p geom.Point) bool { return p == end }

	d := Dijkstra(start, Unweighted(open(g)), isEnd)
	a := AStar(start, Unweighted(open(g)), isEnd, func(p geom.Point) int { return p.Manhattan(end) })
	assert.Equal(t, 15, d.Cost())
	assert.Equal(t, 15, a.Cost())
	assert.Less(t, len(a.Dist), len(d.Dist)+1, "A* settles no more nodes than Dijkstra")

	// Weighted: walking forward costs 1, turning costs 1000 (the reindeer maze).
	turnsCost := func(p geom.Pose) iter.Seq2[geom.Pose, int] {
		return func(yield func(geom.Pose, int) bool) {
			if c, ok := g.At(p.Ahead()); ok && c != '#' && !yield(p.Forward(1), 1) {
				return
			}
			if !yield(p.TurnLeft(), 1000) {
				return
			}
			yield(p.TurnRight(), 1000)
		}
	}
	w := Dijkstra(geom.Pose{Pos: start, Dir: geom.Right}, turnsCost, func(p geom.Pose) bool { return p.Pos == end })
	require.True(t, w.OK)
	assert.Equal(t, 5015, w.Cost(), "15 steps with 5 turns")
}

func TestCycle(t *testing.T) {
	// 0,1,2,3,4,2,3,4,... : tail of 2, cycle of 3.
	step := func(n int) int {
		if n == 4 {
			return 2
		}
		return n + 1
	}
	id := func(n int) int { return n }
	mu, lambda := FindCycle(0, step, id)
	assert.Equal(t, 2, mu)
	assert.Equal(t, 3, lambda)

	for _, n := range []int{0, 1, 2, 5, 7, 1_000_000_000} {
		want := n
		if n >= 2 {
			want = 2 + (n-2)%3
		}
		assert.Equal(t, want, Nth(0, step, id, n), "state after %d steps", n)
	}
}
