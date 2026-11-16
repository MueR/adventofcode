// Package parse turns puzzle input text into values. Helpers panic on
// malformed input: in a puzzle that's a bug you want to see immediately.
package parse

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	reSigned   = regexp.MustCompile(`-?\d+`)
	reUnsigned = regexp.MustCompile(`\d+`)
)

// Lines splits input into lines.
func Lines(input string) []string {
	return strings.Split(input, "\n")
}

// Sections splits input on blank lines.
func Sections(input string) []string {
	return strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n\n")
}

// Int converts s (surrounding spaces allowed) to an int, panicking on failure.
func Int(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(fmt.Sprintf("parse: %v", err))
	}
	return n
}

// Ints extracts every integer from s, ignoring everything else, signs
// included: "x=-3, y=12" gives [-3 12]. Beware ranges: "3-5" gives [3 -5];
// use UInts for those.
func Ints(s string) []int { return extract(reSigned, s) }

// UInts extracts every run of digits from s, ignoring minus signs: "3-5" gives [3 5].
func UInts(s string) []int { return extract(reUnsigned, s) }

func extract(re *regexp.Regexp, s string) []int {
	matches := re.FindAllString(s, -1)
	out := make([]int, len(matches))
	for i, m := range matches {
		out[i], _ = strconv.Atoi(m)
	}
	return out
}

// IntLines applies Ints to every line.
func IntLines(input string) [][]int {
	lines := Lines(input)
	out := make([][]int, len(lines))
	for i, l := range lines {
		out[i] = Ints(l)
	}
	return out
}

// Digits returns the single-digit values of s, skipping non-digits: "1a23" gives [1 2 3].
func Digits(s string) []int {
	out := make([]int, 0, len(s))
	for i := range len(s) {
		if IsDigit(s[i]) {
			out = append(out, int(s[i]-'0'))
		}
	}
	return out
}

// IsDigit reports whether c is an ASCII digit.
func IsDigit(c byte) bool { return c >= '0' && c <= '9' }

// Cut splits s around the first sep, panicking when sep is missing:
// `name, rest := parse.Cut(line, ": ")`.
func Cut(s, sep string) (before, after string) {
	before, after, ok := strings.Cut(s, sep)
	if !ok {
		panic(fmt.Sprintf("parse: %q not found in %q", sep, s))
	}
	return before, after
}
