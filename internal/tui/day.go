package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/internal/api"
	"github.com/MueR/adventofcode/internal/calendar"
	"github.com/MueR/adventofcode/internal/runner"
	"github.com/MueR/adventofcode/internal/state"
	"github.com/charmbracelet/x/ansi"
)

// Messages driving the day screen. Run and watch messages carry their source
// so stale ones (from a killed run or a closed watcher) can be recognized.
type (
	runUpdateMsg struct {
		id int
		ch <-chan runner.Update
		u  runner.Update
		ok bool
	}
	testDoneMsg struct {
		id  int
		rep runner.TestReport
	}
	fileChangedMsg struct {
		w    *runner.Watcher
		name string
		ok   bool
	}
)

// The day screen has one tab per concern. Keys 1-4 select them in this order.
type tabID int

const (
	tabPuzzle tabID = iota
	tabPart1
	tabPart2
	tabOutput
	numTabs
)

var tabNames = [numTabs]string{"Puzzle", "Part 1", "Part 2", "Output"}

// part returns the part (1 or 2) a tab shows, or 0.
func (t tabID) part() int {
	switch t {
	case tabPart1:
		return 1
	case tabPart2:
		return 2
	}
	return 0
}

type partStatus int

const (
	partIdle partStatus = iota
	partQueued
	partRunning
	partDone
	partFailed
)

// partState is everything shown on a part's tab.
type partState struct {
	status     partStatus
	value      string
	took       time.Duration
	err        string
	cur, total int
	example    bool   // the last run used the example input
	input      string // the input of the last run, as shown
	official   bool   // the last run used the day's own input.txt: its answer may be submitted
	animate    bool   // the last run was animated: its timing is meaningless
	frame      string
	viz        viewport.Model
}

const (
	maxLogLines = 2000
	panelW      = 46 // width of the result panel on a part tab
)

type dayModel struct {
	root      string
	year, day int
	dir       string
	title     string
	answers   []string // accepted answers from the puzzle page
	samples   []string

	tab  tabID
	full bool // the active part's visualization takes the whole screen

	input  string       // input file for r/R; empty: the day's input.txt
	inputs *inputDialog // non-nil while the input dialog is open

	markdown string
	puzzle   viewport.Model
	output   viewport.Model
	unseen   bool // the output has errors the user has not looked at

	// runs
	runID    int
	cancel   context.CancelFunc
	running  bool
	example  bool // input of the last run, reused by watch mode
	building bool
	build    string // build status line
	parts    [2]partState

	// tests
	testID     int
	testCancel context.CancelFunc
	testing    bool
	tests      *runner.TestReport

	watch      *runner.Watcher
	lastChange string

	logs     []string
	spinner  spinner.Model
	spinning bool

	// submitting
	client     *api.Client
	store      *state.Store
	confirm    *pendingSubmit // non-nil while the confirm dialog is open
	submitting bool
	celebrate  int // star burst frame, 0 when not celebrating
	now        time.Time

	w, h int
}

func newDay(root string, year, day int, client *api.Client, store *state.Store) *dayModel {
	d := &dayModel{
		root: root, year: year, day: day,
		client: client, store: store, now: time.Now(),
		dir:     filepath.Join(root, calendar.Dir(year, day)),
		puzzle:  viewport.New(),
		output:  viewport.New(),
		spinner: spinner.New(spinner.WithSpinner(spinner.MiniDot)),
	}
	// Scrolling is handled by our own keys; the default viewport keymap
	// would clash with f/b/d/u.
	d.puzzle.KeyMap = viewport.KeyMap{}
	d.output.KeyMap = viewport.KeyMap{}
	for i := range d.parts {
		d.parts[i].viz = viewport.New()
		d.parts[i].viz.KeyMap = viewport.KeyMap{}
	}
	d.reload(client)
	return d
}

// reload reads the puzzle text and answers from disk and cache.
func (d *dayModel) reload(client *api.Client) {
	d.title = fmt.Sprintf("Day %d", d.day)
	if p, ok := client.CachedPuzzle(d.year, d.day); ok {
		d.title = p.Title
		d.answers = p.Answers
		d.samples = p.Samples
	}
	if b, err := os.ReadFile(filepath.Join(d.dir, "README.md")); err == nil {
		d.markdown = string(b)
	} else {
		d.markdown = "*No puzzle text yet.* Press **f** to fetch it."
	}
}

