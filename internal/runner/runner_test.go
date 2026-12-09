package runner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MueR/adventofcode/aoc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// module creates a scratch module that depends on this repo, with one day
// (2025 day 1) holding the given main.go and input.
func module(t *testing.T, mainGo, input string) string {
	t.Helper()
	root := t.TempDir()
	repo, err := filepath.Abs("../..")
	require.NoError(t, err)
	gomod := "module runnertest\n\ngo 1.27\n\nrequire github.com/MueR/adventofcode v0.0.0\n\nreplace github.com/MueR/adventofcode => " + repo + "\n"
	gosum, err := os.ReadFile(filepath.Join(repo, "go.sum"))
	require.NoError(t, err)
	dir := filepath.Join(root, "2025", "day01")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	for name, content := range map[string]string{
		filepath.Join(root, "go.mod"):   gomod,
		filepath.Join(root, "go.sum"):   string(gosum),
		filepath.Join(dir, "main.go"):   mainGo,
		filepath.Join(dir, "input.txt"): input,
	} {
		require.NoError(t, os.WriteFile(name, []byte(content), 0o644))
	}
	return root
}

func collect(ch <-chan Update) (ups []Update) {
	for u := range ch {
		ups = append(ups, u)
	}
	return ups
}

func eventsOf(ups []Update, kind string) (out []aoc.Event) {
	for _, u := range ups {
		if u.Kind == Event && u.Event.T == kind {
			out = append(out, u.Event)
		}
	}
	return out
}

const solution = `package main

import (
	"fmt"
	"strings"

	"github.com/MueR/adventofcode/aoc"
)

func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any {
	ctx.Logf("example=%v", ctx.Example())
	fmt.Println("stray print")
	return len(strings.Split(input, "\n"))
}

func part2(ctx *aoc.Ctx, input string) any {
	if strings.Contains(input, "boom") {
		panic("boom")
	}
	return "ok"
}
`

func TestRun(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles a solution")
	}
	root := module(t, solution, "a\nb\nc\n")
	ups := collect(Run(t.Context(), Options{Root: root, Year: 2025, Day: 1}))

	require.NotEmpty(t, ups)
	assert.Equal(t, Building, ups[0].Kind)
	assert.Equal(t, Built, ups[1].Kind)
	last := ups[len(ups)-1]
	assert.Equal(t, Exited, last.Kind)
	assert.NoError(t, last.Err)

	results := eventsOf(ups, aoc.EventResult)
	require.Len(t, results, 2)
	assert.Equal(t, "3", results[0].Value)
	assert.Equal(t, "ok", results[1].Value)
	assert.Equal(t, "example=false", eventsOf(ups, aoc.EventLog)[0].Msg)
	assert.Contains(t, ups, Update{Kind: Stderr, Text: "stray print"}, "solution prints go to stderr, not the protocol")
}

func TestRunPanicAndExample(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles a solution")
	}
	root := module(t, solution, "x\n")
	ex := filepath.Join(root, "2025", "day01", "input_example.txt")
	require.NoError(t, os.WriteFile(ex, []byte("boom\n"), 0o644))

	ups := collect(Run(t.Context(), Options{Root: root, Year: 2025, Day: 1, Input: ex, Example: true}))
	assert.Equal(t, "example=true", eventsOf(ups, aoc.EventLog)[0].Msg)
	errs := eventsOf(ups, aoc.EventError)
	require.Len(t, errs, 1)
	assert.Equal(t, 2, errs[0].Part)
	assert.Contains(t, errs[0].Msg, "panic: boom")
	assert.Error(t, ups[len(ups)-1].Err, "a panicking part fails the run")
}

