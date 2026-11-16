package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/internal/api"
	"github.com/MueR/adventofcode/internal/calendar"
	"github.com/MueR/adventofcode/internal/runner"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFit(t *testing.T) {
	got := fit("abcdef\nx", 4, 3)
	assert.Equal(t, "abc…\nx   \n    ", got)
	assert.Equal(t, "██░░", bar(1, 2, 4))
	assert.Empty(t, bar(1, 0, 4))
	assert.Equal(t, "1d 02:03:04", countdown(26*time.Hour+3*time.Minute+4*time.Second))
	assert.Equal(t, "00:00:59", countdown(59*time.Second))
}

func TestCalendarView(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, calendar.Dir(2026, 1))
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main"), 0o644))

	c := newCalendar(2026, 1)
	c.load(root, &api.Client{}, nil) // no cache dir: no network, no cached puzzles
	require.Len(t, c.days, 12)
	assert.True(t, c.days[0].scaffolded)
	assert.False(t, c.days[1].scaffolded)

	now := time.Date(2026, time.November, 30, 12, 0, 0, 0, calendar.Zone)
	view := ansi.Strip(c.view(newStyles(true), 120, 40, now))
	assert.Contains(t, view, "Advent of Code 2026")
	assert.Contains(t, view, "day 1 unlocks in 12:00:00")
	assert.Contains(t, view, "🔒 12:00:00", "day 1 is within 48h: shows a countdown")
	assert.Contains(t, view, "🔒 locked", "later days just say locked")
	assert.Equal(t, 4, c.cols)

	c.move(c.cols)
	assert.Equal(t, 5, c.sel)
	c.move(100)
	assert.Equal(t, 12, c.sel, "selection is clamped")
}

func feed(d *dayModel, ups ...runner.Update) {
	for _, u := range ups {
		d.update(runUpdateMsg{id: d.runID, u: u, ok: true})
	}
}

func ev(e aoc.Event) runner.Update { return runner.Update{Kind: runner.Event, Event: e} }

func newTestDay(t *testing.T, w, h int) *dayModel {
	d := newDay(t.TempDir(), 2025, 7, &api.Client{}, nil)
	d.resize(w, h, newStyles(true))
	d.runID = 1
	for i := range d.parts { // as if the last run used the day's own input
		d.parts[i].input, d.parts[i].official = ownInput, true
	}
	return d
}

func key(d *dayModel, k string) tea.Cmd {
	return d.update(tea.KeyPressMsg{Code: rune(k[0]), Text: k})
}

func viewOf(d *dayModel) string { return ansi.Strip(d.view(newStyles(true))) }

func TestDayRunFlow(t *testing.T) {
	d := newTestDay(t, 120, 40)
	d.answers = []string{"3", "7"}

	feed(d,
		runner.Update{Kind: runner.Building},
		runner.Update{Kind: runner.Built, Took: 120 * time.Millisecond},
		ev(aoc.Event{T: aoc.EventStart, Part: 1}),
		ev(aoc.Event{T: aoc.EventResult, Part: 1, Value: "3", NS: 1500}),
		ev(aoc.Event{T: aoc.EventStart, Part: 2}),
		ev(aoc.Event{T: aoc.EventProgress, Part: 2, Cur: 1, Total: 4}),
		ev(aoc.Event{T: aoc.EventFrame, Part: 2, Frame: "#..#\n.##."}),
	)
	assert.Equal(t, tabPuzzle, d.tab, "running does not switch tabs")
	bar := ansi.Strip(d.tabBar(newStyles(true)))
	assert.Contains(t, bar, "Part 1 ★", "part 1 is solved on the site")

	d.setTab(tabPart1)
	view := viewOf(d)
	assert.Contains(t, view, "3  2µs")
	assert.Contains(t, view, "accepted 3 ✔ matches")
	assert.Contains(t, view, "built in 120ms")
	assert.Contains(t, view, "No frames yet", "frames belong to their own part")

	d.setTab(tabPart2)
	view = viewOf(d)
	assert.Contains(t, view, ".##.")
	assert.Contains(t, view, "25%")

	feed(d,
		ev(aoc.Event{T: aoc.EventError, Part: 2, Msg: "panic: boom\n\ngoroutine 1"}),
		runner.Update{Kind: runner.Exited, Err: assert.AnError},
	)
	assert.Equal(t, tabPart2, d.tab, "errors do not switch tabs either")
	view = viewOf(d)
	assert.Contains(t, view, "✘ panic: boom")
	assert.Contains(t, view, "Output ●", "the Output tab is flagged")
	assert.False(t, d.running)

	key(d, "4")
	assert.Contains(t, viewOf(d), "goroutine 1")
	assert.NotContains(t, viewOf(d), "Output ●", "visiting Output clears the flag")

	// Updates from an older run are ignored but still drained.
	cmd := d.update(runUpdateMsg{id: 0, u: ev(aoc.Event{T: aoc.EventResult, Part: 2, Value: "999"}), ok: true})
	assert.NotNil(t, cmd, "stale channels keep being drained")
	d.setTab(tabPart2)
	assert.NotContains(t, viewOf(d), "999")
}

