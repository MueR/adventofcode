// Package tui is the Bubble Tea front end: a calendar of days and, per day, a
// cockpit with the puzzle text, run/test results and live visualization.
package tui

import (
	"context"
	"errors"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/MueR/adventofcode/internal/api"
	"github.com/MueR/adventofcode/internal/calendar"
	"github.com/MueR/adventofcode/internal/scaffold"
	"github.com/MueR/adventofcode/internal/state"
)

// Config starts the TUI.
type Config struct {
	Root      string
	Client    *api.Client
	State     *state.Store // nil disables submitting
	Year, Day int
	Open      bool // open the day directly instead of the calendar
}

// Run starts the TUI and blocks until the user quits.
func Run(cfg Config) error {
	_, err := tea.NewProgram(newApp(cfg)).Run()
	return err
}

type (
	tickMsg   time.Time
	statusMsg struct {
		text string
		err  bool
	}
	clearStatusMsg struct{ id int }
	fetchDoneMsg   struct {
		year, day int
		open      bool
		f         scaffold.Fetched
		err       error
	}
)

func status(text string, err bool) tea.Cmd {
	return func() tea.Msg { return statusMsg{text, err} }
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

type app struct {
	cfg Config
	st  styles
	now time.Time
	w   int
	h   int

	cal      calendarModel
	day      *dayModel // nil on the calendar screen
	fetching bool

	status    string
	statusErr bool
	statusID  int
}

func newApp(cfg Config) *app {
	a := &app{cfg: cfg, st: newStyles(true), now: time.Now(), cal: newCalendar(cfg.Year, cfg.Day)}
	a.cal.load(cfg.Root, cfg.Client, cfg.State)
	return a
}

func (a *app) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.RequestBackgroundColor, tick()}
	if a.cfg.Open {
		cmds = append(cmds, a.openDay(a.cfg.Year, a.cfg.Day))
	}
	return tea.Batch(cmds...)
}

func (a *app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
		if a.day != nil {
			a.day.resize(a.w, a.h, a.st)
		}
		return a, nil

	case tea.BackgroundColorMsg:
		a.st = newStyles(msg.IsDark())
		if a.day != nil {
			a.day.render(a.st)
		}
		return a, nil

	case tickMsg:
		a.now = time.Time(msg)
		if a.day != nil {
			a.day.now = a.now
		}
		return a, tick()

	case refetchMsg:
		return a, a.fetch(msg.year, msg.day, false)

	case statusMsg:
		a.status, a.statusErr = msg.text, msg.err
		a.statusID++
		id := a.statusID
		return a, tea.Tick(4*time.Second, func(time.Time) tea.Msg { return clearStatusMsg{id} })

	case clearStatusMsg:
		if msg.id == a.statusID {
			a.status = ""
		}
		return a, nil

	case fetchDoneMsg:
		return a, a.fetched(msg)

	case runUpdateMsg:
		if a.day == nil { // day closed: drain the killed run until it ends
			if !msg.ok {
				return a, nil
			}
			return a, waitRun(msg.id, msg.ch)
		}

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			a.closeDay()
			return a, tea.Quit
		}
		if a.day != nil && (a.day.confirm != nil || a.day.inputs != nil || a.day.full) {
			return a, a.day.update(msg) // dialogs and full screen take every key
		}
		if a.day != nil {
			switch keyName(msg) {
			case "esc", "q":
				a.closeDay()
				a.cal.load(a.cfg.Root, a.cfg.Client, a.cfg.State)
				return a, nil
			case "f":
				return a, a.fetch(a.day.year, a.day.day, false)
			}
			return a, a.day.update(msg)
		}
		return a, a.calendarKey(msg)
	}

	if a.day != nil {
		return a, a.day.update(msg)
	}
	return a, nil
}

