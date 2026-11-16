package main

import (
	"strconv"
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

// part1 sums the IDs made of one sequence repeated twice (e.g. 6464).
func part1(ctx *aoc.Ctx, input string) any {
	return sumInvalid(ctx, input, func(s string) bool {
		return s[:len(s)/2] == s[len(s)/2:]
	})
}

// part2 sums the IDs made of any sequence repeated at least twice (e.g. 121212):
// s is such a repetition exactly when it occurs inside (s+s) minus its ends.
func part2(ctx *aoc.Ctx, input string) any {
	return sumInvalid(ctx, input, func(s string) bool {
		return strings.Contains((s + s)[1:2*len(s)-1], s)
	})
}

func sumInvalid(ctx *aoc.Ctx, input string, invalid func(string) bool) (sum int) {
	ranges := strings.Split(input, ",")
	for i, r := range ranges {
		bounds := parse.UInts(r)
		for id := bounds[0]; id <= bounds[1]; id++ {
			if invalid(strconv.Itoa(id)) {
				sum += id
			}
		}
		ctx.Progress(i+1, len(ranges))
	}
	return sum
}
