package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// styles holds every style, built for the terminal's background.
type styles struct {
	dark bool

	text, dim, bold          lipgloss.Style
	gold, green, red, accent lipgloss.Style
	title                    lipgloss.Style
	cell, cellSel, cellLock  lipgloss.Style
	pane                     lipgloss.Style
	tab, tabActive           lipgloss.Style
	key                      lipgloss.Style
}

func newStyles(dark bool) styles {
	ld := lipgloss.LightDark(dark)
	var (
		fg     = ld(lipgloss.Color("#1f2328"), lipgloss.Color("#cccccc"))
		dim    = ld(lipgloss.Color("#8c959f"), lipgloss.Color("#666666"))
		gold   = ld(lipgloss.Color("#9a6700"), lipgloss.Color("#ffff66"))
		green  = ld(lipgloss.Color("#1a7f37"), lipgloss.Color("#00cc00"))
		red    = ld(lipgloss.Color("#cf222e"), lipgloss.Color("#ff5555"))
		accent = ld(lipgloss.Color("#0969da"), lipgloss.Color("#009900"))
		border = ld(lipgloss.Color("#d0d7de"), lipgloss.Color("#333340"))
	)
	s := styles{dark: dark}
	s.text = lipgloss.NewStyle().Foreground(fg)
	s.dim = lipgloss.NewStyle().Foreground(dim)
	s.bold = s.text.Bold(true)
	s.gold = lipgloss.NewStyle().Foreground(gold)
	s.green = lipgloss.NewStyle().Foreground(green)
	s.red = lipgloss.NewStyle().Foreground(red)
	s.accent = lipgloss.NewStyle().Foreground(accent)
	s.title = lipgloss.NewStyle().Foreground(green).Bold(true)
	s.cell = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(border).Padding(0, 1)
	s.cellSel = s.cell.BorderForeground(gold)
	s.cellLock = s.cell.BorderForeground(border)
	s.pane = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(border).Padding(0, 1)
	s.tab = lipgloss.NewStyle().Foreground(dim)
	s.tabActive = lipgloss.NewStyle().Foreground(gold).Bold(true).Underline(true)
	s.key = lipgloss.NewStyle().Foreground(gold)
	return s
}

// paneBox draws content in a bordered box of exactly w×h cells, truncating
// (never wrapping) lines so grids and frames keep their shape.
func (s styles) paneBox(content string, w, h int, title string) string {
	innerW, innerH := max(w-4, 1), max(h-2, 1) // border + padding
	lines := strings.Split(content, "\n")
	if title != "" {
		lines = append([]string{s.bold.Render(title)}, lines...)
	}
	return s.pane.Render(fit(strings.Join(lines, "\n"), innerW, innerH))
}

// fit truncates or pads every line to w cells and the block to h lines.
func fit(s string, w, h int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	for len(lines) < h {
		lines = append(lines, "")
	}
	for i, l := range lines {
		l = ansi.Truncate(l, w, "…")
		if pad := w - ansi.StringWidth(l); pad > 0 {
			l += strings.Repeat(" ", pad)
		}
		lines[i] = l
	}
	return strings.Join(lines, "\n")
}

// bar renders a progress bar of width w for cur/total.
func bar(cur, total, w int) string {
	if total <= 0 || w <= 0 {
		return ""
	}
	filled := min(w, cur*w/total)
	return strings.Repeat("█", filled) + strings.Repeat("░", w-filled)
}

// keyName names a key press like KeyPressMsg.String, but reports a shifted
// letter as the capital letter even when the terminal sends it as the
// lowercase key plus a shift modifier (some terminals do, e.g. with keyboard
// enhancements), so bindings like "R" work everywhere.
func keyName(k tea.KeyPressMsg) string {
	if k.Mod.Contains(tea.ModShift) && k.Code >= 'a' && k.Code <= 'z' &&
		(k.Text == "" || k.Text == string(k.Code)) {
		return strings.ToUpper(string(k.Code))
	}
	return k.String()
}

// keys renders a footer of key hints: pairs of key, description.
func (s styles) keys(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, s.key.Render(pairs[i])+" "+s.dim.Render(pairs[i+1]))
	}
	return strings.Join(parts, s.dim.Render("  ·  "))
}

// overlayLastLine replaces the last of h lines of content with line, used for
// transient status messages over the footer.
func overlayLastLine(content, line string, h int) string {
	lines := strings.Split(content, "\n")
	for len(lines) < h {
		lines = append(lines, "")
	}
	lines[h-1] = line
	return strings.Join(lines[:h], "\n")
}
