package main

import (
	"context"
	"flag"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGifArgs(t *testing.T) {
	parse := func(args ...string) (gifArgs, error) {
		fs := flag.NewFlagSet("gif", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		y, d := fs.Int("year", 2026, ""), fs.Int("day", 9, "")
		return parseGifArgs(fs, y, d, args)
	}
	a, err := parse()
	require.NoError(t, err)
	assert.Equal(t, gifArgs{year: 2026, day: 9, part: 1, every: 1, out: filepath.Join("2026", "day09", "part1.gif")}, a)
	a, err = parse("-part", "2", "-example")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("2026", "day09", "part2-example.gif"), a.out)
	a, err = parse("-o", "x.gif", "-every", "2")
	require.NoError(t, err)
	assert.Equal(t, "x.gif", a.out)
	assert.Equal(t, 2, a.every)
	for _, bad := range [][]string{{"-example", "-input", "x"}, {"-part", "3"}, {"-every", "0"}, {"-day", "26"}} {
		_, err := parse(bad...)
		assert.Error(t, err, "%v", bad)
	}
}

// scratchModule creates a module depending on this repo, with 2015 day 25
// holding the given solution and an input.txt. The runner caches binaries by
// year and day, so this must differ from what internal/runner's tests use
// (2025 day 1): go test runs packages in parallel.
func scratchModule(t *testing.T, mainGo string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("compiles a solution")
	}
	root := t.TempDir()
	repo, err := filepath.Abs("../..")
	require.NoError(t, err)
	gomod := "module giftest\n\ngo 1.27\n\nrequire github.com/MueR/adventofcode v0.0.0\n\nreplace github.com/MueR/adventofcode => " + repo + "\n"
	gosum, err := os.ReadFile(filepath.Join(repo, "go.sum"))
	require.NoError(t, err)
	dir := filepath.Join(root, "2015", "day25")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	for name, content := range map[string]string{
		filepath.Join(root, "go.mod"):   gomod,
		filepath.Join(root, "go.sum"):   string(gosum),
		filepath.Join(dir, "main.go"):   mainGo,
		filepath.Join(dir, "input.txt"): "x\n",
	} {
		require.NoError(t, os.WriteFile(name, []byte(content), 0o644))
	}
	return root
}

const noFramesSolution = `package main

import "github.com/MueR/adventofcode/aoc"

func main() { aoc.Run(func(*aoc.Ctx, string) any { return 1 }, nil) }
`

const tenFramesSolution = `package main

import (
	"fmt"

	"github.com/MueR/adventofcode/aoc"
)

func main() { aoc.Run(part1, nil) }

func part1(ctx *aoc.Ctx, _ string) any {
	for i := range 10 {
		ctx.Frame(fmt.Sprint(i))
	}
	return 0
}
`

const panicSolution = `package main

import "github.com/MueR/adventofcode/aoc"

func main() { aoc.Run(func(ctx *aoc.Ctx, _ string) any { ctx.Frame("a"); panic("kaboom") }, nil) }
`

func TestRecordNoFrames(t *testing.T) {
	root := scratchModule(t, noFramesSolution)
	_, err := record(context.Background(), root, gifArgs{year: 2015, day: 25, part: 1, every: 1}, io.Discard)
	assert.ErrorContains(t, err, "ctx.Frame")
}

func TestRecordEvery(t *testing.T) {
	root := scratchModule(t, tenFramesSolution)
	rec, err := record(context.Background(), root, gifArgs{year: 2015, day: 25, part: 1, every: 3}, io.Discard)
	require.NoError(t, err)
	assert.Equal(t, 4, rec.Len(), "frames 0, 3, 6, 9")
}

func TestRecordFailedRun(t *testing.T) {
	root := scratchModule(t, panicSolution)
	_, err := record(context.Background(), root, gifArgs{year: 2015, day: 25, part: 1, every: 1}, io.Discard)
	assert.ErrorContains(t, err, "kaboom")
}

func TestCmdGifWritesFile(t *testing.T) {
	root := scratchModule(t, tenFramesSolution)
	out := filepath.Join("2015", "day25", "part1.gif")
	require.NoError(t, cmdGif(context.Background(), root, gifArgs{year: 2015, day: 25, part: 1, every: 1, out: out}, io.Discard))
	info, err := os.Stat(filepath.Join(root, out))
	require.NoError(t, err)
	assert.Positive(t, info.Size())
	leftovers, _ := filepath.Glob(filepath.Join(root, "2015", "day25", "*.tmp"))
	assert.Empty(t, leftovers)
}
