package main

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"slices"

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

const maxPrefix = 1 << 16

func (p puzzle) password(start, length int) string {
	dst := make([]byte, length)
	p.fill(dst, start-1, p.prefix(min(maxPrefix, length)))
	return string(dst)
}

func (p puzzle) prefix(n int) []byte {
	b := make([]byte, len(p.seed), max(n, len(p.seed))+int(math.Sqrt(2*float64(n)))+2)
	copy(b, p.seed)
	for step := 1; len(b) < n; step++ {
		for i := 2*step - 2; i >= step-1; i-- {
			b = append(b, b[i])
		}
	}
	return b
}

func (p puzzle) fill(dst []byte, lo int, prefix []byte) {
	for len(dst) > 0 {
		if lo+len(dst) <= len(prefix) {
			copy(dst, prefix[lo:])
			return
		}
		if lo < len(prefix) {
			n := copy(dst, prefix[lo:])
			dst, lo = dst[n:], lo+n
			continue
		}
		n := p.step(lo)
		blockStart := len(p.seed) + (n-1)*n/2
		k0 := lo - blockStart
		k1 := min(n, k0+len(dst))
		seg := dst[:k1-k0]
		p.fill(seg, 2*n-1-k1, prefix)
		slices.Reverse(seg)
		dst, lo = dst[len(seg):], lo+len(seg)
	}
}

func (p puzzle) step(i int) int {
	t := i - len(p.seed)
	n := int((math.Sqrt(8*float64(t)+1) - 1) / 2)
	for n*(n+1)/2 > t {
		n--
	}
	for (n+1)*(n+2)/2 <= t {
		n++
	}
	return n + 1
}