func (a *app) calendarKey(msg tea.KeyPressMsg) tea.Cmd {
	c := &a.cal
	switch keyName(msg) {
	case "q":
		return tea.Quit
	case "left", "h":
		c.move(-1)
	case "right", "l":
		c.move(1)
	case "up", "k":
		c.move(-c.cols)
	case "down", "j":
		c.move(c.cols)
	case "[":
		if c.year > calendar.FirstYear {
			c.year--
			c.load(a.cfg.Root, a.cfg.Client, a.cfg.State)
		}
	case "]":
		if c.year < calendar.Latest(a.now) {
			c.year++
			c.load(a.cfg.Root, a.cfg.Client, a.cfg.State)
		}
	case "n":
		return a.fetch(c.year, c.sel, false)
	case "enter", "space":
		info := c.days[c.sel-1]
		switch {
		case info.scaffolded:
			return a.openDay(c.year, c.sel)
		case !calendar.Unlocked(c.year, c.sel, a.now):
			return status(fmt.Sprintf("day %d is still locked; press n to scaffold it anyway", c.sel), true)
		default:
			return a.fetch(c.year, c.sel, true)
		}
	}
	return nil
}

// fetch scaffolds a day and downloads its puzzle and input in the background.
func (a *app) fetch(year, day int, open bool) tea.Cmd {
	if a.fetching {
		return status("already fetching…", true)
	}
	a.fetching = true
	root, client := a.cfg.Root, a.cfg.Client
	return tea.Batch(
		status(fmt.Sprintf("fetching %d day %d…", year, day), false),
		func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			f, err := scaffold.Fetch(ctx, client, root, year, day, true)
			return fetchDoneMsg{year: year, day: day, open: open, f: f, err: err}
		},
	)
}

func (a *app) fetched(msg fetchDoneMsg) tea.Cmd {
	a.fetching = false
	var cmds []tea.Cmd
	switch {
	case msg.err != nil && errors.Is(msg.err, api.ErrNoSession):
		cmds = append(cmds, status("no session token: set AOC_SESSION_TOKEN or ~/.config/aoc/session", true))
	case msg.err != nil:
		cmds = append(cmds, status(msg.err.Error(), true))
	case msg.f.Locked:
		cmds = append(cmds, status(fmt.Sprintf("scaffolded day %d (not unlocked yet, no input)", msg.day), false))
	default:
		cmds = append(cmds, status(fmt.Sprintf("fetched %s", msg.f.Puzzle.Title), false))
	}

	if a.day != nil && a.day.year == msg.year && a.day.day == msg.day {
		a.day.reload(a.cfg.Client)
		a.day.render(a.st)
		cmds = append(cmds, a.day.open())
	} else {
		a.cal.load(a.cfg.Root, a.cfg.Client, a.cfg.State)
		if msg.open && len(msg.f.Created)+len(msg.f.Kept) > 0 {
			cmds = append(cmds, a.openDay(msg.year, msg.day))
		}
	}
	return tea.Batch(cmds...)
}

func (a *app) openDay(year, day int) tea.Cmd {
	a.closeDay()
	a.cal.year, a.cal.sel = year, day
	a.day = newDay(a.cfg.Root, year, day, a.cfg.Client, a.cfg.State)
	if a.w > 0 {
		a.day.resize(a.w, a.h, a.st)
	}
	return a.day.open()
}

func (a *app) closeDay() {
	if a.day != nil {
		a.day.close()
		a.day = nil
	}
}

func (a *app) View() tea.View {
	var content string
	title := fmt.Sprintf("AoC %d", a.cal.year)
	if a.w == 0 {
		content = "loading…"
	} else if a.day != nil {
		content = a.day.view(a.st)
		title = fmt.Sprintf("AoC %d day %d", a.day.year, a.day.day)
	} else {
		content = a.cal.view(a.st, a.w, a.h-1, a.now)
	}
	if a.status != "" && (a.day == nil || !a.day.full) { // keep recordings clean
		style := a.st.accent
		if a.statusErr {
			style = a.st.red
		}
		content = overlayLastLine(content, style.Render(" "+a.status), a.h)
	}
	v := tea.NewView(content)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.WindowTitle = title
	return v
}
