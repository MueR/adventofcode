package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/MueR/adventofcode/aoc"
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
				ctx.FrameFunc(func() string {
					return render(m, mod, total, i, i+j, i+mod*j, i+mod*j+j)
				})
			}
		}
	}

	return total
}

func part2(ctx *aoc.Ctx, input string) any {
	t, m := parseInput(input)
	total := 0
	mod := int(math.Sqrt(float64(len(t))))

	for i, p := range m {
		if !p {
			continue
		}
		r, c := i/mod, i%mod

		for j, q := range m {
			if !q || i == j {
				continue
			}

			r2, c2 := j/mod, j%mod

			dr, dc := r2-r, c2-c
			rr, rc := -dc, dr

			// ugly but works... just shut up.
			if r+rr >= 0 &&
				r+rr < mod &&
				c+rc >= 0 &&
				c+rc < mod &&
				r2+rr >= 0 &&
				r2+rr < mod &&
				c2+rc >= 0 &&
				c2+rc < mod &&
				m[(r+rr)*mod+(c+rc)] &&
				m[(r2+rr)*mod+(c2+rc)] {
				total++
				ctx.FrameFunc(func() string {
					return render(m, mod, total/4, i, j, (r+rr)*mod+(c+rc), (r2+rr)*mod+(c2+rc))
				})
			}
		}
	}

	return total / 4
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
