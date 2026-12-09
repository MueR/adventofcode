// Package aoc is the small runtime every solution imports.
//
// A day's main.go looks like:
//
//	func main() { aoc.Run(part1, part2) }
//
//	func part1(ctx *aoc.Ctx, input string) any { ... }
//	func part2(ctx *aoc.Ctx, input string) any { ... }
//
// Run reads input.txt next to the caller's source file, times each part and
// prints the answers. With -json it emits Events as JSON lines on stdout,
// which is how the TUI talks to a solution.
package aoc

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

// Part solves one half of a puzzle. The returned value is printed with fmt.Sprint.
type Part func(ctx *Ctx, input string) any

// Event types emitted in -json mode.
const (
	EventStart    = "start"    // a part started running
	EventResult   = "result"   // a part finished: Value, NS
	EventError    = "error"    // a part panicked or the input could not be read: Msg
	EventLog      = "log"      // Ctx.Logf: Msg
	EventFrame    = "frame"    // Ctx.Frame: Frame
	EventProgress = "progress" // Ctx.Progress: Cur, Total
	EventDone     = "done"     // all requested parts ran
)

// Event is one JSON line on stdout in -json mode.
type Event struct {
	T     string `json:"t"`
	Part  int    `json:"part,omitempty"`
	Value string `json:"value,omitempty"`
	NS    int64  `json:"ns,omitempty"`
	Msg   string `json:"msg,omitempty"`
	Frame string `json:"frame,omitempty"`
	Cur   int    `json:"cur,omitempty"`
	Total int    `json:"total,omitempty"`
}

// FrameInterval is the minimum time between two emitted frames.
const FrameInterval = time.Second / 30

// Ctx gives a running part access to logging and visualization. A nil *Ctx is
// valid: every method is then a no-op, so tests can pass nil.
type Ctx struct {
	part    int
	example bool
	emit    func(Event) // nil: plain mode
	logOut  io.Writer   // plain mode log destination; nil: silent

	animate bool // animated run: frames are sent, paced at 30 fps
	unpaced bool // with animate: frames are sent without pacing (recording)

	mu        sync.Mutex
	lastFrame time.Time
	lastProg  time.Time
}

// Example returns a silent Ctx that reports Example() == true, for use in tests.
func Example() *Ctx { return &Ctx{example: true} }

// Part reports which part (1 or 2) is running, or 0 for a nil Ctx.
func (c *Ctx) Part() int {
	if c == nil {
		return 0
	}
	return c.part
}

// Example reports whether the part is running against example input. Useful
// when the example uses different parameters than the real input (grid size, step count).
func (c *Ctx) Example() bool { return c != nil && c.example }

// Visualizing reports whether frames are sent anywhere, i.e. the solution runs
// animated under the TUI (R / E). Guard visualization bookkeeping with it so
// normal runs, tests and benchmarks don't pay for frames nobody sees.
func (c *Ctx) Visualizing() bool { return c != nil && c.emit != nil && c.animate }

// Logf writes a log line: to the TUI in -json mode, to stderr in plain mode.
func (c *Ctx) Logf(format string, args ...any) {
	if c == nil {
		return
	}
	msg := fmt.Sprintf(format, args...)
	switch {
	case c.emit != nil:
		c.emit(Event{T: EventLog, Part: c.part, Msg: msg})
	case c.logOut != nil:
		fmt.Fprintln(c.logOut, msg)
	}
}

// Frame publishes a visualization frame (typically a rendered grid). It only
// does something in an animated run (-animate, R / E in the TUI), where every
// frame is sent and paced at FrameInterval, playing the run back at 30 fps
// (timings are then meaningless). Anywhere else it does nothing, so calling it
// in a hot loop is cheap.
//
// Use FrameFunc to avoid building the string when no frame is sent.
func (c *Ctx) Frame(frame string) {
	c.FrameFunc(func() string { return frame })
}

// FrameFunc is Frame, but only calls render when the frame is actually sent.
func (c *Ctx) FrameFunc(render func() string) {
	if !c.Visualizing() {
		return
	}
	if !c.unpaced {
		c.mu.Lock()
		wait := time.Until(c.lastFrame.Add(FrameInterval))
		c.mu.Unlock()
		if wait > 0 {
			time.Sleep(wait)
		}
		c.mu.Lock()
		c.lastFrame = time.Now()
		c.mu.Unlock()
	}
	c.emit(Event{T: EventFrame, Part: c.part, Frame: render()})
}