// open starts the watcher. It returns the command that waits for changes.
func (d *dayModel) open() tea.Cmd {
	if d.watch != nil || !exists(d.dir) {
		return nil
	}
	w, err := runner.Watch(d.dir)
	if err != nil {
		d.logf("watch: %v", err)
		return nil
	}
	d.watch = w
	return waitWatch(w)
}

// close stops everything the day started.
func (d *dayModel) close() {
	d.kill()
	if d.watch != nil {
		d.watch.Close()
		d.watch = nil
	}
}

func (d *dayModel) kill() {
	if d.cancel != nil {
		d.cancel()
	}
	if d.testCancel != nil {
		d.testCancel()
	}
}

func waitWatch(w *runner.Watcher) tea.Cmd {
	return func() tea.Msg {
		name, ok := <-w.C
		return fileChangedMsg{w: w, name: name, ok: ok}
	}
}

func waitRun(id int, ch <-chan runner.Update) tea.Cmd {
	return func() tea.Msg {
		u, ok := <-ch
		return runUpdateMsg{id: id, ch: ch, u: u, ok: ok}
	}
}

func (d *dayModel) busy() bool { return d.running || d.testing || d.submitting }

func (d *dayModel) spin() tea.Cmd {
	if d.spinning {
		return nil
	}
	d.spinning = true
	return d.spinner.Tick
}

// startRun (re)starts the solution for one part (1 or 2) or both (0) on the
// selected input (see the input dialog). With example it runs
// input_example.txt instead, creating it from the puzzle's first sample when
// missing. With animate the frames are played back at 30 fps instead of being
// dropped. Parts that are not run keep their last result.
func (d *dayModel) startRun(part int, example, animate bool) tea.Cmd {
	if d.cancel != nil {
		d.cancel()
	}
	examplePath := filepath.Join(d.dir, exampleInput)
	input := d.inputPath()
	if example || input == examplePath {
		example, input = true, examplePath
		if !exists(input) {
			if len(d.samples) == 0 {
				d.alert("no input_example.txt and no sample to create it from")
				return nil
			}
			if err := os.WriteFile(input, []byte(aoc.Trim(d.samples[0])+"\n"), 0o644); err != nil {
				d.alert("writing input_example.txt: %v", err)
				return nil
			}
			d.logf("created input_example.txt from the first sample")
		}
	} else if !exists(input) {
		if d.input == "" {
			d.alert("no input.txt — press f to fetch it")
		} else {
			d.alert("input %s not found — press i to choose another", d.inputName())
		}
		return nil
	}
	opts := runner.Options{Root: d.root, Year: d.year, Day: d.day, Part: part, Input: input, Example: example, Animate: animate}
	shown := displayPath(d.dir, input)
	official := input == filepath.Join(d.dir, ownInput)

	ctx, cancel := context.WithCancel(context.Background())
	d.runID++
	d.cancel = cancel
	d.running, d.example, d.building = true, example, true
	d.build = ""
	for i := range d.parts {
		if part == 0 || part == i+1 {
			p := &d.parts[i]
			p.status, p.value, p.err, p.took, p.cur, p.total = partQueued, "", "", 0, 0, 0
			p.example, p.animate, p.frame = example, animate, ""
			p.input, p.official = shown, official
			p.viz.SetContent("")
		}
	}
	what := "both parts"
	if part != 0 {
		what = fmt.Sprintf("part %d", part)
	}
	d.logs = append(d.logs, d.sep(fmt.Sprintf("run %s on %s · %s", what, shown, time.Now().Format("15:04:05"))))
	d.syncOutput()
	return tea.Batch(waitRun(d.runID, runner.Run(ctx, opts)), d.spin())
}

