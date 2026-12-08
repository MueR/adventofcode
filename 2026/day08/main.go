package main

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"sort"
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	p := parsePuzzle(input)
	pass := p.password(p.start, p.length)
	sum := sha256.Sum256([]byte(pass))
	ctx.Logf("Sha part 1: %s", hex.EncodeToString(sum[:]))
	return pass
}

func part2(ctx *aoc.Ctx, input string) any {
	p := parsePuzzle(input)
	pass := p.password(p.start+100_000_000_000_000, p.length)
	sum := sha256.Sum256([]byte(pass))
	ctx.Logf("Sha part 2: %s", hex.EncodeToString(sum[:]))
	return pass
}

type puzzle struct {
	seed          string
	start, length int
}

func parsePuzzle(input string) puzzle {
	var p puzzle
	for _, line := range parse.Lines(input) {
		key, val := parse.Cut(line, ": ")
		switch key {
		case "Seed":
			p.seed = val
		case "Password start":
			p.start = parse.Int(val)
		case "Password length":
			p.length = parse.Int(val)
		}
	}
	return p
}

func (p puzzle) password(start, length int) string {
	var b strings.Builder
	for i := range length {
		b.WriteByte(p.letter(start - 1 + i))
	}
	return b.String()
}

func (p puzzle) letter(i int) byte {
	s := len(p.seed)
	for i >= s {
		n := sort.Search(int(math.Sqrt(2*float64(i)))+2, func(n int) bool { return s+n*(n+1)/2 > i })
		k := i - (s + (n-1)*n/2)
		i = 2*n - 2 - k
	}
	return p.seed[i]
}