func TestTabSwitching(t *testing.T) {
	d := newTestDay(t, 120, 30)
	for i, k := range []string{"1", "2", "3", "4"} { // ends on Output
		key(d, k)
		assert.Equal(t, tabID(i), d.tab, "key %s", k)
	}
	d.update(tea.KeyPressMsg{Code: tea.KeyTab})
	assert.Equal(t, tabPuzzle, d.tab, "tab wraps around")
	d.update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	assert.Equal(t, tabOutput, d.tab, "shift+tab goes back")

	// Clicking a tab label switches to it.
	bar := ansi.Strip(d.tabBar(newStyles(true)))
	x := strings.Index(bar, "Part 2")
	x = len([]rune(bar[:x])) // column, not byte offset
	d.update(tea.MouseClickMsg{X: x + 2, Y: 1, Button: tea.MouseLeft})
	assert.Equal(t, tabPart2, d.tab)
	d.update(tea.MouseClickMsg{X: 1, Y: 5, Button: tea.MouseLeft})
	assert.Equal(t, tabPart2, d.tab, "clicks outside the tab bar do nothing")
}

func TestRunScopeFollowsTab(t *testing.T) {
	d := newTestDay(t, 120, 30)
	require.NoError(t, os.MkdirAll(d.dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(d.dir, "input.txt"), []byte("x"), 0o644))
	defer d.kill()

	d.parts[0].status, d.parts[0].value = partDone, "41"
	d.parts[1].status, d.parts[1].value = partDone, "42"

	key(d, "3") // Part 2 tab
	require.NotNil(t, key(d, "r"))
	assert.Equal(t, partQueued, d.parts[1].status, "r on Part 2 runs part 2")
	assert.Equal(t, "41", d.parts[0].value, "part 1 keeps its result")

	key(d, "1") // Puzzle tab
	key(d, "R")
	assert.Equal(t, partQueued, d.parts[0].status, "r on the Puzzle tab runs both")
	assert.True(t, d.parts[0].animate)
	assert.Contains(t, strings.Join(d.logs, "\n"), "run part 2 on input.txt")
	assert.Contains(t, strings.Join(d.logs, "\n"), "run both parts on input.txt")
}

func TestTestsPerPart(t *testing.T) {
	d := newTestDay(t, 120, 30)
	d.testID = 3
	d.update(testDoneMsg{id: 3, rep: runner.TestReport{Tests: []runner.TestResult{
		{Name: "TestPart1/example", Passed: true},
		{Name: "TestPart2/example", Output: "want 6, got 5"},
		{Name: "TestColumnWithGap", Passed: true},
	}}})

	bar := ansi.Strip(d.tabBar(newStyles(true)))
	assert.Contains(t, bar, "Part 2 ✘")
	assert.Contains(t, bar, "Output ●")

	key(d, "2")
	view := viewOf(d)
	assert.Contains(t, view, "✔ TestPart1/example")
	assert.NotContains(t, view, "TestPart2/example")
	assert.Contains(t, view, "all 2/3")

	key(d, "3")
	assert.Contains(t, viewOf(d), "✘ TestPart2/example")
	key(d, "4")
	assert.Contains(t, viewOf(d), "want 6, got 5")
}

func TestCopy(t *testing.T) {
	d := newTestDay(t, 100, 30)
	assert.Equal(t, statusMsg{"no answer to copy yet", true}, key(d, "c")())

	d.parts[0].status, d.parts[0].value = partDone, "11"
	key(d, "3")
	assert.Equal(t, statusMsg{"no answer to copy yet", true}, key(d, "c")(), "Part 2 tab copies part 2 only")
	key(d, "1")
	cmd := key(d, "c")
	require.NotNil(t, cmd)
	assert.Contains(t, fmt.Sprint(runAll(cmd)), "copied part 1 answer 11")
}

// runAll runs a command tree and returns the messages it produces.
func runAll(cmd tea.Cmd) (msgs []tea.Msg) {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			msgs = append(msgs, runAll(c)...)
		}
		return msgs
	}
	return []tea.Msg{msg}
}