// Progress reports how far a long-running part is. Throttled like Frame.
func (c *Ctx) Progress(cur, total int) {
	if c == nil || c.emit == nil {
		return
	}
	c.mu.Lock()
	now := time.Now()
	if cur < total && now.Sub(c.lastProg) < FrameInterval {
		c.mu.Unlock()
		return
	}
	c.lastProg = now
	c.mu.Unlock()
	c.emit(Event{T: EventProgress, Part: c.part, Cur: cur, Total: total})
}

// Run parses flags, loads the input and runs the requested parts. It exits the
// process with status 1 when the input cannot be read or a part panics.
//
// Flags:
//
//	-part N     run only part N (default: both)
//	-input F    input file (default: input.txt next to the calling source file)
//	-example    set Ctx.Example() for this run
//	-json       emit JSON events on stdout instead of plain text
//	-animate    with -json: send visualization frames, paced at 30 fps
//	-unpaced    with -animate: send frames without pacing (for recording a GIF)
func Run(part1, part2 Part) {
	_, caller, _, _ := runtime.Caller(1)

	fs := flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	only := fs.Int("part", 0, "run only this part (1 or 2)")
	inputPath := fs.String("input", "", "input file (default: input.txt next to main.go)")
	example := fs.Bool("example", false, "treat the input as example input")
	jsonOut := fs.Bool("json", false, "emit JSON events on stdout")
	animate := fs.Bool("animate", false, "send visualization frames, paced at 30 fps (timings become meaningless)")
	unpaced := fs.Bool("unpaced", false, "with -animate: send frames without pacing (for recording)")
	_ = fs.Parse(os.Args[1:])

	r := runner{example: *example, animate: *animate, unpaced: *unpaced}
	if *jsonOut {
		// Keep stdout clean for events: anything the solution prints itself
		// ends up on stderr, which the TUI shows as raw output.
		enc := json.NewEncoder(os.Stdout)
		var mu sync.Mutex
		r.emit = func(e Event) {
			mu.Lock()
			defer mu.Unlock()
			_ = enc.Encode(e)
		}
		os.Stdout = os.Stderr
	}

	input, err := loadInput(*inputPath, caller)
	if err != nil {
		r.fail(0, err.Error())
		os.Exit(1)
	}

	ok := true
	for i, p := range []Part{part1, part2} {
		if n := i + 1; (*only == 0 || *only == n) && p != nil {
			ok = r.run(n, p, input) && ok
		}
	}
	if r.emit != nil {
		r.emit(Event{T: EventDone})
	}
	if !ok {
		os.Exit(1)
	}
}

type runner struct {
	example bool
	animate bool
	unpaced bool
	emit    func(Event)
}

func (r runner) run(n int, p Part, input string) (ok bool) {
	ctx := &Ctx{part: n, example: r.example, animate: r.animate, unpaced: r.unpaced, emit: r.emit, logOut: os.Stderr}
	if r.emit != nil {
		r.emit(Event{T: EventStart, Part: n})
	}

	start := time.Now()
	defer func() {
		if rec := recover(); rec != nil {
			r.fail(n, fmt.Sprintf("panic: %v\n\n%s", rec, debug.Stack()))
			ok = false
		}
	}()
	value := p(ctx, input)
	took := time.Since(start)

	if r.emit != nil {
		r.emit(Event{T: EventResult, Part: n, Value: fmt.Sprint(value), NS: took.Nanoseconds()})
	} else {
		fmt.Printf("Part %d: %v  (%v)\n", n, value, took.Round(time.Microsecond))
	}
	return true
}

func (r runner) fail(part int, msg string) {
	if r.emit != nil {
		r.emit(Event{T: EventError, Part: part, Msg: msg})
		return
	}
	if part > 0 {
		fmt.Fprintf(os.Stderr, "Part %d: %s\n", part, msg)
	} else {
		fmt.Fprintln(os.Stderr, msg)
	}
}

func loadInput(path, caller string) (string, error) {
	candidates := []string{path}
	if path == "" {
		candidates = []string{"input.txt"}
		if caller != "" {
			candidates = append([]string{filepath.Join(filepath.Dir(caller), "input.txt")}, candidates...)
		}
	}
	for _, c := range candidates {
		b, err := os.ReadFile(c)
		if errors.Is(err, os.ErrNotExist) && len(candidates) > 1 {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("reading input: %w", err)
		}
		in := Trim(string(b))
		if in == "" {
			return "", fmt.Errorf("input file %s is empty", c)
		}
		return in, nil
	}
	return "", errors.New("no input.txt found: run `aoc fetch` or pass -input")
}

// Trim normalizes puzzle input the same way Run does: CRLF to LF and trailing
// newlines removed. Leading whitespace is kept since some puzzles depend on it.
func Trim(s string) string {
	return strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}
