package main

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

// Visualization for both parts: an alarm-clock style running total above a
// microwave panel, next to a map of 0-9999. One frame shows one value being
// expanded by the BFS: every button is pressed on it, and each lights up by
// what that press did. COOK lights up when the value turned up something new.

var (
	red      = lipgloss.Color("#ff3b30")
	ledOn    = lipgloss.NewStyle().Foreground(red)
	ledOff   = lipgloss.NewStyle().Foreground(lipgloss.Color("#3a1212"))
	caption  = lipgloss.NewStyle().Foreground(lipgloss.Color("#8a8f98"))
	panelBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#9aa0a6")).
			Padding(1, 2)
	screen = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#7dff6a")).
		Background(lipgloss.Color("#0b1a0b")).
		Bold(true).
		Padding(1, 2).
		Align(lipgloss.Right)
	// cookingScreen is the display glowing while the microwave runs.
	cookingScreen = screen.
			Foreground(lipgloss.Color("#ffc14d")).
			Background(lipgloss.Color("#3a2600"))
	button = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#5f6368")).
		Foreground(lipgloss.Color("#e8eaed")).
		Width(10).
		Align(lipgloss.Center)
	// outlined marks a button whose press reached an already found value.
	outlined = button.BorderForeground(red)
	pressed  = button.BorderForeground(red).
			Foreground(lipgloss.Color("#ffffff")).
			Background(lipgloss.Color("#c62828")).
			Bold(true)
)

const (
	buttonsPerRow = 3
	totalDigits   = 6 // unlit digit positions, like a real alarm clock
)

// sevenSegments lists the lit segments per digit:
//
//	 aaaa
//	f    b
//	 gggg
//	e    c
//	 dddd
var sevenSegments = [10]string{"abcdef", "bc", "abdeg", "abcdg", "bcfg", "acdfg", "acdefg", "abc", "abcdefg", "abcdfg"}

// bigNumber renders n in seven-segment digits, padded on the left with unlit
// digits up to totalDigits.
func bigNumber(n int) string {
	s := strconv.Itoa(n)
	if pad := totalDigits - len(s); pad > 0 {
		s = strings.Repeat(" ", pad) + s
	}
	rows := make([]strings.Builder, 7)
	for i, ch := range s {
		lit := ""
		if ch != ' ' {
			lit = sevenSegments[ch-'0']
		}
		seg := func(name byte, glyph string) string {
			if strings.IndexByte(lit, name) >= 0 {
				return ledOn.Render(glyph)
			}
			return ledOff.Render(glyph)
		}
		horizontal := func(name byte) string { return " " + seg(name, "████") + " " }
		vertical := func(left, right byte) string { return seg(left, "█") + "    " + seg(right, "█") }

		if i > 0 {
			for r := range rows {
				rows[r].WriteString("  ")
			}
		}
		rows[0].WriteString(horizontal('a'))
		rows[1].WriteString(vertical('f', 'b'))
		rows[2].WriteString(vertical('f', 'b'))
		rows[3].WriteString(horizontal('g'))
		rows[4].WriteString(vertical('e', 'c'))
		rows[5].WriteString(vertical('e', 'c'))
		rows[6].WriteString(horizontal('d'))
	}
	lines := make([]string, len(rows))
	for i := range rows {
		lines[i] = rows[i].String()
	}
	return strings.Join(lines, "\n")
}

// microwave draws the panel: screen, info lines, keypad and a full-width COOK
// button. keyStyle picks the style of each button by index.
func microwave(btns []Button, keyStyle func(i int) lipgloss.Style, cooking bool, scr lipgloss.Style, display int, info ...string) string {
	var rows, row []string
	for i, b := range btns {
		row = append(row, keyStyle(i).Render(b.Label))
		if len(row) == buttonsPerRow || i == len(btns)-1 {
			rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, row...))
			row = nil
		}
	}
	width := lipgloss.Width(rows[0])

	cook := button
	if cooking {
		cook = pressed
	}
	rows = append(rows, cook.Width(width).Render("▶  COOK  ◀"))

	parts := []string{scr.Width(width).Render(strconv.Itoa(display))}
	parts = append(parts, info...)
	parts = append(parts, "", lipgloss.JoinVertical(lipgloss.Left, rows...))
	return panelBox.Render(lipgloss.JoinVertical(lipgloss.Center, parts...))
}

// withTotal puts the alarm-clock total above body.
func withTotal(total int, body string) string {
	return lipgloss.JoinVertical(lipgloss.Center,
		caption.Render("SUM OF DISTINCT VALUES"),
		"",
		bigNumber(total),
		"",
		body,
	)
}

