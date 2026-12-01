package main

import (
	"cmp"
	"slices"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	lines := parse.Lines(input)
	set := freq(lines)

	return set[0] * set[1] * set[2]
}

func part2(ctx *aoc.Ctx, input string) any {
	lines := parse.Lines(input)
	set := freq(lines)
	l := len(set) - 1

	return set[l] * set[l-1] * set[l-2]
}

func freq(input []string) []int {
	count := map[int]int{}
	var uniq []int
	for _, n := range input {
		i := parse.Int(n)
		if _, ok := count[i]; !ok {
			uniq = append(uniq, i)
		}
		count[i]++
	}

	slices.SortFunc(uniq, func(a, b int) int {
		return cmp.Compare(count[b], count[a])
	})

	return uniq
}
