package main

import (
	"strings"

	"github.com/MueR/adventofcode/aoc"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	total := 0
	for _, line := range strings.Split(input, "\n") {
		total += pattern(line)
	}
	return total
}

func part2(ctx *aoc.Ctx, input string) any {
	return pattern(strings.ReplaceAll(input, "\n", ""))
}

func pattern(barcode string) int {
	n := len(barcode)

	for l := 1; l < n; l++ {
		valid := true
		for p := 0; p < l; p++ {
			resolved := byte('?')
			for i := p; i < n; i += l {
				char := barcode[i]
				if char != '?' {
					if resolved == '?' {
						resolved = char
					} else if resolved != char {
						valid = false
						break
					}
				}
			}
			if !valid {
				break
			}
		}
		if valid {
			return l
		}
	}

	return n
}