func (d *dayModel) startTests() tea.Cmd {
	if d.testCancel != nil {
		d.testCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	d.testID++
	d.testCancel = cancel
	d.testing = true
	id, root, year, day := d.testID, d.root, d.year, d.day
	return tea.Batch(func() tea.Msg {
		return testDoneMsg{id: id, rep: runner.Test(ctx, root, year, day)}
	}, d.spin())
}

func (d *dayModel) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case runUpdateMsg:
		if !msg.ok {
			return nil
		}
		next := waitRun(msg.id, msg.ch)
		if msg.id == d.runID {
			d.apply(msg.u)
		}
		return next // keep draining, even for stale runs

	case testDoneMsg:
		if msg.id != d.testID {
			return nil
		}
		d.testing = false
		d.tests = &msg.rep
		failed := false
		for _, t := range msg.rep.Tests {
			if !t.Passed {
				failed = true
				d.logs = append(d.logs, d.sep("✘ "+t.Name))
				d.logs = append(d.logs, strings.Split(strings.TrimRight(t.Output, "\n"), "\n")...)
			}
		}
		if out := strings.TrimSpace(msg.rep.Output); out != "" {
			failed = true
			d.logs = append(d.logs, d.sep("go test"))
			d.logs = append(d.logs, strings.Split(out, "\n")...)
		}
		if failed {
			d.markUnseen()
		}
		d.syncOutput()

	case fileChangedMsg:
		if msg.w != d.watch || !msg.ok {
			return nil
		}
		d.lastChange = fmt.Sprintf("%s at %s", msg.name, time.Now().Format("15:04:05"))
		return tea.Batch(waitWatch(msg.w), d.startRun(0, d.example, false), d.startTests())

	case spinner.TickMsg:
		if !d.busy() {
			d.spinning = false
			return nil
		}
		var cmd tea.Cmd
		d.spinner, cmd = d.spinner.Update(msg)
		return cmd

	case tea.MouseWheelMsg:
		d.wheel(tea.Mouse(msg))

	case tea.MouseClickMsg:
		if m := tea.Mouse(msg); m.Button == tea.MouseLeft && !d.full && m.Y == 1 {
			if t, ok := d.tabAt(m.X); ok {
				d.setTab(t)
			}
		}

	case submitDoneMsg:
		if msg.year != d.year || msg.day != d.day {
			return nil
		}
		return d.submitted(msg)

	case celebrateMsg:
		if d.celebrate == 0 {
			return nil
		}
		if d.celebrate++; d.celebrate > celebrateFrames {
			d.celebrate = 0
			return nil
		}
		return celebrateTick()

	case tea.KeyPressMsg:
		if d.confirm != nil {
			return d.confirmKey(msg)
		}
		if d.inputs != nil {
			return d.inputKey(msg)
		}
		return d.key(msg)

	default:
		// The file browser loads directories asynchronously.
		if d.inputs != nil && d.inputs.browsing {
			var cmd tea.Cmd
			d.inputs.picker, cmd = d.inputs.picker.Update(msg)
			return cmd
		}
	}
	return nil
}

func (d *dayModel) apply(u runner.Update) {
	switch u.Kind {
	case runner.Building:
		d.build = "building…"
	case runner.Built:
		d.building = false
		d.build = "built in " + u.Took.Round(time.Millisecond).String()
	case runner.BuildFailed:
		d.building = false
		d.build = "build failed"
		d.logs = append(d.logs, strings.Split(strings.TrimRight(u.Text, "\n"), "\n")...)
		d.markUnseen()
	case runner.Stderr:
		d.logs = append(d.logs, u.Text)
	case runner.Exited:
		d.running = false
		for i := range d.parts {
			if d.parts[i].status == partQueued || d.parts[i].status == partRunning {
				d.parts[i].status = partIdle
			}
		}
		if u.Err != nil && u.Err.Error() != "build failed" {
			d.logf("run ended: %v", u.Err)
		}
	case runner.Event:
		e := u.Event
		var p *partState
		if e.Part == 1 || e.Part == 2 {
			p = &d.parts[e.Part-1]
		}
		switch e.T {
		case aoc.EventStart:
			if p != nil {
				p.status = partRunning
			}
		case aoc.EventResult:
			if p != nil {
				p.status, p.value, p.took = partDone, e.Value, time.Duration(e.NS)
			}
		case aoc.EventError:
			first, _, _ := strings.Cut(e.Msg, "\n")
			if p != nil {
				p.status, p.err = partFailed, first
			}
			d.logs = append(d.logs, strings.Split(strings.TrimRight(e.Msg, "\n"), "\n")...)
			d.markUnseen()
		case aoc.EventLog:
			d.logs = append(d.logs, fmt.Sprintf("[%d] %s", e.Part, e.Msg))
		case aoc.EventFrame:
			if p != nil {
				p.frame = e.Frame
				p.viz.SetContent(e.Frame)
			}
		case aoc.EventProgress:
			if p != nil {
				p.cur, p.total = e.Cur, e.Total
			}
		}
	}
	d.syncOutput()
}

