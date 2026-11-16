package main

import (
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/maths"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

// part1 reads each problem's numbers row by row: column i of every line holds
// the operands, the last line the operators.
func part1(ctx *aoc.Ctx, input string) any {
	lines := parse.Lines(input)
	ops := strings.Fields(lines[len(lines)-1])
	operands := make([][]int, len(ops))
	for _, l := range lines[:len(lines)-1] {
		for i, n := range parse.UInts(l) {
			operands[i] = append(operands[i], n)
		}
	}
	total := 0
	for i, op := range ops {
		total += apply(op[0], operands[i])
	}
	return total
}

// part2 reads cephalopod math: right to left, one number per column (digits
// top to bottom). The operator sits under the leftmost column of a problem,
// and a blank column separates problems.
func part2(ctx *aoc.Ctx, input string) any {
	lines := parse.Lines(input) // trailing spaces matter: lines are not trimmed
	width := 0
	for _, l := range lines {
		width = max(width, len(l))
	}
	total := 0
	var numbers []int
	for x := width - 1; x >= 0; x-- {
		var digits strings.Builder
		var op byte
		for _, l := range lines {
			if x >= len(l) {
				continue
			}
			switch c := l[x]; c {
			case '+', '*':
				op = c
			default:
				digits.WriteByte(c)
			}
		}
		// Digits are read top to bottom skipping blanks: a shorter number in
		// the middle leaves a gap ("4 1" is 41).
		if s := strings.ReplaceAll(digits.String(), " ", ""); s != "" {
			numbers = append(numbers, parse.Int(s))
		}
		if op != 0 {
			total += apply(op, numbers)
			numbers = nil
			x-- // skip the blank separator column
		}
	}
	return total
}

func apply(op byte, numbers []int) int {
	if op == '*' {
		return maths.Product(numbers...)
	}
	return maths.Sum(numbers...)
}
