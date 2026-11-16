package tui

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/MueR/adventofcode/internal/api"
	"github.com/MueR/adventofcode/internal/state"
	"github.com/charmbracelet/x/ansi"
)

// Submitting is always a two-step, explicit action: press 1 or 2, then confirm
// with y. The store refuses answers that are known to be wrong and anything
// during a cooldown before the site is ever contacted.

type (
	pendingSubmit struct {
		part   int
		answer string
	}
	submitDoneMsg struct {
		year, day, part int
		answer          string
		res             api.SubmitResult
		err             error
	}
	celebrateMsg struct{}
	refetchMsg   struct{ year, day int }
)

const celebrateFrames = 28

// requestSubmit validates a submission and asks for confirmation.
func (d *dayModel) requestSubmit(part int) tea.Cmd {
	p := d.parts[part-1]
	switch {
	case d.store == nil:
		return status("submitting is unavailable: state file could not be opened", true)
	case p.status != partDone:
		return status(fmt.Sprintf("part %d has no answer yet: run it first (r)", part), true)
	case p.example:
		return status("that answer came from the example input; run on your input first (r)", true)
	case !p.official:
		return status(fmt.Sprintf("that answer came from %s, not your puzzle input: press i and pick input.txt", p.input), true)
	}
	if err := d.store.Check(d.year, d.day, part, p.value, d.answers, time.Now()); err != nil {
		return status(err.Error(), true)
	}
	d.confirm = &pendingSubmit{part: part, answer: p.value}
	return nil
}

func (d *dayModel) confirmKey(msg tea.KeyPressMsg) tea.Cmd {
	pending := d.confirm
	d.confirm = nil
	if k := keyName(msg); k != "y" && k != "Y" {
		return status("submission cancelled", false)
	}
	d.submitting = true
	year, day, store, client, accepted := d.year, d.day, d.store, d.client, d.answers
	return tea.Batch(d.spin(), func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		res, err := store.Submit(ctx, client, year, day, pending.part, pending.answer, accepted)
		return submitDoneMsg{year: year, day: day, part: pending.part, answer: pending.answer, res: res, err: err}
	})
}

func (d *dayModel) submitted(msg submitDoneMsg) tea.Cmd {
	d.submitting = false
	var refusal *state.Refusal
	switch {
	case errors.As(msg.err, &refusal):
		return status(refusal.Reason, true)
	case errors.Is(msg.err, api.ErrNoSession):
		return status("no session token: set AOC_SESSION_TOKEN or ~/.config/aoc/session", true)
	case msg.err != nil:
		return status("submit failed: "+msg.err.Error(), true)
	}

	r := msg.res
	d.logs = append(d.logs, d.sep(fmt.Sprintf("submitted part %d: %s → %s", msg.part, msg.answer, r.Verdict)), r.Message)
	d.syncOutput()
	refetch := func() tea.Msg { return refetchMsg{msg.year, msg.day} }
	switch r.Verdict {
	case api.Correct:
		d.celebrate = 1
		return tea.Batch(
			status(fmt.Sprintf("★ That's the right answer for part %d!", msg.part), false),
			celebrateTick(), refetch,
		)
	case api.Wrong:
		text := fmt.Sprintf("✘ %s is not the right answer", msg.answer)
		if r.Hint != "" {
			text += " (" + r.Hint + ")"
		}
		return status(text, true)
	case api.TooRecent:
		return status("too soon: wait "+r.Wait.String()+" before trying again", true)
	case api.AlreadySolved:
		return tea.Batch(status("already solved, refreshing the puzzle", false), refetch)
	}
	d.markUnseen()
	return status("unrecognized response: see the Output tab (4)", true)
}

func celebrateTick() tea.Cmd {
	return tea.Tick(60*time.Millisecond, func(time.Time) tea.Msg { return celebrateMsg{} })
}

