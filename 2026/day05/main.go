package main

import (
	"slices"
	"strconv"
	"strings"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/pkg/parse"
	"github.com/MueR/adventofcode/pkg/search"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	return reachableSum(ctx, parseButtons(strings.Split(input, " ")), 3, 0, 1)
}

func part2(ctx *aoc.Ctx, input string) any {
	return reachableSum(ctx, parseButtons(strings.Split(input, " ")), 0, 9999, 5)
}

// reachableSum runs a BFS from 0 and sums every distinct value it reaches.
// maxPresses caps the number of presses (0: no cap). A press that would push
// the display above limit does nothing (0: no limit). When visualizing, a frame
// is sent for every frameEvery expanded values.
//
// BFS reaches each value with the fewest presses first, so expanding each
// value only once still respects the press cap.
func reachableSum(ctx *aoc.Ctx, btns []Button, maxPresses, limit, frameEvery int) int {
	f := search.NewFrontier(0)
	outcomes := make([]pressOutcome, len(btns))
	sum, recent, expanded := 0, 0, 0
	viz := ctx.Visualizing()
	for display, depth := range f.All() {
		expanded++
		if maxPresses > 0 && depth == maxPresses {
			continue // counted, but no presses left to go further
		}
		for i, b := range btns {
			next := b.Press(display)
			switch {
			case limit > 0 && next > limit:
				outcomes[i] = tooBig // doesn't fit on the display: no-op
			case !f.Add(display, next):
				outcomes[i] = alreadySeen
			default:
				outcomes[i] = discovered
				sum += next
			}
		}
		if viz && ((expanded-1)%frameEvery == 0 || f.Pending() == 0) {
			// Order only grows, so a frame keeps it without copying.
			found := f.Order()
			st := bfsState{
				display: display, presses: depth, maxPress: maxPresses, limit: limit,
				total: sum, outcomes: slices.Clone(outcomes),
				found: found, recent: recent, queued: f.Pending(),
			}
			recent = len(found)
			ctx.FrameFunc(func() string { return renderBFS(btns, st) })
		}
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