func (d *dayModel) key(msg tea.KeyPressMsg) tea.Cmd {
	k := keyName(msg)
	if d.full && (k == "esc" || k == "q") {
		d.setFull(false)
		return nil
	}
	part := d.tab.part() // 0 on the Puzzle and Output tabs: both parts
	switch k {
	case "1", "2", "3", "4":
		d.setTab(tabID(k[0] - '1'))
	case "tab":
		d.setTab((d.tab + 1) % numTabs)
	case "shift+tab":
		d.setTab((d.tab + numTabs - 1) % numTabs)
	case "r":
		return d.startRun(part, false, false)
	case "e":
		return d.startRun(part, true, false)
	case "R":
		return d.startRun(part, false, true)
	case "E":
		return d.startRun(part, true, true)
	case "t":
		return d.startTests()
	case "i":
		return d.openInputs()
	case "a":
		return tea.Batch(d.startRun(part, d.example, false), d.startTests())
	case "s":
		if part == 0 {
			return status("switch to the Part 1 or Part 2 tab to submit its answer", true)
		}
		if d.submitting {
			return status("a submission is in progress", true)
		}
		return d.requestSubmit(part)
	case "x":
		d.kill()
		d.testing = false
	case "w":
		if d.watch != nil {
			d.watch.Close()
			d.watch = nil
			return nil
		}
		return d.open()
	case "z":
		if part == 0 {
			return status("full screen shows a part's visualization: switch to Part 1 or Part 2", true)
		}
		d.setFull(!d.full)
	case "c":
		for _, i := range d.copyOrder() {
			if p := d.parts[i]; p.status == partDone {
				return tea.Batch(tea.SetClipboard(p.value), status(fmt.Sprintf("copied part %d answer %s", i+1, p.value), false))
			}
		}
		return status("no answer to copy yet", true)
	case "up", "k":
		d.scrolled().ScrollUp(1)
	case "down", "j":
		d.scrolled().ScrollDown(1)
	case "pgup", "b":
		d.scrolled().PageUp()
	case "pgdown", "space":
		d.scrolled().PageDown()
	case "ctrl+u":
		d.scrolled().HalfPageUp()
	case "ctrl+d":
		d.scrolled().HalfPageDown()
	case "home", "g":
		d.scrolled().GotoTop()
	case "end", "G":
		d.scrolled().GotoBottom()
	case "left", "h":
		d.scrolled().ScrollLeft(4)
	case "right", "l":
		d.scrolled().ScrollRight(4)
	}
	return nil
}

// copyOrder is the order in which parts are tried for copying: the current
// part tab only, otherwise the latest part first.
func (d *dayModel) copyOrder() []int {
	if p := d.tab.part(); p != 0 {
		return []int{p - 1}
	}
	return []int{1, 0}
}

func (d *dayModel) setTab(t tabID) {
	if t == d.tab {
		return
	}
	d.tab = t
	if t == tabOutput {
		d.unseen = false
	}
	d.full = false
	d.layout()
}

// setFull toggles the full-screen visualization of the current part (meant
// for screen recordings: only the frame is drawn, centered when it fits).
func (d *dayModel) setFull(full bool) {
	d.full = full && d.tab.part() != 0
	d.layout()
}

// scrolled is the viewport of the active tab, which scroll keys act on.
func (d *dayModel) scrolled() *viewport.Model {
	switch d.tab {
	case tabPart1, tabPart2:
		return &d.parts[d.tab.part()-1].viz
	case tabOutput:
		return &d.output
	}
	return &d.puzzle
}

// wheel scrolls the active tab's content. Shift+wheel and horizontal wheels
// scroll sideways, for frames wider than the pane.
func (d *dayModel) wheel(m tea.Mouse) {
	if !d.full && (m.Y < 2 || m.Y >= d.h-1) {
		return // header, tab bar or footer
	}
	vp := d.scrolled()
	horizontal := m.Mod.Contains(tea.ModShift)
	switch {
	case m.Button == tea.MouseWheelUp && horizontal, m.Button == tea.MouseWheelLeft:
		vp.ScrollLeft(4)
	case m.Button == tea.MouseWheelDown && horizontal, m.Button == tea.MouseWheelRight:
		vp.ScrollRight(4)
	case m.Button == tea.MouseWheelUp:
		vp.ScrollUp(3)
	case m.Button == tea.MouseWheelDown:
		vp.ScrollDown(3)
	}
}