func TestRunWithoutInput(t *testing.T) {
	d := newTestDay(t, 100, 30)
	assert.Nil(t, d.startRun(0, false, false), "no run without input.txt")
	assert.Contains(t, strings.Join(d.logs, "\n"), "no input.txt")
	assert.True(t, d.unseen, "the Output tab is flagged")
}

func TestScrollingFollowsActiveTab(t *testing.T) {
	d := newTestDay(t, 120, 40)
	d.markdown = strings.Repeat("puzzle line\n\n", 100)
	d.render(newStyles(true))
	frame := strings.Repeat(strings.Repeat("#", 300)+"\n", 200)
	feed(d, ev(aoc.Event{T: aoc.EventFrame, Part: 1, Frame: frame}))

	key(d, "j")
	assert.Equal(t, 1, d.puzzle.YOffset(), "j scrolls the puzzle on its tab")
	key(d, "2")
	key(d, "j")
	key(d, "l")
	viz := &d.parts[0].viz
	assert.Equal(t, 1, viz.YOffset(), "j scrolls the visualization on a part tab")
	assert.Equal(t, 4, viz.XOffset(), "l scrolls wide frames sideways")
	assert.Equal(t, 1, d.puzzle.YOffset())

	d.update(tea.MouseWheelMsg{X: 5, Y: 10, Button: tea.MouseWheelDown})
	assert.Equal(t, 4, viz.YOffset(), "the wheel scrolls the active tab")
	d.update(tea.MouseWheelMsg{X: 5, Y: 10, Button: tea.MouseWheelDown, Mod: tea.ModShift})
	assert.Equal(t, 8, viz.XOffset(), "shift+wheel scrolls sideways")
	d.update(tea.MouseWheelMsg{X: 5, Y: 1, Button: tea.MouseWheelDown})
	assert.Equal(t, 4, viz.YOffset(), "the wheel over the tab bar does nothing")
}

func TestFullScreenVisualization(t *testing.T) {
	d := newTestDay(t, 40, 12)
	feed(d, ev(aoc.Event{T: aoc.EventFrame, Part: 1, Frame: "..S..\n..|.."}))

	msg := key(d, "z")().(statusMsg)
	assert.True(t, msg.err, "the Puzzle tab has no visualization")
	assert.False(t, d.full)

	key(d, "2")
	key(d, "z")
	require.True(t, d.full)
	lines := strings.Split(viewOf(d), "\n")
	require.Len(t, lines, 12, "uses the whole screen")
	assert.Equal(t, strings.Repeat(" ", 17)+"..S.."+strings.Repeat(" ", 18), lines[5], "frame centered, nothing else")
	assert.NotContains(t, strings.Join(lines, "\n"), "│", "no borders")

	big := strings.Repeat(strings.Repeat("#", 80)+"\n", 30)
	feed(d, ev(aoc.Event{T: aoc.EventFrame, Part: 1, Frame: big}))
	d.update(tea.MouseWheelMsg{X: 1, Y: 1, Button: tea.MouseWheelDown})
	assert.Equal(t, 3, d.parts[0].viz.YOffset(), "the whole screen scrolls in full screen")
	assert.Equal(t, strings.Repeat("#", 40), strings.Split(viewOf(d), "\n")[0], "cut at the edge, no ellipsis")

	d.update(tea.KeyPressMsg{Code: tea.KeyEscape})
	assert.False(t, d.full, "esc leaves full screen")
	assert.Equal(t, tabPart1, d.tab)
}

func TestAppFullScreenKeepsDayAndHidesStatus(t *testing.T) {
	a := newApp(Config{Root: t.TempDir(), Client: &api.Client{}, Year: 2025, Day: 7})
	a.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	a.openDay(2025, 7)
	a.day.setTab(tabPart1)
	a.day.setFull(true)
	a.Update(statusMsg{"fetched something", false})

	assert.NotContains(t, a.View().Content, "fetched something", "no status overlay in recordings")
	a.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	require.NotNil(t, a.day, "q leaves full screen, not the day")
	assert.False(t, a.day.full)
	a.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	assert.Nil(t, a.day, "a second q goes back to the calendar")
}

func dayWithInputs(t *testing.T) *dayModel {
	d := newTestDay(t, 120, 40)
	require.NoError(t, os.MkdirAll(d.dir, 0o755))
	for name, content := range map[string]string{
		"input.txt":         "1\n2\n",
		"input_example.txt": "1\n",
		"input_big.txt":     strings.Repeat("123456789\n", 300),
		"notes.txt":         "not an input",
	} {
		require.NoError(t, os.WriteFile(filepath.Join(d.dir, name), []byte(content), 0o644))
	}
	return d
}