// submitLines renders what is known about submissions for a part.
func (d *dayModel) submitLines(s styles, part int, now time.Time) []string {
	if d.store == nil {
		return nil
	}
	p := d.store.Part(d.year, d.day, part)
	var out []string
	if p.Solved != "" && p.Solved != "?" && part > len(d.answers) {
		out = append(out, s.dim.Render("accepted ")+s.gold.Render(p.Solved)+" "+s.gold.Render("★"))
	}
	if wrong := countWrong(p.Attempts); wrong > 0 && p.Solved == "" {
		info := fmt.Sprintf("%d wrong", wrong)
		if p.Above != nil || p.Below != nil {
			lo, hi := "?", "?"
			if p.Above != nil {
				lo = fmt.Sprint(*p.Above + 1)
			}
			if p.Below != nil {
				hi = fmt.Sprint(*p.Below - 1)
			}
			info += fmt.Sprintf(" · answer in %s..%s", lo, hi)
		}
		out = append(out, s.dim.Render(info))
	}
	if wait := p.NextAllowed.Sub(now); wait > 0 && p.Solved == "" {
		out = append(out, s.red.Render("cooldown "+countdown(wait)))
	}
	return out
}

func countWrong(attempts []state.Attempt) (n int) {
	for _, a := range attempts {
		if a.Verdict == api.Wrong.String() {
			n++
		}
	}
	return n
}

// confirmBox is the confirmation dialog.
func (d *dayModel) confirmBox(s styles) string {
	c := d.confirm
	body := lipgloss.JoinVertical(lipgloss.Center,
		s.bold.Render(fmt.Sprintf("Submit part %d of %d day %d?", c.part, d.year, d.day)),
		"",
		s.gold.Bold(true).Render(c.answer),
		"",
		s.key.Render("y")+s.dim.Render(" submit   ")+s.key.Render("any other key")+s.dim.Render(" cancel"),
	)
	return s.pane.BorderForeground(s.gold.GetForeground()).Padding(1, 4).Render(body)
}

// overlay draws box on top of base with its top-left corner at x, y.
func overlay(base, box string, x, y int) string {
	lines := strings.Split(base, "\n")
	for i, bl := range strings.Split(box, "\n") {
		row := y + i
		if row < 0 || row >= len(lines) {
			continue
		}
		under := lines[row]
		w := ansi.StringWidth(bl)
		left := ansi.Truncate(under, x, "")
		if pad := x - ansi.StringWidth(left); pad > 0 {
			left += strings.Repeat(" ", pad)
		}
		lines[row] = left + bl + ansi.TruncateLeft(under, x+w, "")
	}
	return strings.Join(lines, "\n")
}

// overlayCenter centers box on base, which is w×h cells.
func overlayCenter(base, box string, w, h int) string {
	return overlay(base, box, (w-lipgloss.Width(box))/2, (h-lipgloss.Height(box))/2)
}

// starBurst draws frame f of the celebration: rings of stars flying outwards
// from the center of a w×h screen.
func starBurst(base string, s styles, f, w, h int) string {
	glyphs := []string{s.gold.Render("★"), s.green.Render("✦"), s.red.Render("*"), s.gold.Render("✧"), s.accent.Render("+")}
	cx, cy := w/2, h/2
	const particles = 18
	for ring := range 3 {
		r := float64(f-ring*4) * 1.3
		if r <= 0 {
			continue
		}
		for k := range particles {
			a := float64(k)*2*math.Pi/particles + float64(ring)*0.35
			x := cx + int(math.Round(math.Cos(a)*r*2.2))
			y := cy + int(math.Round(math.Sin(a)*r))
			if x >= 0 && x < w && y >= 0 && y < h {
				base = overlay(base, glyphs[(k+ring+f)%len(glyphs)], x, y)
			}
		}
	}
	banner := s.pane.BorderForeground(s.gold.GetForeground()).Padding(0, 3).
		Render(s.gold.Bold(true).Render("★  That's the right answer!  ★"))
	return overlayCenter(base, banner, w, h)
}