// alert logs a problem the user should see and flags the Output tab.
func (d *dayModel) alert(format string, args ...any) {
	d.logf(format, args...)
	d.markUnseen()
}

func (d *dayModel) markUnseen() {
	if d.tab != tabOutput {
		d.unseen = true
	}
}

func (d *dayModel) logf(format string, args ...any) {
	d.logs = append(d.logs, fmt.Sprintf(format, args...))
	d.syncOutput()
}

func (d *dayModel) sep(label string) string {
	return "── " + label + " " + strings.Repeat("─", max(0, 40-len(label)))
}

// syncOutput pushes the log into the output viewport, following the tail
// unless the user scrolled up.
func (d *dayModel) syncOutput() {
	if len(d.logs) > maxLogLines {
		d.logs = d.logs[len(d.logs)-maxLogLines:]
	}
	follow := d.output.AtBottom()
	d.output.SetContent(strings.Join(d.logs, "\n"))
	if follow {
		d.output.GotoBottom()
	}
}

// Layout: header (line 0), tab bar (line 1), content, footer (last line).
func (d *dayModel) contentH() int { return max(d.h-3, 4) }

func (d *dayModel) vizW() int { return max(d.w-panelW, 20) }

func (d *dayModel) resize(w, h int, s styles) {
	d.w, d.h = w, h
	d.layout()
	d.render(s)
}

func (d *dayModel) layout() {
	ch := d.contentH()
	d.puzzle.SetWidth(max(d.w-4, 10))
	d.puzzle.SetHeight(max(ch-2, 1))
	d.output.SetWidth(max(d.w-4, 10))
	d.output.SetHeight(max(ch-3, 1))
	for i := range d.parts {
		vp := &d.parts[i].viz
		if d.full {
			vp.SetWidth(max(d.w, 1))
			vp.SetHeight(max(d.h, 1))
		} else {
			vp.SetWidth(max(d.vizW()-4, 10))
			vp.SetHeight(max(ch-3, 1))
		}
	}
	d.syncOutput()
}

// render converts the puzzle markdown for the current width and theme.
func (d *dayModel) render(s styles) {
	style := "dark"
	if !s.dark {
		style = "light"
	}
	out := d.markdown
	if r, err := glamour.NewTermRenderer(glamour.WithStandardStyle(style), glamour.WithWordWrap(max(d.w-8, 20))); err == nil {
		if md, err := r.Render(d.markdown); err == nil {
			out = strings.Trim(md, "\n")
		}
	}
	d.puzzle.SetContent(out)
}

// tabLabels returns each tab's label with its status badge.
func (d *dayModel) tabLabels(s styles) [numTabs]string {
	var labels [numTabs]string
	for t := range numTabs {
		label := " " + tabNames[t]
		if part := t.part(); part != 0 {
			p := d.parts[part-1]
			switch {
			case p.status == partQueued || p.status == partRunning:
				label += " " + d.spinner.View()
			case p.status == partFailed || d.testsFailed(part):
				label += " " + s.red.Render("✘")
			case d.solved(part):
				label += " " + s.gold.Render("★")
			}
		}
		if t == tabOutput && d.unseen {
			label += " " + s.red.Render("●")
		}
		labels[t] = label + " "
	}
	return labels
}

// tabBar renders the tab bar; the active tab is highlighted.
func (d *dayModel) tabBar(s styles) string {
	var parts []string
	for t, label := range d.tabLabels(s) {
		if tabID(t) == d.tab {
			parts = append(parts, s.tabActive.Render(label))
		} else {
			parts = append(parts, s.tab.Render(label))
		}
	}
	return " " + strings.Join(parts, s.dim.Render("│"))
}

// tabAt returns the tab under column x of the tab bar.
func (d *dayModel) tabAt(x int) (tabID, bool) {
	pos := 1 // leading space
	for t, label := range d.tabLabels(newStyles(true)) {
		w := lipgloss.Width(label)
		if x >= pos && x < pos+w {
			return tabID(t), true
		}
		pos += w + 1 // separator
	}
	return 0, false
}