// pressOutcome is what pressing a button on the expanded value did.
type pressOutcome uint8

const (
	discovered  pressOutcome = iota // reached a value not seen before
	alreadySeen                     // reached a value found earlier
	tooBig                          // would exceed the display limit: no effect
)

// bfsState is everything one frame shows.
type bfsState struct {
	display  int            // value being expanded
	presses  int            // fewest presses that reach display
	maxPress int            // press limit, 0 for none
	limit    int            // largest value the display can show, 0 for no limit
	total    int            // running sum of distinct values found
	outcomes []pressOutcome // per button, what pressing it on display did
	found    []int          // every value found so far, in discovery order
	recent   int            // found[recent:] were discovered since the last frame
	queued   int            // values still waiting to be expanded
}

var (
	// noEffect marks a button whose press would overflow the display.
	noEffect = button.
			BorderForeground(lipgloss.Color("#3c4043")).
			Foreground(lipgloss.Color("#5f6368"))
	mapOld     = lipgloss.NewStyle().Foreground(lipgloss.Color("#7a1f1a"))
	mapCurrent = lipgloss.NewStyle().Foreground(lipgloss.Color("#7dff6a")).Bold(true)
	mapBox     = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#9aa0a6")).
			Padding(0, 1)
)

// renderBFS draws one part 2 frame: total, microwave and the map side by side.
func renderBFS(btns []Button, st bfsState) string {
	counts := map[pressOutcome]int{}
	for _, o := range st.outcomes {
		counts[o]++
	}
	keyStyle := func(i int) lipgloss.Style {
		switch st.outcomes[i] {
		case discovered:
			return pressed
		case alreadySeen:
			return outlined
		}
		return noEffect
	}
	scr := screen
	if counts[discovered] > 0 {
		scr = cookingScreen
	}
	presses := fmt.Sprintf("%d presses", st.presses)
	if st.maxPress > 0 {
		presses = fmt.Sprintf("presses %d/%d", st.presses, st.maxPress)
	}
	info := caption.Render(fmt.Sprintf("%s · %d found · %d queued", presses, len(st.found), st.queued))
	rest := fmt.Sprintf(" · %d seen", counts[alreadySeen])
	if st.limit > 0 {
		rest += fmt.Sprintf(" · %d over %d", counts[tooBig], st.limit)
	}
	status := ledOn.Render(fmt.Sprintf("+%d new", counts[discovered])) + caption.Render(rest)

	panel := microwave(btns, keyStyle, counts[discovered] > 0, scr, st.display, info, status)
	return withTotal(st.total, lipgloss.JoinHorizontal(lipgloss.Center, panel, "  ", valueMap(st)))
}

// valueMap draws 0-9999 as a 100×100 dot grid (row = value/100, column =
// value%100) in braille, 2×4 dots per character. Recently found values are
// bright, older ones dim, and the value being expanded is green. Values above
// 9999 (possible without a display limit) are left off.
func valueMap(st bfsState) string {
	const side, cols, rows = 100, 50, 25
	var bits [rows][cols]rune
	var class [rows][cols]int // 0 empty, 1 old, 2 recent, 3 current
	// braille dot bit for each position inside a 2×4 cell, indexed [y][x]
	dot := [4][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}
	mark := func(v, c int) {
		if v >= side*side {
			return
		}
		x, y := v%side, v/side
		bits[y/4][x/2] |= dot[y%4][x%2]
		class[y/4][x/2] = max(class[y/4][x/2], c)
	}
	for i, v := range st.found {
		if i >= st.recent {
			mark(v, 2)
		} else {
			mark(v, 1)
		}
	}
	mark(st.display, 3)

	styles := [4]lipgloss.Style{lipgloss.NewStyle(), mapOld, ledOn, mapCurrent}
	lines := make([]string, rows)
	for r := range rows {
		var b strings.Builder
		for c := 0; c < cols; {
			// one escape sequence per run of equally styled cells
			end := c
			var run []rune
			for end < cols && class[r][end] == class[r][c] {
				run = append(run, 0x2800+bits[r][end])
				end++
			}
			b.WriteString(styles[class[r][c]].Render(string(run)))
			c = end
		}
		lines[r] = b.String()
	}
	return mapBox.Render(lipgloss.JoinVertical(lipgloss.Left,
		caption.Render("0 … 9999, 100 per row"),
		strings.Join(lines, "\n"),
	))
}