func TestRunKill(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles a solution")
	}
	root := module(t, `package main

import "github.com/MueR/adventofcode/aoc"

func main() { aoc.Run(func(ctx *aoc.Ctx, _ string) any {
	for i := 0; ; i++ { ctx.Progress(i, 1<<62) }
}, nil) }
`, "x")
	ctx, cancel := context.WithCancel(t.Context())
	ch := Run(ctx, Options{Root: root, Year: 2025, Day: 1})
	for u := range ch {
		if u.Kind == Event && u.Event.T == aoc.EventProgress {
			break // it is running; now kill it
		}
	}
	start := time.Now()
	cancel()
	var last Update
	for u := range ch {
		last = u
	}
	assert.Less(t, time.Since(start), 3*time.Second, "kill must be quick")
	assert.Equal(t, Exited, last.Kind)
	assert.EqualError(t, last.Err, "killed")
}

func TestRunBuildFailure(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles a solution")
	}
	root := module(t, "package main\n\nfunc main() { undefined() }\n", "x")
	ups := collect(Run(t.Context(), Options{Root: root, Year: 2025, Day: 1}))
	require.Len(t, ups, 3)
	assert.Equal(t, BuildFailed, ups[1].Kind)
	assert.Contains(t, ups[1].Text, "undefined")
	assert.EqualError(t, ups[2].Err, "build failed")
}

func TestParseTestJSON(t *testing.T) {
	out := `{"Action":"run","Test":"TestPart1"}
{"Action":"run","Test":"TestPart1/example"}
{"Action":"output","Test":"TestPart1/example","Output":"    main_test.go:12: expected 3, got 4\n"}
{"Action":"fail","Test":"TestPart1/example"}
{"Action":"fail","Test":"TestPart1"}
{"Action":"run","Test":"TestPart2"}
{"Action":"pass","Test":"TestPart2"}
{"Action":"output","Output":"FAIL\n"}
{"Action":"fail"}
`
	rep := parseTestJSON([]byte(out))
	require.Len(t, rep.Tests, 2, "parents with subtests are not reported")
	assert.Equal(t, TestResult{Name: "TestPart1/example", Output: "    main_test.go:12: expected 3, got 4\n"}, rep.Tests[0])
	assert.Equal(t, TestResult{Name: "TestPart2", Passed: true}, rep.Tests[1])
	passed, total := rep.Passed()
	assert.Equal(t, 1, passed)
	assert.Equal(t, 2, total)
	assert.Empty(t, rep.Output)

	buildErr := parseTestJSON([]byte(`{"ImportPath":"x","Action":"build-output","Output":"./main.go:3: undefined: x\n"}` + "\n" +
		`{"Action":"output","Output":"FAIL\tx [build failed]\n"}` + "\n"))
	assert.Empty(t, buildErr.Tests)
	assert.Contains(t, buildErr.Output, "undefined: x")
}

func TestWatch(t *testing.T) {
	dir := t.TempDir()
	w, err := Watch(dir)
	require.NoError(t, err)
	defer w.Close()

	write := func(name string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644))
	}
	write("notes.md") // ignored
	write("main.go")
	write("main_test.go") // same burst as main.go

	select {
	case name := <-w.C:
		assert.Equal(t, "main_test.go", name)
	case <-time.After(2 * time.Second):
		t.Fatal("no change reported")
	}
	select {
	case name := <-w.C:
		t.Fatalf("burst should be debounced into one change, got extra %q", name)
	case <-time.After(2 * Debounce):
	}
}

const framesSolution = `package main

import (
	"fmt"

	"github.com/MueR/adventofcode/aoc"
)

func main() { aoc.Run(part1, nil) }

func part1(ctx *aoc.Ctx, input string) any {
	for i := range 60 {
		ctx.Frame(fmt.Sprint(i))
	}
	return 0
}
`

func TestRunUnpaced(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles a solution")
	}
	root := module(t, framesSolution, "x\n")
	var built time.Time
	var frames int
	for u := range Run(t.Context(), Options{Root: root, Year: 2025, Day: 1, Part: 1, Animate: true, Unpaced: true}) {
		switch {
		case u.Kind == Built:
			built = time.Now()
		case u.Kind == Event && u.Event.T == aoc.EventFrame:
			frames++
		case u.Kind == Exited:
			require.NoError(t, u.Err)
		}
	}
	assert.Equal(t, 60, frames)
	assert.Less(t, time.Since(built), time.Second, "60 paced frames would take 2s")
}
