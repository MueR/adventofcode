package main

import (
	"fmt"
	"iter"
	"math"
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/geom"
	"github.com/MueR/adventofcode/pkg/grid"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	t, m := parseInput(input)

	total := 0
	mod := int(math.Sqrt(float64(len(t))))

	for i, v := range m {
		if !v {
			continue
		}

		r, c := i/mod, i%mod

		for j := 1; j < mod; j++ {
			if r+j >= mod || c+j >= mod {
				continue
			}
			if m[i+j] && m[i+mod*j] && m[i+(mod*j)+j] {
				total++
				//ctx.FrameFunc(func() string {
				//	return render(m, mod, total, i, i+j, i+mod*j, i+mod*j+j)
				//})
			}
		}
	}

	return total
}

func part2(ctx *aoc.Ctx, input string) any {
	forest := grid.ParseFunc(input, func(cell byte) bool { return cell == '#' })
	trees, clearings := grid.FindAll(forest, true), grid.FindAll(forest, false)

	if len(trees) <= len(clearings) {
		return squaresBetweenTrees(forest, trees)
	}
	return squaresInFullForest(forest.W, forest.H) - squaresTouchingClearings(forest, clearings)
}

func squaresBetweenTrees(forest *grid.Grid[bool], trees []geom.Point) int {
	squares := 0
	for _, from := range trees {
		for _, to := range trees {
			edge := to.Sub(from)
			if !isLeadingEdge(edge) {
				continue
			}
			side := edge.RotateCW()
			if forest.Get(from.Add(side)) && forest.Get(to.Add(side)) {
				squares++
			}
		}
	}
	return squares
}

func isLeadingEdge(edge geom.Point) bool {
	return edge.X > 0 && edge.Y >= 0
}

func squaresInFullForest(width, height int) int {
	squares := 0
	for boxSize := 1; boxSize < min(width, height); boxSize++ {
		boxPositions := (width - boxSize) * (height - boxSize)
		tiltsPerBox := boxSize
		squares += boxPositions * tiltsPerBox
	}
	return squares
}

func squaresTouchingClearings(forest *grid.Grid[bool], clearings []geom.Point) int {
	countedOncePerClearingCorner := 0
	for _, clearing := range clearings {
		countedOncePerClearingCorner += squaresWithCorner(forest, clearing)
	}

	countedTooOften := 0
	for i, first := range clearings {
		for _, second := range clearings[i+1:] {
			for square := range squaresThrough(first, second) {
				countedTooOften += extraCountsOf(forest, square, first, second)
			}
		}
	}

	return countedOncePerClearingCorner - countedTooOften
}

func squaresWithCorner(forest *grid.Grid[bool], corner geom.Point) int {
	squares := 0
	for edgeX := -forest.W; edgeX <= forest.W; edgeX++ {
		lowestEdgeY, highestEdgeY := edgeYsKeepingInside(forest,
			cornerTrack{start: corner.Add(geom.P(edgeX, 0)), perEdgeY: geom.P(0, 1)},
			cornerTrack{start: corner.Add(geom.P(edgeX, edgeX)), perEdgeY: geom.P(-1, 1)},
			cornerTrack{start: corner.Add(geom.P(0, edgeX)), perEdgeY: geom.P(-1, 0)},
		)
		squares += max(0, highestEdgeY-lowestEdgeY+1)

		zeroEdgeIncluded := edgeX == 0 && lowestEdgeY <= 0 && 0 <= highestEdgeY
		if zeroEdgeIncluded {
			squares--
		}
	}
	return squares
}

type cornerTrack struct {
	start    geom.Point
	perEdgeY geom.Point
}

func edgeYsKeepingInside(forest *grid.Grid[bool], tracks ...cornerTrack) (lowest, highest int) {
	lowest, highest = math.MinInt, math.MaxInt
	for _, track := range tracks {
		for _, axis := range []struct{ start, step, size int }{
			{track.start.X, track.perEdgeY.X, forest.W},
			{track.start.Y, track.perEdgeY.Y, forest.H},
		} {
			switch axis.step {
			case 0:
				if axis.start < 0 || axis.start >= axis.size {
					return 0, -1
				}
			case 1:
				lowest, highest = max(lowest, -axis.start), min(highest, axis.size-1-axis.start)
			case -1:
				lowest, highest = max(lowest, axis.start-axis.size+1), min(highest, axis.start)
			}
		}
	}
	return lowest, highest
}

func squaresThrough(first, second geom.Point) iter.Seq[[4]geom.Point] {
	return func(yield func([4]geom.Point) bool) {
		edge := second.Sub(first)
		side := edge.RotateCW()
		if !yield([4]geom.Point{first, second, second.Add(side), first.Add(side)}) ||
			!yield([4]geom.Point{first, second, second.Sub(side), first.Sub(side)}) {
			return
		}

		diagonalCornersOnGrid := (edge.X+edge.Y)%2 == 0
		if diagonalCornersOnGrid {
			oneCorner := first.Add(geom.P((edge.X+side.X)/2, (edge.Y+side.Y)/2))
			otherCorner := first.Add(geom.P((edge.X-side.X)/2, (edge.Y-side.Y)/2))
			yield([4]geom.Point{first, oneCorner, second, otherCorner})
		}
	}
}

func extraCountsOf(forest *grid.Grid[bool], square [4]geom.Point, first, second geom.Point) int {
	clearingCorners := 0
	for _, corner := range square {
		isTree, inForest := forest.At(corner)
		if !inForest {
			return 0
		}
		if isTree {
			continue
		}
		clearingCorners++

		earlierClearingPairExists := corner != first && corner != second && readingOrderBefore(corner, second)
		if earlierClearingPairExists {
			return 0
		}
	}
	return clearingCorners - 1
}

func readingOrderBefore(a, b geom.Point) bool {
	return a.Y < b.Y || (a.Y == b.Y && a.X < b.X)
}

func render(m []bool, mod, total int, corners ...int) string {
	g := []rune(strings.Repeat("·", len(m)))
	for i, v := range m {
		if v {
			g[i] = '#'
		}
	}
	for _, i := range corners {
		g[i] = '█'
	}
	var b strings.Builder
	fmt.Fprintf(&b, "squares: %d\n", total)
	for r := 0; r < len(m); r += mod {
		b.WriteString(string(g[r : r+mod]))
		b.WriteByte('\n')
	}
	return b.String()
}

func parseInput(input string) (string, []bool) {
	t := strings.ReplaceAll(input, "\n", "")
	m := make([]bool, len(t))
	for i, c := range t {
		m[i] = c == '#'
	}
	return t, m
}
