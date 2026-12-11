package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

const item = 2026

func part1(ctx *aoc.Ctx, input string) any {
	return run(program(input), item)
}

func part2(ctx *aoc.Ctx, input string) any {
	prog := program(input)
	set, spare := []span{{item, item}}, []span(nil)
	for _, p := range slices.Backward(prog) {
		set, spare = p.preimage(set, spare), set
	}
	count := 0
	for _, r := range set {
		count += r.hi - r.lo + 1
	}
	return count
}

type span struct{ lo, hi int }

func (a span) clip(b span) (span, bool) {
	s := span{max(a.lo, b.lo), min(a.hi, b.hi)}
	return s, s.lo <= s.hi
}

func (in instr) guard() (guard, rest span, ok bool) {
	switch in.cond {
	case '<':
		return span{math.MinInt, in.y - 1}, span{in.y, math.MaxInt}, true
	case '>':
		return span{in.y + 1, math.MaxInt}, span{math.MinInt, in.y}, true
	}
	return span{math.MinInt, math.MaxInt}, span{}, false
}

func (in instr) preimage(set, out []span) []span {
	out = slices.Grow(out[:0], 2*len(set))
	g, rest, passes := in.guard()
	n := len(set)

	back := func(i int) (span, int) {
		for ; i < n; i++ {
			var b span
			if in.neg {
				r := set[n-1-i]
				b = span{in.x - r.hi, in.x - r.lo}
			} else {
				r := set[i]
				b = span{r.lo - in.x, r.hi - in.x}
			}
			if s, ok := b.clip(g); ok {
				return s, i
			}
		}
		return span{}, n
	}

	pass := func(j int) (span, int) {
		for ; passes && j < n; j++ {
			if s, ok := set[j].clip(rest); ok {
				return s, j
			}
		}
		return span{}, n
	}

	emit := func(s span) {
		if k := len(out) - 1; k >= 0 && s.lo <= out[k].hi+1 {
			out[k].hi = max(out[k].hi, s.hi)
			return
		}
		out = append(out, s)
	}

	b, i := back(0)
	p, j := pass(0)
	for i < n || j < n {
		if j == n || (i < n && b.lo < p.lo) {
			emit(b)
			b, i = back(i + 1)
		} else {
			emit(p)
			p, j = pass(j + 1)
		}
	}
	return out
}

type instr struct {
	neg  bool
	x    int
	cond byte
	y    int
}

func (in instr) applies(acc int) bool {
	switch in.cond {
	case '<':
		return acc < in.y
	case '>':
		return acc > in.y
	}
	return true
}

func (in instr) apply(acc int) int {
	if !in.applies(acc) {
		return acc
	}
	if in.neg {
		return in.x - acc
	}
	return acc + in.x
}

func run(prog []instr, acc int) int {
	for _, in := range prog {
		acc = in.apply(acc)
	}
	return acc
}

func program(input string) []instr {
	var prog []instr
	for _, line := range parse.Lines(input) {
		var in instr
		var body, guard string
		if before, after, ok := strings.Cut(line, " if acc "); ok {
			body, guard = before, after
			if _, err := fmt.Sscanf(guard, "%c %d", &in.cond, &in.y); err != nil {
				panic(fmt.Sprintf("bad condition %q: %v", line, err))
			}
		} else {
			body = line
		}
		if _, err := fmt.Sscanf(body, "acc = acc + %d", &in.x); err != nil {
			if _, err := fmt.Sscanf(body, "acc = %d - acc", &in.x); err != nil {
				panic(fmt.Sprintf("bad instruction %q", line))
			}
			in.neg = true
		}
		prog = append(prog, in)
	}
	return prog
}
