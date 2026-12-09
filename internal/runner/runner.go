// Package runner builds and runs a day's solution in a child process and
// streams what it reports, so a crashing or endless solution never takes the
// TUI down with it.
package runner

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/internal/calendar"
)

// Kind tells what an Update carries.
type Kind int

const (
	Building    Kind = iota // compiling started
	Built                   // compiling finished: Took
	BuildFailed             // compiler output in Text
	Event                   // an aoc.Event from the solution
	Stderr                  // a line the solution printed outside the protocol
	Exited                  // process ended: Err is set when it failed or was killed
)

// Update is one thing that happened during a run.
type Update struct {
	Kind  Kind
	Event aoc.Event
	Text  string
	Took  time.Duration
	Err   error
}

// Options selects what to run.
type Options struct {
	Root      string // repo root (holds go.mod)
	Year, Day int
	Part      int    // 0 = both
	Input     string // input file; default <day dir>/input.txt
	Example   bool   // sets Ctx.Example() in the solution
	Animate   bool   // pace frames at 30 fps instead of dropping them
	Unpaced   bool   // with Animate: send frames as fast as they come (recording)
}

// Run compiles and runs the solution, sending progress on the returned
// channel, which is closed when the run is over. Cancel ctx to kill it; the
// channel then still yields a final Exited update with Err "killed", so keep
// reading until it is closed.
func Run(ctx context.Context, o Options) <-chan Update {
	out := make(chan Update, 64)
	go func() {
		defer close(out)
		send := func(u Update) {
			select {
			case out <- u:
			case <-ctx.Done():
			}
		}

		// The final Exited update is always delivered, even after cancellation,
		// so callers learn how the run ended. Callers must drain the channel.
		bin, err := build(ctx, o, send)
		if err == nil {
			err = execute(ctx, o, bin, send)
		}
		if ctx.Err() != nil {
			err = errors.New("killed")
		}
		out <- Update{Kind: Exited, Err: err}
	}()
	return out
}

func build(ctx context.Context, o Options, send func(Update)) (string, error) {
	send(Update{Kind: Building})
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	bin := filepath.Join(cache, "aoc", "bin", fmt.Sprintf("%d-day%02d", o.Year, o.Day))

	start := time.Now()
	cmd := exec.CommandContext(ctx, "go", "build", "-o", bin, "./"+calendar.Dir(o.Year, o.Day))
	cmd.Dir = o.Root
	if output, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		send(Update{Kind: BuildFailed, Text: string(output)})
		return "", errors.New("build failed")
	}
	send(Update{Kind: Built, Took: time.Since(start)})
	return bin, nil
}

func execute(ctx context.Context, o Options, bin string, send func(Update)) error {
	input := o.Input
	if input == "" {
		input = filepath.Join(o.Root, calendar.Dir(o.Year, o.Day), "input.txt")
	}
	args := []string{"-json", "-input", input}
	if o.Part != 0 {
		args = append(args, "-part", strconv.Itoa(o.Part))
	}
	if o.Example {
		args = append(args, "-example")
	}
	if o.Animate {
		args = append(args, "-animate")
		if o.Unpaced {
			args = append(args, "-unpaced")
		}
	}

	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = filepath.Join(o.Root, calendar.Dir(o.Year, o.Day))
	cmd.WaitDelay = time.Second
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		sc := bufio.NewScanner(stderr)
		sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
		for sc.Scan() {
			send(Update{Kind: Stderr, Text: sc.Text()})
		}
		drain(sc, stderr, send)
	}()

	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 64*1024), 64*1024*1024) // frames can be big
	for sc.Scan() {
		var e aoc.Event
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			send(Update{Kind: Stderr, Text: sc.Text()})
			continue
		}
		send(Update{Kind: Event, Event: e})
	}
	drain(sc, stdout, send)
	<-done

	err = cmd.Wait()
	if ctx.Err() != nil {
		return errors.New("killed")
	}
	return err
}

// drain reports a scanner failure (such as an over-long line) and discards the
// rest of the stream, so the child never blocks on a full pipe.
func drain(sc *bufio.Scanner, r io.Reader, send func(Update)) {
	if err := sc.Err(); err != nil {
		send(Update{Kind: Stderr, Text: "runner: " + err.Error() + " (rest of output dropped)"})
		_, _ = io.Copy(io.Discard, r)
	}
}

// TestResult is one test or subtest from `go test -json`.
type TestResult struct {
	Name   string // e.g. "TestPart1/example"
	Passed bool
	Output string // the test's own output; only kept for failures
}

// TestReport summarizes a `go test` run.
type TestReport struct {
	Tests  []TestResult // leaf tests only, in completion order
	Output string       // build errors and anything not tied to a test
	Took   time.Duration
	Err    error // non-nil when the run failed (failing tests or build error)
}

func (r TestReport) Passed() (passed, total int) {
	for _, t := range r.Tests {
		if t.Passed {
			passed++
		}
	}
	return passed, len(r.Tests)
}

// Test runs the day's tests.
func Test(ctx context.Context, root string, year, day int) TestReport {
	start := time.Now()
	cmd := exec.CommandContext(ctx, "go", "test", "-json", "-count=1", "./"+calendar.Dir(year, day))
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	rep := parseTestJSON(stdout)
	rep.Took = time.Since(start)
	rep.Err = err
	if ctx.Err() != nil {
		rep.Err = errors.New("killed")
	}
	rep.Output += stderr.String()
	return rep
}

type testEvent struct {
	Action string
	Test   string
	Output string
}

func parseTestJSON(b []byte) TestReport {
	var rep TestReport
	outputs := map[string]*bytes.Buffer{}
	parents := map[string]bool{}
	var results []TestResult

	for line := range bytes.SplitSeq(b, []byte("\n")) {
		var e testEvent
		if len(line) == 0 || json.Unmarshal(line, &e) != nil {
			continue
		}
		switch e.Action {
		case "build-output": // compiler errors (Go 1.24+)
			rep.Output += e.Output
		case "output":
			if e.Test == "" {
				rep.Output += e.Output
				continue
			}
			if outputs[e.Test] == nil {
				outputs[e.Test] = &bytes.Buffer{}
			}
			outputs[e.Test].WriteString(e.Output)
		case "pass", "fail":
			if e.Test == "" {
				continue
			}
			if i := bytes.LastIndexByte([]byte(e.Test), '/'); i >= 0 {
				parents[e.Test[:i]] = true
			}
			results = append(results, TestResult{Name: e.Test, Passed: e.Action == "pass"})
		}
	}
	for _, r := range results {
		if parents[r.Name] {
			continue // only report leaves
		}
		if !r.Passed && outputs[r.Name] != nil {
			r.Output = outputs[r.Name].String()
		}
		rep.Tests = append(rep.Tests, r)
	}
	// Package output on failure repeats "FAIL" noise; keep it only when no
	// test ran (a build error).
	if len(rep.Tests) > 0 {
		rep.Output = ""
	}
	return rep
}
