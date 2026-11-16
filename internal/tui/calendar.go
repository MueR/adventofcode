package tui

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/MueR/adventofcode/internal/api"
	"github.com/MueR/adventofcode/internal/calendar"
	"github.com/MueR/adventofcode/internal/state"
)

// dayInfo is what the calendar knows about one day, from disk only.
type dayInfo struct {
	scaffolded bool
	hasInput   bool
	stars      int
	title      string
}

type calendarModel struct {
	year, sel int
	days      []dayInfo // index 0 = day 1
	cols      int       // grid columns at the current width, for up/down
}

func newCalendar(year, day int) calendarModel {
	return calendarModel{year: year, sel: day}
}

// load reads the status of every day of the year from the repo and the cache.
func (c *calendarModel) load(root string, client *api.Client, store *state.Store) {
	c.days = make([]dayInfo, calendar.Days(c.year))
	for i := range c.days {
		d := i + 1
		dir := filepath.Join(root, calendar.Dir(c.year, d))
		info := dayInfo{
			scaffolded: exists(filepath.Join(dir, "main.go")),
			hasInput:   exists(filepath.Join(dir, "input.txt")),
		}
		if p, ok := client.CachedPuzzle(c.year, d); ok {
			info.stars = len(p.Answers)
			// "Day 1: Secret Entrance" -> "Secret Entrance"
			_, title, found := strings.Cut(p.Title, ": ")
			if !found {
				title = p.Title
			}
			info.title = title
		}
		if store != nil {
			info.stars = max(info.stars, store.Stars(c.year, d))
		}
		c.days[i] = info
	}
	c.sel = min(max(c.sel, 1), len(c.days))
}

func (c *calendarModel) move(delta int) {
	c.sel = min(max(c.sel+delta, 1), len(c.days))
}

func (c calendarModel) stars() (got, total int) {
	for _, d := range c.days {
		got += d.stars
	}
	return got, 2 * len(c.days)
}

const cellW = 26 // outer width of a calendar cell

func (c *calendarModel) view(s styles, w, h int, now time.Time) string {
	got, total := c.stars()
	header := lipgloss.JoinHorizontal(lipgloss.Center,
		tree(s, now),
		"   ",
		lipgloss.JoinVertical(lipgloss.Left,
			s.title.Render(fmt.Sprintf("Advent of Code %d", c.year)),
			s.gold.Render(fmt.Sprintf("★ %d", got))+s.dim.Render(fmt.Sprintf(" / %d", total)),
			"",
			s.dim.Render(nextUnlock(c.year, now)),
		),
	)

	maxCols := 4
	if len(c.days) > 12 {
		maxCols = 5
	}
	c.cols = max(1, min(maxCols, (w-2)/cellW))
	var rows []string
	for start := 0; start < len(c.days); start += c.cols {
		var cells []string
		for i := start; i < min(start+c.cols, len(c.days)); i++ {
			cells = append(cells, c.cell(s, i+1, now))
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cells...))
	}
	grid := lipgloss.JoinVertical(lipgloss.Left, rows...)

	footer := s.keys("←↑↓→", "select", "enter", "open", "n", "scaffold", "[ ]", "year", "q", "quit")
	body := lipgloss.JoinVertical(lipgloss.Center, header, "", grid)
	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.Place(w, h-1, lipgloss.Center, lipgloss.Center, body),
		footer,
	)
}

func (c *calendarModel) cell(s styles, day int, now time.Time) string {
	info := c.days[day-1]
	unlocked := calendar.Unlocked(c.year, day, now)

	stars := s.gold.Render(strings.Repeat("★", info.stars)) + s.dim.Render(strings.Repeat("☆", 2-info.stars))
	head := fmt.Sprintf("%s  %s", s.bold.Render(fmt.Sprintf("Day %02d", day)), stars)

	var sub string
	switch {
	case !unlocked:
		left := calendar.Unlock(c.year, day).Sub(now)
		if left < 48*time.Hour {
			sub = s.dim.Render("🔒 " + countdown(left))
		} else {
			sub = s.dim.Render("🔒 locked")
		}
	case info.title != "":
		sub = s.text.Render(info.title)
	case info.scaffolded:
		sub = s.accent.Render("scaffolded")
	default:
		sub = s.dim.Render("not started")
	}
	if info.scaffolded && !info.hasInput && unlocked {
		sub = s.red.Render("no input — press n")
	}

	style := s.cell
	switch {
	case day == c.sel:
		style = s.cellSel
	case !unlocked:
		style = s.cellLock
	}
	return style.Render(fit(head+"\n"+sub, cellW-4, 2))
}

// tree draws a small tree whose ornaments twinkle every second.
func tree(s styles, now time.Time) string {
	r := rand.New(rand.NewPCG(uint64(now.Unix()), 7))
	ornament := func() string {
		switch r.IntN(4) {
		case 0:
			return s.red.Render("o")
		case 1:
			return s.gold.Render("*")
		case 2:
			return s.accent.Render("o")
		}
		return s.green.Render(".")
	}
	g := s.green.Render
	lines := []string{
		"    " + s.gold.Render("★"),
		"   " + g("/") + ornament() + g("\\"),
		"  " + g("/") + ornament() + g(".") + ornament() + g("\\"),
		" " + g("/") + ornament() + g(".") + ornament() + g(".") + ornament() + g("\\"),
		"    " + s.dim.Render("||"),
	}
	return strings.Join(lines, "\n")
}

func nextUnlock(year int, now time.Time) string {
	for d := 1; d <= calendar.Days(year); d++ {
		if u := calendar.Unlock(year, d); now.Before(u) {
			return fmt.Sprintf("day %d unlocks in %s", d, countdown(u.Sub(now)))
		}
	}
	if year == calendar.Latest(now) {
		return "all puzzles unlocked"
	}
	return ""
}

func countdown(d time.Duration) string {
	d = d.Round(time.Second)
	days := int(d.Hours()) / 24
	hms := fmt.Sprintf("%02d:%02d:%02d", int(d.Hours())%24, int(d.Minutes())%60, int(d.Seconds())%60)
	if days > 0 {
		return fmt.Sprintf("%dd %s", days, hms)
	}
	return hms
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
