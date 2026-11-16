package main

import (
	"cmp"
	"slices"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

type idRange struct{ start, end int }

// part1 counts the available ingredient IDs that fall in a fresh range.
func part1(ctx *aoc.Ctx, input string) any {
	ranges, ids := parseInput(input)
	fresh, cur := 0, 0
	for _, id := range ids { // both sorted: walk them together
		for cur < len(ranges) && ranges[cur].end < id {
			cur++
		}
		if cur == len(ranges) {
			break
		}
		if ranges[cur].start <= id {
			fresh++
		}
	}
	return fresh
}

// part2 counts every ID covered by the (overlapping) fresh ranges.
func part2(ctx *aoc.Ctx, input string) any {
	ranges, _ := parseInput(input)
	total, highest := 0, 0
	for _, r := range ranges {
		switch {
		case r.end <= highest:
			continue
		case r.start <= highest:
			total += r.end - highest
		default:
			total += r.end - r.start + 1
		}
		highest = r.end
	}
	return total
}

// parseInput returns the fresh ranges sorted by start (then end) and the
// available IDs sorted ascending.
func parseInput(input string) (ranges []idRange, ids []int) {
	sections := parse.Sections(input)
	for _, line := range parse.Lines(sections[0]) {
		b := parse.UInts(line)
		ranges = append(ranges, idRange{b[0], b[1]})
	}
	slices.SortFunc(ranges, func(a, b idRange) int {
		return cmp.Or(cmp.Compare(a.start, b.start), cmp.Compare(a.end, b.end))
	})
	ids = parse.UInts(sections[1])
	slices.Sort(ids)
	return ranges, ids
}
