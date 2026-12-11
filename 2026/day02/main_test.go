package main

import (
	"os"
	"testing"
	"time"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/aoc/aoctest"
	"github.com/MueR/adventofcode/pkg/parse"
)

var example = `obbvb`

func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, 16),
		aoctest.Example(`vbgyor`, 30),
		aoctest.Example(`vvvvvv`, 35),
		aoctest.Input(3756), // fill in once solved
	)
}

func TestPart2(t *testing.T) {
	aoctest.Run(t, part2,
		aoctest.Example(`rybryb`, 32),
		aoctest.Example(`vrvbvg`, 33),
		aoctest.Example(`groovyyoyo`, 55),
		aoctest.Example(`roygbvroygbvroygbv`, 103),
		aoctest.Input(6247),
	)
}

func TestChallenge(t *testing.T) {
	b, err := os.ReadFile("aoc-2026-day-02-challenge-1.txt")
	if err != nil {
		t.Skip(err)
	}
	lines := parse.Lines(aoc.Trim(string(b)))

	start := time.Now()
	sum1 := 0
	for _, l := range lines {
		sum1 += part1(nil, l).(int)
	}
	took1 := time.Since(start)

	start = time.Now()
	sum2 := 0
	for _, l := range lines {
		sum2 += part2(nil, l).(int)
	}
	took2 := time.Since(start)

	t.Logf("%d challenges", len(lines))
	t.Logf("Part 1: %d  (%v)", sum1, took1)
	t.Logf("Part 2: %d  (%v)", sum2, took2)
	t.Logf("Total: %v", took1+took2)
}
