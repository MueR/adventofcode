package main

import (
	"fmt"
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/maths"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any { return process(ctx, input).stops }

func part2(ctx *aoc.Ctx, input string) any { return process(ctx, input).passes }

type solution struct{ stops, passes int }

func process(ctx *aoc.Ctx, input string) (s solution) {
	dial := 50
	lines := parse.Lines(input)
	for i, line := range lines {
		inc := parse.Int(line[1:])
		switch line[0] {
		case 'L':
			if dial > 0 && dial-inc <= 0 {
				s.passes++
			}
			dial -= inc
		case 'R':
			if dial < 0 && dial+inc >= 0 {
				s.passes++
			}
			dial += inc
		}
		s.passes += maths.Abs(dial / 100)
		dial %= 100
		if dial == 0 {
			s.stops++
		}
		ctx.Progress(i+1, len(lines))
		ctx.FrameFunc(func() string { return renderDial(maths.Mod(dial, 100), line) })
	}
	ctx.Logf("dial ends at %d", dial)
	return s
}

// renderDial draws the dial position as a ruler, for the TUI visualization.
func renderDial(pos int, move string) string {
	ruler := []rune(strings.Repeat("·", 100))
	for i := 0; i < 100; i += 10 {
		ruler[i] = '|'
	}
	ruler[pos] = '▲'
	return fmt.Sprintf("dial %2d  after %s\n%s", pos, move, string(ruler))
}