func TestInputDialog(t *testing.T) {
	d := dayWithInputs(t)
	key(d, "i")
	require.NotNil(t, d.inputs)
	var names []string
	for _, c := range d.inputs.choices {
		names = append(names, c.name)
	}
	assert.Equal(t, []string{"input.txt", "input_example.txt", "input_big.txt", "Browse…"}, names)
	view := viewOf(d)
	assert.Contains(t, view, "input.txt  (current)")
	assert.Contains(t, view, "input_big.txt  2.9 KB")

	key(d, "q")
	assert.Nil(t, d.inputs, "q closes the dialog")
	assert.Equal(t, tabPuzzle, d.tab)

	key(d, "i")
	key(d, "j")
	key(d, "j")
	cmd := d.update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assert.Nil(t, d.inputs)
	assert.Equal(t, statusMsg{"input: input_big.txt · r runs it", false}, cmd())
	assert.Contains(t, viewOf(d), "input: input_big.txt")

	defer d.kill()
	key(d, "2")
	require.NotNil(t, key(d, "r"))
	p := d.parts[0]
	assert.Equal(t, "input_big.txt", p.input)
	assert.False(t, p.official, "only input.txt is submittable")
	assert.False(t, p.example)
	assert.Contains(t, strings.Join(d.logs, "\n"), "run part 1 on input_big.txt")

	// Picking the example from the dialog makes r an example run. The
	// dialog opens on the current input, input_big.txt: one up is the example.
	key(d, "i")
	assert.Equal(t, 2, d.inputs.sel)
	key(d, "k")
	d.update(tea.KeyPressMsg{Code: tea.KeyEnter})
	key(d, "r")
	assert.True(t, d.parts[0].example)
	assert.Equal(t, "input_example.txt", d.parts[0].input)

	// Back to the day's own input.
	key(d, "i")
	d.inputs.sel = 0
	d.update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assert.Empty(t, d.input)
	key(d, "r")
	assert.True(t, d.parts[0].official)
}

func TestInputDialogMissingFile(t *testing.T) {
	d := dayWithInputs(t)
	d.input = filepath.Join(t.TempDir(), "gone.txt")
	assert.Nil(t, d.startRun(0, false, false))
	assert.Contains(t, strings.Join(d.logs, "\n"), "input "+d.input+" not found")
	assert.True(t, d.unseen)
}

func TestInputBrowser(t *testing.T) {
	d := dayWithInputs(t)
	elsewhere := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(elsewhere, "huge.txt"), []byte("9\n"), 0o644))

	key(d, "i")
	d.inputs.sel = len(d.inputs.choices) - 1 // Browse…
	cmd := d.update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.True(t, d.inputs.browsing)
	d.inputs.picker.CurrentDirectory = elsewhere // navigate there directly
	cmd = d.inputs.picker.Init()
	d.update(cmd()) // the directory listing arrives asynchronously
	assert.Contains(t, viewOf(d), "huge.txt")

	cmd = d.update(tea.KeyPressMsg{Code: tea.KeyEnter})
	require.NotNil(t, cmd)
	assert.Nil(t, d.inputs, "selecting a file closes the dialog")
	assert.Equal(t, filepath.Join(elsewhere, "huge.txt"), d.input)

	// It stays in the list the next time.
	key(d, "i")
	assert.Contains(t, viewOf(d), "huge.txt  (current)")
	key(d, "q")

	// esc in the browser goes back to the list, not up a directory.
	key(d, "i")
	d.inputs.sel = len(d.inputs.choices) - 1
	d.update(tea.KeyPressMsg{Code: tea.KeyEnter})
	d.update(tea.KeyPressMsg{Code: tea.KeyEscape})
	require.NotNil(t, d.inputs)
	assert.False(t, d.inputs.browsing)
}

func TestKeyNameShiftedLetters(t *testing.T) {
	assert.Equal(t, "R", keyName(tea.KeyPressMsg{Code: 'R', Text: "R"}))
	assert.Equal(t, "R", keyName(tea.KeyPressMsg{Code: 'r', Mod: tea.ModShift}), "lowercase + shift, no text")
	assert.Equal(t, "R", keyName(tea.KeyPressMsg{Code: 'r', Mod: tea.ModShift, Text: "r"}))
	assert.Equal(t, "r", keyName(tea.KeyPressMsg{Code: 'r', Text: "r"}))
	assert.Equal(t, "ctrl+d", keyName(tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}))
	assert.Equal(t, "esc", keyName(tea.KeyPressMsg{Code: tea.KeyEscape}))
}