func (d *dayModel) view(s styles) string {
	if d.full {
		return d.fullView(s)
	}
	watch := s.dim.Render("○ watch off")
	if d.watch != nil {
		watch = s.green.Render("● watching")
	}
	inputStyle := s.dim
	if d.input != "" {
		inputStyle = s.gold // not the day's own input: answers can't be submitted
	}
	watch = inputStyle.Render("input: "+d.inputName()) + s.dim.Render("  ·  ") + watch
	header := s.title.Render(fmt.Sprintf(" %d · %s", d.year, d.title))
	header += strings.Repeat(" ", max(1, d.w-lipgloss.Width(header)-lipgloss.Width(watch)-1)) + watch

	var content string
	ch := d.contentH()
	switch d.tab {
	case tabPuzzle:
		content = s.paneBox(d.puzzle.View(), d.w, ch, "")
	case tabPart1, tabPart2:
		part := d.tab.part()
		p := &d.parts[part-1]
		content = lipgloss.JoinHorizontal(lipgloss.Top,
			s.paneBox(d.vizView(s, p), d.vizW(), ch, "Visualization"+d.vizStatus(s, p)),
			s.paneBox(d.panel(s, part), d.w-d.vizW(), ch, fmt.Sprintf("Part %d", part)),
		)
	case tabOutput:
		content = s.paneBox(d.output.View(), d.w, ch, "Output")
	}

	out := lipgloss.JoinVertical(lipgloss.Left,
		header,
		ansi.Truncate(d.tabBar(s), d.w, "…"),
		content,
		ansi.Truncate(d.footer(s), d.w, "…"),
	)
	switch {
	case d.confirm != nil:
		out = overlayCenter(out, d.confirmBox(s), d.w, d.h)
	case d.inputs != nil:
		out = overlayCenter(out, d.inputBox(s), d.w, d.h)
	case d.celebrate > 0:
		out = starBurst(out, s, d.celebrate, d.w, d.h)
	}
	return out
}

func (d *dayModel) footer(s styles) string {
	switch d.tab {
	case tabPart1, tabPart2:
		return s.keys("r/R", "run/animate", "e/E", "example", "i", "input", "s", "submit", "c", "copy", "z", "full screen",
			"t", "test", "x", "kill", "1-4", "tabs", "w", "watch", "esc", "back")
	case tabOutput:
		return s.keys("↑↓", "scroll", "r", "run", "t", "test", "x", "kill", "1-4", "tabs", "esc", "back")
	}
	return s.keys("↑↓", "scroll", "r/e", "run both", "i", "input", "t", "test", "f", "fetch", "1-4", "tabs", "w", "watch", "esc", "back")
}

// fullView draws only the current part's visualization, using the whole screen.
func (d *dayModel) fullView(s styles) string {
	p := &d.parts[d.tab.part()-1]
	if p.frame == "" {
		if d.running {
			return fit("", d.w, d.h) // keep recordings clean while a run starts
		}
		return lipgloss.Place(d.w, d.h, lipgloss.Center, lipgloss.Center, s.dim.Render("R play · esc exit"))
	}
	if lipgloss.Width(p.frame) <= d.w && lipgloss.Height(p.frame) <= d.h {
		return lipgloss.Place(d.w, d.h, lipgloss.Center, lipgloss.Center, p.frame)
	}
	return fit(p.viz.View(), d.w, d.h) // larger than the screen: scroll it
}

func (d *dayModel) vizView(s styles, p *partState) string {
	if p.frame == "" {
		return s.dim.Render("No frames yet. Call ctx.Frame(grid.String()) in your solution;\nR plays a run back at 30 fps, z shows it full screen.")
	}
	return p.viz.View()
}

// vizStatus summarizes progress and scroll position for the pane title.
func (d *dayModel) vizStatus(s styles, p *partState) string {
	var out string
	if p.status == partRunning && p.total > 0 {
		out += fmt.Sprintf("  %s %d/%d", bar(p.cur, p.total, 20), p.cur, p.total)
	}
	if p.frame != "" && !(p.viz.AtTop() && p.viz.AtBottom()) {
		out += fmt.Sprintf("  %3.0f%%", p.viz.ScrollPercent()*100)
	}
	return s.dim.Render(out)
}

// solved reports whether the site accepted an answer for the part.
func (d *dayModel) solved(part int) bool {
	if part <= len(d.answers) {
		return true
	}
	return d.store != nil && d.store.Part(d.year, d.day, part).Solved != ""
}

