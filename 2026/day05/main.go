package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	btns := parseButtons(strings.Split(input, " "))
	seen := map[int]bool{}
	sum := 0
	search(btns, 0, nil, 3, func(v int, path []int) {
		path = slices.Clone(path) // search reuses path, so freeze it for the frames
		pressing := panelState{display: v, total: sum, path: path}
		ctx.FrameFunc(func() string { return renderPanel(btns, pressing) })

		isNew := !seen[v]
		if isNew {
			seen[v] = true
			sum += v
		}
		cooked := panelState{display: v, total: sum, path: path, cooking: true, isNew: isNew}
		ctx.FrameFunc(func() string { return renderPanel(btns, cooked) })
	})
	return sum
}

func part2(ctx *aoc.Ctx, input string) any {
	btns := parseButtons(strings.Split(input, " "))
	seen := map[int]bool{0: true}
	// found holds every value in discovery order and doubles as the BFS queue:
	// found[head] is the value being expanded. It only grows, so a frame can
	// keep a prefix of it without copying.
	found := []int{0}
	outcomes := make([]pressOutcome, len(btns))
	sum, recent := 0, 0
	for head := 0; head < len(found); head++ {
		display := found[head]
		for i, b := range btns {
			next := b.Press(display)
			switch {
			case next > 9999:
				outcomes[i] = tooBig // over four digits is a no-op
			case seen[next]:
				outcomes[i] = alreadySeen
			default:
				outcomes[i] = discovered
				seen[next] = true
				sum += next
				found = append(found, next)
			}
		}
		if head%bfsFrameEvery == 0 || head == len(found)-1 {
			st := bfsState{display, sum, slices.Clone(outcomes), found, recent, len(found) - head - 1}
			recent = len(found)
			ctx.FrameFunc(func() string { return renderBFS(btns, st) })
		}
	}
	return sum
}

// bfsFrameEvery sends a part 2 frame for every this many expanded values,
// keeping the animation around a minute.
const bfsFrameEvery = 5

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
	Label     string // as printed on the button, for the visualization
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
		retVal[i].Label = btn
	}
	return retVal
}

// search visits every display value reachable in at most maxDepth presses,
// along with the indices of the buttons pressed to get there.
func search(btns []Button, display int, path []int, maxDepth int, visit func(display int, path []int)) {
	visit(display, path)
	if len(path) == maxDepth {
		return
	}
	for i, b := range btns {
		search(btns, b.Press(display), append(path, i), maxDepth, visit)
	}
}
