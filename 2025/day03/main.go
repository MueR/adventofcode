package main

import (
	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any { return totalJoltage(input, 2) }

func part2(ctx *aoc.Ctx, input string) any { return totalJoltage(input, 12) }

func totalJoltage(input string, n int) (total int64) {
	for _, line := range parse.Lines(input) {
		total += joltage(parse.Digits(line), n)
	}
	return total
}

// joltage picks n batteries, in order, forming the largest number: each digit
// is the largest one that still leaves enough batteries for the rest.
func joltage(bank []int, n int) (j int64) {
	start := 0
	for picked := range n {
		best := 0
		for i := start; i <= len(bank)-n+picked; i++ {
			if bank[i] > best {
				best = bank[i]
				start = i + 1
			}
		}
		j = j*10 + int64(best)
	}
	return j
}