// partTests returns the tests that belong to a part (TestPart1, TestPart1/...).
func (d *dayModel) partTests(part int) []runner.TestResult {
	if d.tests == nil {
		return nil
	}
	prefix := fmt.Sprintf("TestPart%d", part)
	var out []runner.TestResult
	for _, t := range d.tests.Tests {
		if t.Name == prefix || strings.HasPrefix(t.Name, prefix+"/") {
			out = append(out, t)
		}
	}
	return out
}

func (d *dayModel) testsFailed(part int) bool {
	for _, t := range d.partTests(part) {
		if !t.Passed {
			return true
		}
	}
	return false
}

// panel is the right-hand side of a part tab: result, submission, tests, build.
func (d *dayModel) panel(s styles, part int) string {
	p := d.parts[part-1]
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	head := func(title string) { line("%s", s.bold.Render(title)) }

	head("Result")
	switch p.status {
	case partIdle:
		line("  %s", s.dim.Render("— r to run, e for the example"))
	case partQueued:
		line("  %s %s", d.spinner.View(), s.dim.Render("queued"))
	case partRunning:
		prog := ""
		if p.total > 0 {
			prog = fmt.Sprintf(" %s %d%%", bar(p.cur, p.total, 16), p.cur*100/p.total)
		}
		line("  %s%s", d.spinner.View(), s.dim.Render(prog))
	case partDone:
		took := fmtDur(p.took)
		if p.animate {
			took = "animated"
		}
		line("  %s  %s", s.gold.Bold(true).Render(p.value), s.dim.Render(took))
	case partFailed:
		line("  %s", s.red.Render("✘ "+p.err))
		line("  %s", s.dim.Render("details on the Output tab (4)"))
	}
	if p.status != partIdle {
		if p.official || p.example {
			line("  %s", s.dim.Render(p.input))
		} else {
			line("  %s", s.gold.Render(p.input)+s.dim.Render(" · not submittable"))
		}
	}
	if part <= len(d.answers) && p.official {
		mark := ""
		if p.status == partDone {
			mark = s.red.Render(" ✘ differs")
			if p.value == d.answers[part-1] {
				mark = s.green.Render(" ✔ matches")
			}
		}
		line("  %s %s%s", s.dim.Render("accepted"), s.gold.Render(d.answers[part-1]), mark)
	}
	for _, l := range d.submitLines(s, part, d.now) {
		line("  %s", l)
	}
	if d.submitting {
		line("  %s %s", d.spinner.View(), s.gold.Render("submitting…"))
	}
	line("")

	head("Tests")
	switch {
	case d.testing:
		line("  %s", d.spinner.View())
	case d.tests == nil:
		line("  %s", s.dim.Render("t to run"))
	case len(d.tests.Tests) == 0:
		line("  %s", s.red.Render("✘ did not run, see Output (4)"))
	default:
		mine := d.partTests(part)
		if len(mine) == 0 {
			line("  %s", s.dim.Render(fmt.Sprintf("no TestPart%d", part)))
		}
		for _, t := range mine {
			if t.Passed {
				line("  %s", s.green.Render("✔ ")+s.text.Render(t.Name))
			} else {
				line("  %s", s.red.Render("✘ "+t.Name))
			}
		}
		passed, total := d.tests.Passed()
		summary := s.green.Render(fmt.Sprintf("all %d/%d", passed, total))
		if passed < total {
			summary = s.red.Render(fmt.Sprintf("all %d/%d", passed, total))
		}
		line("  %s %s", summary, s.dim.Render("· "+fmtDur(d.tests.Took)))
	}
	line("")

	head("Build")
	switch {
	case d.building:
		line("  %s %s", d.spinner.View(), s.dim.Render("building…"))
	case d.build == "build failed":
		line("  %s", s.red.Render("✘ build failed, see Output (4)"))
	case d.build != "":
		line("  %s", s.dim.Render(d.build))
	default:
		line("  %s", s.dim.Render("—"))
	}
	if d.lastChange != "" {
		line("  %s", s.dim.Render("changed "+d.lastChange))
	}
	return b.String()
}

func fmtDur(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return d.Round(time.Microsecond).String()
	case d < time.Second:
		return d.Round(100 * time.Microsecond).String()
	}
	return d.Round(time.Millisecond).String()
}
