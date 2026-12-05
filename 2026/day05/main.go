package main

import (
	"strconv"
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	btns := parseButtons(strings.Split(input, " "))
	seen := map[int]bool{}
	search(btns, 0, 0, 3, func(v int) {
		seen[v] = true
	})
	sum := 0
	for v := range seen {
		sum += v
	}
	return sum
}

func part2(ctx *aoc.Ctx, input string) any {
	btns := parseButtons(strings.Split(input, " "))
	seen := map[int]bool{0: true}
	queue := []int{0}
	for len(queue) > 0 {
		display := queue[0]
		queue = queue[1:]
		for _, b := range btns {
			next := b.Press(display)
			if next > 9999 || seen[next] {
				continue
			}
			seen[next] = true
			queue = append(queue, next)
		}
	}
	sum := 0
	for v := range seen {
		sum += v
	}
	return sum
}

type Operation uint8

const (
	Add Operation = iota
	Multiply
	Divide
	Replace
	Octal
	Backspace
)

type Button struct {
	Value     uint8
	Replace   string
	Operation Operation
}

func (b Button) Press(display int) int {
	switch b.Operation {
	case Multiply:
		return display * int(b.Value)
	case Divide:
		return display / int(b.Value)
	case Replace:
		v, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(display), strconv.Itoa(int(b.Value)), b.Replace))
		return v
	case Octal:
		v, _ := strconv.Atoi(strconv.FormatInt(int64(display), 8))
		return v
	case Backspace:
		return display / 10
	default:
		return display*10 + int(b.Value)
	}
}

func parseButtons(buttons []string) []Button {
	retVal := make([]Button, len(buttons))
	for i, b := range buttons {
		btn := strings.Trim(b, "[]")
		switch true {
		case btn == "bksp":
			retVal[i] = Button{
				Operation: Backspace,
			}
		case btn == "oct":
			retVal[i] = Button{
				Operation: Octal,
			}
		case btn[0] == '*':
			retVal[i] = Button{
				Operation: Multiply,
				Value:     uint8(parse.Int(btn[1:])),
			}
		case btn[0] == '/':
			retVal[i] = Button{
				Operation: Divide,
				Value:     uint8(parse.Int(btn[1:])),
			}
		case strings.Contains(btn, "->"):
			v := strings.Split(btn, "->")
			retVal[i] = Button{
				Operation: Replace,
				Value:     uint8(parse.Int(v[0])),
				Replace:   v[1],
			}
		default:
			retVal[i] = Button{
				Operation: Add,
				Value:     uint8(parse.Int(btn)),
			}
		}
	}
	return retVal
}

func search(btns []Button, display, depth, maxDepth int, visit func(int)) {
	visit(display)
	if depth == maxDepth {
		return
	}
	for _, b := range btns {
		search(btns, b.Press(display), depth+1, maxDepth, visit)
	}
}
