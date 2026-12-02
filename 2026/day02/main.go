package main

import (
	"bytes"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
)

var waypoints = []byte{'r', 'o', 'y', 'g', 'b', 'v'}

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	lines := parse.Lines(input)
	instructions := []byte(lines[0])

	td := 0
	li := waypoints[0]
	for _, instruction := range instructions {
		td += distance(li, instruction)
		li = instruction
	}
	return td
}

func part2(ctx *aoc.Ctx, input string) any {
	lines := parse.Lines(input)
	instructions := []byte(lines[0])
	arr := count(instructions)

	maxDist := 0
	steps := 0
	pos := 0

	for steps < len(instructions) {
		maxSteps := 0
		var mw = -1
		for i := range arr {
			if arr[i] == 0 {
				continue
			}
			dst := distance(waypoints[pos], waypoints[i])

			if dst > maxSteps {
				maxSteps = dst
				mw = i
			}
		}

		arr[mw]--
		maxDist += maxSteps
		pos = (pos + maxSteps) % len(waypoints)
		steps++
	}

	return maxDist
}

func distance(current byte, destination byte) int {
	currentPos := bytes.IndexByte(waypoints, current)
	destPos := bytes.IndexByte(waypoints, destination)
	if destPos > currentPos {
		return destPos - currentPos
	} else {
		return len(waypoints) + (destPos - currentPos)
	}
}

func count(instructions []byte) []int {
	var ret = make([]int, len(instructions))
	for _, instruction := range instructions {
		idx := bytes.IndexByte(waypoints, instruction)
		ret[idx]++
	}
	return ret
}
