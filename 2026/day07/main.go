package main

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	return solve(input).locate("SHOVEL")
}

func part2(ctx *aoc.Ctx, input string) any {
	return solve(input).locate("X")
}

type equation struct {
	coef map[int]*big.Rat // zeros removed
	rhs  [2]*big.Rat
}

type system struct {
	ids   map[string]int
	pivot map[int]*equation
	order []int
}

func solve(input string) *system {
	s := &system{ids: map[string]int{}, pivot: map[int]*equation{}}
	for _, line := range parse.Lines(input) {
		s.add(s.parse(line))
	}
	return s
}

func (s *system) id(name string) int {
	id, ok := s.ids[name]
	if !ok {
		id = len(s.ids)
		s.ids[name] = id
	}
	return id
}

func (s *system) parse(line string) *equation {
	name, rest := parse.Cut(line, " is ")
	e := &equation{coef: map[int]*big.Rat{}, rhs: [2]*big.Rat{new(big.Rat), new(big.Rat)}}
	term := func(name string, c int64) {
		id := s.id(name)
		if e.coef[id] == nil {
			e.coef[id] = new(big.Rat)
		}
		e.coef[id].Add(e.coef[id], big.NewRat(c, 1))
	}
	setRHS := func(xy string) {
		x, y := parse.Cut(xy, ",")
		e.rhs[0].SetInt64(int64(parse.Int(x)))
		e.rhs[1].SetInt64(int64(parse.Int(y)))
	}
	switch {
	case strings.HasPrefix(rest, "at "):
		term(name, 1)
		setRHS(rest[len("at "):])
	case strings.HasPrefix(rest, "between "):
		a, b := parse.Cut(rest[len("between "):], " and ")
		term(name, 2)
		term(a, -1)
		term(b, -1)
	default:
		off, a := parse.Cut(rest, " from ")
		term(name, 1)
		term(a, -1)
		setRHS(off)
	}
	e.prune()
	return e
}

func (e *equation) prune() {
	for id, c := range e.coef {
		if c.Sign() == 0 {
			delete(e.coef, id)
		}
	}
}

// subtract removes f times o from e.
func (e *equation) subtract(f *big.Rat, o *equation) {
	t := new(big.Rat)
	for id, c := range o.coef {
		if e.coef[id] == nil {
			e.coef[id] = new(big.Rat)
		}
		e.coef[id].Sub(e.coef[id], t.Mul(f, c))
	}
	for ax := range e.rhs {
		e.rhs[ax].Sub(e.rhs[ax], t.Mul(f, o.rhs[ax]))
	}
	e.prune()
}

func (s *system) add(e *equation) {
	for id := range e.coef {
		if p := s.pivot[id]; p != nil && e.coef[id] != nil {
			e.subtract(new(big.Rat).Set(e.coef[id]), p)
		}
	}
	if len(e.coef) == 0 {
		if e.rhs[0].Sign() != 0 || e.rhs[1].Sign() != 0 {
			panic("the instructions contradict each other")
		}
		return
	}
	p := -1
	for id := range e.coef {
		if p < 0 || id < p {
			p = id
		}
	}
	inv := new(big.Rat).Inv(e.coef[p])
	for _, c := range e.coef {
		c.Mul(c, inv)
	}
	for ax := range e.rhs {
		e.rhs[ax].Mul(e.rhs[ax], inv)
	}
	for _, q := range s.order {
		if c := s.pivot[q].coef[p]; c != nil {
			s.pivot[q].subtract(new(big.Rat).Set(c), e)
		}
	}
	s.pivot[p] = e
	s.order = append(s.order, p)
}

func (s *system) locate(name string) string {
	id, ok := s.ids[name]
	if !ok {
		panic(fmt.Sprintf("%s is never mentioned", name))
	}
	e := s.pivot[id]
	if e == nil || len(e.coef) != 1 {
		panic(fmt.Sprintf("the instructions don't pin down %s", name))
	}
	return e.rhs[0].RatString() + "," + e.rhs[1].RatString()
}
