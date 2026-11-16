// Package aoctest runs a part against test cases. Import it from tests only.
//
//	func TestPart1(t *testing.T) {
//		aoctest.Run(t, part1,
//			aoctest.Example(example, 3),
//			aoctest.Input(1195),
//		)
//	}
package aoctest

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/MueR/adventofcode/aoc"
	"github.com/stretchr/testify/assert"
)

// Case is one input and its expected answer. Answers are compared as text,
// so an int64 result matches an int want.
type Case struct {
	Name    string
	Input   string // used as-is (after aoc.Trim); empty means the day's input.txt
	Example bool   // passed to the part as ctx.Example()
	Want    any    // nil skips the case: answer not known yet
}

// Example is a case for example input from the puzzle text.
func Example(input string, want any) Case {
	return Case{Name: "example", Input: input, Example: true, Want: want}
}

// Input is a case for the day's real input.txt, skipped when the file is
// missing (inputs are not committed) or want is nil (not solved yet).
func Input(want any) Case {
	return Case{Name: "input", Want: want}
}

// Run runs part against every case as a subtest.
func Run(t *testing.T, part aoc.Part, cases ...Case) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			if c.Want == nil {
				t.Skip("no expected answer yet")
			}
			input := c.Input
			if input == "" {
				b, err := os.ReadFile("input.txt")
				if errors.Is(err, os.ErrNotExist) {
					t.Skip("no input.txt")
				}
				if err != nil {
					t.Fatal(err)
				}
				input = string(b)
			}
			var ctx *aoc.Ctx
			if c.Example {
				ctx = aoc.Example()
			}
			got := part(ctx, aoc.Trim(input))
			assert.Equal(t, fmt.Sprint(c.Want), fmt.Sprint(got))
		})
	}
}
