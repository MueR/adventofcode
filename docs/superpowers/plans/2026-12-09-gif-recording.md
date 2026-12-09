# GIF Recording Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `aoc gif` records one part's visualization frames into an animated GIF small enough for a 25 MB forum upload.

**Architecture:** The solution binary gets an `-unpaced` flag so animated runs emit every frame without the 30 fps sleep; `runner.Options.Unpaced` passes it. A new `internal/gifrec` package parses ANSI-coloured text frames into cells, renders them with a bitmap font onto a fixed 256-colour palette, and writes a streaming delta-encoded GIF with its own minimal writer on `compress/lzw`. `cmd/aoc` gains a `gif` subcommand that wires the runner to the recorder.

**Tech Stack:** Go 1.27, `github.com/charmbracelet/x/ansi` (already a dependency), `golang.org/x/image/font/basicfont` (new: `golang.org/x/image`), stdlib `compress/lzw`, `image`, `image/gif` (tests only), testify.

**Spec:** `docs/superpowers/specs/2026-12-09-gif-recording-design.md`

## Global Constraints

- Tests use testify `assert`/`require`.
- No changes to existing solutions; normal runs, tests and live TUI playback behave exactly as before (`-unpaced` changes nothing unless given).
- Character cell: 7×13 px (`basicfont.Face7x13`). Margin around the canvas: 1 cell's worth (7 px horizontally, 13 px vertically) — builder may pick, but fixed.
- Frame delay 3 (hundredths of a second); final frame delay 300; loop forever (NETSCAPE2.0 loop count 0).
- Default output `YYYY/dayNN/part<N>.gif`, or `part<N>-example.gif` with `-example`. `-part` defaults to 1, `-every` to 1.
- Warn (don't fail) when the written file exceeds 25 MB (25·1024·1024 bytes).
- Never hold more than the previous and current rendered image in memory; frame text may be buffered.
- No co-author/Claude attribution in commits.

## Review Focus

- **A frame with lines of different widths or wide runes (e.g. `█`, `·`, emoji).** Expect: canvas width from the widest line in display cells; runes outside the font drawn as the font's fallback glyph, no panic. → `TestParseFrameWidths` (Task 2), `TestRenderUnknownRune` (Task 3).
- **Frames that change size mid-run (a growing grid).** Expect: canvas = largest frame; smaller frames leave the rest as background, not stale pixels from a bigger earlier frame. → `TestRecorderGrowingFrames` (Task 4).
- **Consecutive identical frames (a solution re-sending the same board).** Expect: collapsed into one GIF frame with summed delay, not separate frames. → `TestRecorderDedupesFrames` (Task 4).
- **A solution that never calls `ctx.Frame`, or that fails/panics mid-run.** Expect: `aoc gif` exits with an error that says no frames were sent (suggest `ctx.Frame`) and writes no file; on a failed run the error from the run is reported. → `TestRecordNoFrames` (Task 5).
- **`-example` combined with `-input`, or `-part` not 1/2.** Expect: usage error before building. → `TestGifArgs` (Task 5).

---

### Task 1: Unpaced animated runs

**Files:**
- Modify: `aoc/aoc.go` (`Ctx`, `FrameFunc`, `Run` flags, `runner` struct, doc comment for flags)
- Modify: `internal/runner/runner.go` (`Options`, `execute` args)
- Test: `aoc/aoc_test.go`, `internal/runner/runner_test.go`

**Interfaces:**
- Produces: solution flag `-unpaced` (meaningful only with `-animate`); `runner.Options.Unpaced bool` — when true, `execute` passes `-unpaced` (only together with `-animate`; `Unpaced` without `Animate` adds nothing).

- [ ] **Step 1: Write the failing tests**

```go
// aoc/aoc_test.go
func TestUnpacedSkipsPacing(t *testing.T) {
	var got []string
	c := &Ctx{animate: true, unpaced: true, emit: func(e Event) { got = append(got, e.Frame) }}
	start := time.Now()
	for i := range 30 {
		c.FrameFunc(func() string { return fmt.Sprint(i) })
	}
	assert.Len(t, got, 30, "unpaced runs drop nothing")
	assert.Less(t, time.Since(start), 5*FrameInterval, "frames are not paced")
}
```

```go
// internal/runner/runner_test.go — solution emitting 60 frames in part 1
func TestRunUnpaced(t *testing.T) {
	root := module(t, framesSolution, "x\n")
	start := time.Now()
	ups := collect(Run(context.Background(), Options{Root: root, Year: 2025, Day: 1, Part: 1, Animate: true, Unpaced: true}))
	assert.Len(t, eventsOf(ups, aoc.EventFrame), 60)
	assert.Less(t, time.Since(start)-buildTime(ups), time.Second, "60 paced frames would take 2s")
}
```

`framesSolution` is a new const: part 1 loops `for i := range 60 { ctx.Frame(fmt.Sprint(i)) }` and returns 0. `buildTime(ups)` returns the `Took` of the `Built` update (add as a test helper).

- [ ] **Step 2: Run to verify they fail**

Run: `go test ./aoc ./internal/runner -run 'Unpaced'`
Expected: compile errors (`unknown field unpaced`, `unknown field Unpaced`).

- [ ] **Step 3: Implement**

Add `unpaced bool` to `Ctx` and `runner`; `FrameFunc` skips the wait when `c.unpaced`. `Run` registers `fs.Bool("unpaced", false, "with -animate: send frames without pacing (for recording)")`. Add `Unpaced bool // with Animate: send frames as fast as they come (recording)` to `runner.Options`; `execute` appends `-unpaced` when `o.Animate && o.Unpaced`. Update the flag list in `Run`'s doc comment.

- [ ] **Step 4: Run tests**

Run: `go test ./aoc ./internal/runner`
Expected: PASS (all existing tests still pass, including `TestAnimatePacesFrames`).

- [ ] **Step 5: Commit**

```bash
git add aoc internal/runner
git commit -m "aoc: add -unpaced flag for recording animated runs"
```

---

### Task 2: Parse ANSI frames into cells

**Files:**
- Create: `internal/gifrec/cells.go`
- Test: `internal/gifrec/cells_test.go`

**Interfaces:**
- Produces:
  - `type cell struct { r rune; fg, bg uint8 }` — `fg`/`bg` are palette indexes (Task 3's palette constants; define them here: see below).
  - `func parseFrame(frame string) (rows [][]cell, width int)` — `width` is the widest row in display cells.
  - `palette.go` (created in this task, complete): `var palette color.Palette` (256 entries) and index constants `idxTransparent = 0`, `idxBackground = 1`, `idxForeground = 2`, `idxANSI = 3` (ANSI colour n, 0–15, is `idxANSI+n`); `func nearest(r, g, b uint8) uint8` for 256-colour (`38;5;n` with n ≥ 16) and truecolor (`38;2;r;g;b`).

- [ ] **Step 1: Write the failing tests**

```go
func TestParseFramePlain(t *testing.T) {
	rows, w := parseFrame("ab\nc")
	assert.Equal(t, 2, w)
	require.Len(t, rows, 2)
	assert.Equal(t, cell{'a', idxForeground, idxBackground}, rows[0][0])
	assert.Equal(t, []cell{{'c', idxForeground, idxBackground}}, rows[1])
}

func TestParseFrameColours(t *testing.T) {
	rows, _ := parseFrame("\x1b[32mg\x1b[1;32mG\x1b[0mx\x1b[90md\x1b[1;30;43mY\x1b[7mR\x1b[0m")
	assert.Equal(t, uint8(idxANSI+2), rows[0][0].fg, "green")
	assert.Equal(t, uint8(idxANSI+10), rows[0][1].fg, "bold green is bright green")
	assert.Equal(t, cell{'x', idxForeground, idxBackground}, rows[0][2], "reset")
	assert.Equal(t, uint8(idxANSI+8), rows[0][3].fg, "90 is bright black")
	assert.Equal(t, cell{'Y', idxANSI + 8, idxANSI + 3}, rows[0][4], "bold black on yellow")
	assert.Equal(t, cell{'R', idxANSI + 3, idxANSI + 8}, rows[0][5], "reverse swaps")
}

func TestParseFrameExtendedColours(t *testing.T) {
	rows, _ := parseFrame("\x1b[38;5;196ma\x1b[38;2;255;0;0mb\x1b[48;5;4mc\x1b[39;49md")
	assert.Equal(t, nearest(255, 0, 0), rows[0][0].fg)
	assert.Equal(t, nearest(255, 0, 0), rows[0][1].fg)
	assert.Equal(t, uint8(idxANSI+4), rows[0][2].bg, "256-colour 0–15 are the ANSI colours")
	assert.Equal(t, cell{'d', idxForeground, idxBackground}, rows[0][3])
}

func TestParseFrameWidths(t *testing.T) {
	rows, w := parseFrame("a\n█·中\n")
	assert.Equal(t, 4, w, "中 is two cells wide")
	assert.Len(t, rows, 2, "trailing newline adds no row")
	assert.Equal(t, '中', rows[1][2].r)
	assert.Equal(t, rune(0), rows[1][3].r, "continuation cell of a wide rune")
}
```

- [ ] **Step 2: Run to verify they fail**

Run: `go test ./internal/gifrec`
Expected: compile errors (undefined `parseFrame`, `cell`, …).

- [ ] **Step 3: Implement `parseFrame`**

Walk the string with `ansi.DecodeSequence(s, state, p)` using one `ansi.NewParser()`; for CSI sequences with final byte `m`, apply SGR params (`p.Params()`); for printable sequences append a cell per grapheme using the returned `width` (pad wide runes with `rune(0)` continuation cells); `\n` starts a new row; ignore other control sequences. SGR handled: 0, 1 (bold: brightens fg 0–7 at render of each cell, i.e. resolve when the cell is emitted), 22, 7, 27, 30–37, 39, 40–47, 49, 90–97, 100–107, 38/48 with `;5;n` and `;2;r;g;b`. Reverse swaps resolved fg/bg when the cell is emitted. Strip one trailing newline. Write `palette.go` with the final colour table:
- background `#1e1e1e`, foreground `#cccccc`;
- ANSI 0–15: `#000000 #cd3131 #0dbc79 #e5e510 #2472c8 #bc3fbc #11a8cd #e5e5e5 #666666 #f14c4c #23d18b #f5f543 #3b8eea #d670d6 #29b8db #ffffff`;
- remaining 237 entries: the xterm 6×6×6 cube (216: levels 0,95,135,175,215,255) plus a 21-step grey ramp from `#080808` to `#eeeeee` (`8 + 11.5·i`, rounded);
- `nearest` = smallest squared RGB distance over indexes 1–255, memoised in a `map[[3]uint8]uint8`; 256-colour n ≥ 16 maps through the xterm 256 RGB formula, then `nearest`.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/gifrec`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/gifrec
git commit -m "gifrec: parse ANSI text frames into coloured cells"
```

---

### Task 3: Render cells to a paletted image

**Files:**
- Create: `internal/gifrec/render.go`
- Modify: `go.mod`, `go.sum` (`go get golang.org/x/image`)
- Test: `internal/gifrec/render_test.go`

**Interfaces:**
- Consumes: `cell`, `parseFrame`, palette constants, `palette` (`color.Palette` of 256 entries from Task 2's `palette.go`).
- Produces:
  - `const cellW, cellH = 7, 13`; `const marginX, marginY = cellW, cellH`.
  - `func canvasSize(cols, rows int) (w, h int)` = `cols*cellW + 2*marginX`, `rows*cellH + 2*marginY`.
  - `func render(dst *image.Paletted, rows [][]cell)` — fills all of `dst` with `idxBackground`, then for each cell fills its rect `(marginX+x*cellW, marginY+y*cellH)` with `bg` and draws the glyph in `fg` using `basicfont.Face7x13` (glyph mask from `Face.Glyph`; draw where mask alpha ≥ 0x80). Continuation cells (`r == 0`) draw background only.

- [ ] **Step 1: Write the failing tests**

```go
func TestCanvasSize(t *testing.T) {
	w, h := canvasSize(140, 140)
	assert.Equal(t, 140*7+14, w)
	assert.Equal(t, 140*13+26, h)
}

func TestRenderColoursAndGlyphs(t *testing.T) {
	rows, cols := parseFrame("\x1b[1;30;43m|\x1b[0m ")
	w, h := canvasSize(cols, len(rows))
	img := image.NewPaletted(image.Rect(0, 0, w, h), palette)
	render(img, rows)
	assert.Equal(t, uint8(idxBackground), img.ColorIndexAt(0, 0), "margin is background")
	inCell := countIndexes(img, image.Rect(marginX, marginY, marginX+cellW, marginY+cellH))
	assert.Positive(t, inCell[idxANSI+3], "yellow background")
	assert.Positive(t, inCell[idxANSI+8], "the | glyph in bright black")
	space := countIndexes(img, image.Rect(marginX+cellW, marginY, marginX+2*cellW, marginY+cellH))
	assert.Equal(t, map[uint8]int{idxBackground: cellW * cellH}, space)
}

func TestRenderUnknownRune(t *testing.T) {
	rows, cols := parseFrame("中🎄")
	w, h := canvasSize(cols, len(rows))
	img := image.NewPaletted(image.Rect(0, 0, w, h), palette)
	assert.NotPanics(t, func() { render(img, rows) })
}
```

`countIndexes(img, rect) map[uint8]int` is a test helper.

- [ ] **Step 2: Run to verify they fail**

Run: `go test ./internal/gifrec -run Render\|Canvas`
Expected: compile errors (undefined `canvasSize`, `render`).

- [ ] **Step 3: Implement** `canvasSize` and `render` as specified in Interfaces; `go get golang.org/x/image@latest && go mod tidy`.

- [ ] **Step 4: Run tests**

Run: `go test ./internal/gifrec`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add go.mod go.sum internal/gifrec
git commit -m "gifrec: render cells with a bitmap font"
```

---

### Task 4: Recorder and streaming delta GIF writer

**Files:**
- Create: `internal/gifrec/gif.go` (low-level writer), `internal/gifrec/recorder.go` (public API)
- Test: `internal/gifrec/recorder_test.go`

**Interfaces:**
- Consumes: `parseFrame`, `canvasSize`, `render`, `palette`, `idxTransparent`.
- Produces (public, used by Task 5 and later the TUI):

```go
// Recorder collects text frames and writes them as an animated GIF.
type Recorder struct{ /* frames []string; delays []int */ }

func NewRecorder() *Recorder
func (r *Recorder) Add(frame string)   // identical to the previous frame: adds 3 to its delay instead
func (r *Recorder) Len() int           // distinct frames so far
type Stats struct{ Frames, Width, Height int }
func (r *Recorder) WriteTo(w io.Writer) (Stats, error) // error if Len() == 0
```

- Low-level, in `gif.go`: `type gifWriter struct{...}`; `func newGIFWriter(w io.Writer, width, height int, pal color.Palette) (*gifWriter, error)` writes `GIF89a`, logical screen descriptor with global colour table flag and size 7 (256 entries), the palette, and the NETSCAPE2.0 application extension with loop count 0; `func (g *gifWriter) frame(img *image.Paletted, delay int) error` writes a graphic control extension (disposal method 1 "do not dispose", transparent flag set with index `idxTransparent`, delay), an image descriptor at `img.Rect.Min` with `img.Rect` size and no local table, LZW minimum code size 8, then `lzw.NewWriter(blocks, lzw.LSB, 8)` over `img.Pix` (row by row if `img.Stride != width`), where `blocks` splits output into ≤255-byte sub-blocks, followed by a 0 terminator; `func (g *gifWriter) close() error` writes trailer `0x3B`.

- [ ] **Step 1: Write the failing tests**

```go
func decode(t *testing.T, r *Recorder) (*gif.GIF, Stats) {
	var buf bytes.Buffer
	st, err := r.WriteTo(&buf)
	require.NoError(t, err)
	g, err := gif.DecodeAll(&buf)
	require.NoError(t, err)
	return g, st
}

// composite replays frames 0..n onto a canvas, honouring transparency, like a viewer.
func composite(g *gif.GIF, n int) *image.Paletted

func TestRecorderRoundTrip(t *testing.T) {
	r := NewRecorder()
	r.Add("ab\ncd")
	r.Add("ab\nc\x1b[32mX\x1b[0m")
	g, st := decode(t, r)
	assert.Equal(t, Stats{Frames: 2, Width: 2*7 + 14, Height: 2*13 + 26}, st)
	assert.Equal(t, st.Width, g.Config.Width)
	assert.Equal(t, 0, g.LoopCount)
	assert.Equal(t, []int{3, 300}, g.Delay)
	assert.Equal(t, image.Rect(marginX+cellW, marginY+cellH, marginX+2*cellW, marginY+2*cellH), g.Image[1].Rect, "only the changed cell")
	want := image.NewPaletted(image.Rect(0, 0, st.Width, st.Height), palette)
	rows, _ := parseFrame("ab\nc\x1b[32mX\x1b[0m")
	render(want, rows)
	assert.Equal(t, want.Pix, composite(g, 1).Pix)
}

func TestRecorderDedupesFrames(t *testing.T) {
	r := NewRecorder()
	r.Add("a"); r.Add("a"); r.Add("a"); r.Add("b")
	assert.Equal(t, 2, r.Len())
	g, _ := decode(t, r)
	assert.Equal(t, []int{9, 300}, g.Delay)
}

func TestRecorderGrowingFrames(t *testing.T) {
	r := NewRecorder()
	r.Add("abc\nabc")
	r.Add("a")
	g, st := decode(t, r)
	assert.Equal(t, 3*7+14, st.Width)
	want := image.NewPaletted(image.Rect(0, 0, st.Width, st.Height), palette)
	rows, _ := parseFrame("a")
	render(want, rows)
	assert.Equal(t, want.Pix, composite(g, 1).Pix, "cells beyond the smaller frame become background")
}

func TestRecorderUnchangedFrame(t *testing.T) {
	r := NewRecorder()
	r.Add("a"); r.Add("a\x1b[0m") // different text, same pixels
	g, _ := decode(t, r)
	assert.Len(t, g.Image, 2)
	assert.Equal(t, 1, g.Image[1].Rect.Dx()*g.Image[1].Rect.Dy(), "a 1×1 transparent frame")
}

func TestRecorderEmpty(t *testing.T) {
	_, err := NewRecorder().WriteTo(io.Discard)
	assert.Error(t, err)
}
```

- [ ] **Step 2: Run to verify they fail**

Run: `go test ./internal/gifrec -run Recorder`
Expected: compile errors (undefined `NewRecorder`).

- [ ] **Step 3: Implement**

`WriteTo`: pass 1 parses every frame to find max cols/rows → canvas. Pass 2: keep `prev`, `cur` full-canvas `*image.Paletted`; render each frame into `cur`; first frame written whole; afterwards compute the bounding box of pixels where `cur != prev` (empty box → 1×1 at origin), build a sub-image of that box where unchanged pixels are `idxTransparent` and changed ones copy `cur`, write it, then swap `prev`/`cur`. Last frame's delay is 300; others use their accumulated delay. Write through a `bufio.Writer` and a counting writer if useful for Stats (file size is measured by the CLI from the file).

- [ ] **Step 4: Run tests**

Run: `go test ./internal/gifrec`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/gifrec
git commit -m "gifrec: write delta-encoded animated GIFs"
```

---

### Task 5: `aoc gif` command

**Files:**
- Create: `cmd/aoc/gif.go`
- Modify: `cmd/aoc/main.go` (usage doc comment; `case "gif"` in `run`), `README.md` (document under the visualization text and in **Commands**)
- Test: `cmd/aoc/gif_test.go`

**Interfaces:**
- Consumes: `runner.Run`, `runner.Options{… Animate: true, Unpaced: true}`, `gifrec.NewRecorder/Add/Len/WriteTo`, `calendar.Dir`, `calendar.Validate`.
- Produces:

```go
type gifArgs struct {
	year, day, part, every int
	example                bool
	input, out             string
}
func parseGifArgs(fs *flag.FlagSet, year, day *int, args []string) (gifArgs, error) // validates; fills default out
// record runs the solution and returns the recorder; it never writes files.
func record(ctx context.Context, root string, a gifArgs, progress io.Writer) (*gifrec.Recorder, error)
func cmdGif(ctx context.Context, root string, a gifArgs) error // record, write a.out (relative paths are against root), print summary
```

- [ ] **Step 1: Write the failing tests**

```go
func TestGifArgs(t *testing.T) {
	parse := func(args ...string) (gifArgs, error) {
		fs := flag.NewFlagSet("gif", flag.ContinueOnError)
		y, d := fs.Int("year", 2026, ""), fs.Int("day", 9, "")
		return parseGifArgs(fs, y, d, args)
	}
	a, err := parse()
	require.NoError(t, err)
	assert.Equal(t, gifArgs{year: 2026, day: 9, part: 1, every: 1, out: filepath.Join("2026", "day09", "part1.gif")}, a)
	a, err = parse("-part", "2", "-example")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("2026", "day09", "part2-example.gif"), a.out)
	for _, bad := range [][]string{{"-example", "-input", "x"}, {"-part", "3"}, {"-every", "0"}, {"-day", "26"}} {
		_, err := parse(bad...)
		assert.Error(t, err, "%v", bad)
	}
}

func TestRecordNoFrames(t *testing.T) {
	// scratch module like internal/runner's module() helper, with a solution that never calls ctx.Frame
	root := scratchModule(t, noFramesSolution)
	_, err := record(context.Background(), root, gifArgs{year: 2025, day: 1, part: 1, every: 1}, io.Discard)
	assert.ErrorContains(t, err, "ctx.Frame")
}

func TestRecordEvery(t *testing.T) {
	root := scratchModule(t, tenFramesSolution) // part 1 sends frames "0".."9"
	rec, err := record(context.Background(), root, gifArgs{year: 2025, day: 1, part: 1, every: 3}, io.Discard)
	require.NoError(t, err)
	assert.Equal(t, 4, rec.Len(), "frames 0, 3, 6, 9")
}
```

`scratchModule` copies the pattern of `module()` in `internal/runner/runner_test.go` (same go.mod/replace/go.sum approach, day 2025/01, input `x\n`).

- [ ] **Step 2: Run to verify they fail**

Run: `go test ./cmd/aoc -run 'Gif|Record'`
Expected: compile errors (undefined `parseGifArgs`, `record`).

- [ ] **Step 3: Implement**

- `parseGifArgs`: flags `-part` (default 1, must be 1 or 2), `-example`, `-input`, `-o`, `-every` (default 1, ≥ 1); reject `-example` with `-input`; `calendar.Validate`. `-input` made absolute (like `aoc run`); `-example` sets input to `<day dir>/input_example.txt` (absolute from `root` in `cmdGif`/`record`, since runner needs an absolute path or one relative to the day dir — pass absolute). Default `out` as in the test (relative to repo root).
- `record`: `runner.Run` with `Animate: true, Unpaced: true`; `Add` frames of the chosen part, keeping frame indexes `0, every, 2·every, …`; print `Building…` / `Recording… N frames` (overwrite with `\r`, throttled) to `progress`; collect `Stderr` lines and `BuildFailed` text; on `Exited` with `Err != nil` return an error that includes the collected output; if `rec.Len() == 0` return `errors.New("the solution sent no frames: call ctx.Frame (or ctx.FrameFunc) to visualize")`.
- `cmdGif`: `record`, create `out` (relative paths resolved against `root`) via a temp file in the same dir + rename (so a failed write leaves no partial GIF), `WriteTo`, then print `wrote 2026/day09/part2.gif · 644 frames · 994×1846 px · 4.2 MB`; if size > 25 MiB, also print `warning: larger than 25 MB; try -every 2`.
- `main.go`: `case "gif"` builds `gifArgs` via `parseGifArgs(fs, year, day, args)` and calls `cmdGif(ctx, root, a)`; add the usage line `aoc gif [-year] [-day] [-part N] [-example | -input FILE] [-o FILE] [-every N]`.
- `README.md`: a short **Recording a GIF** paragraph after the full-screen visualization paragraph, and the command line in **Commands**.

- [ ] **Step 4: Run tests**

Run: `go test ./cmd/aoc ./internal/... ./aoc`
Expected: PASS.

- [ ] **Step 5: Manual check on day 9**

Run: `go run ./cmd/aoc gif -year 2026 -day 9 -part 2`
Expected: prints a summary with ~640 frames, ~994×1846 px, size under 25 MB; the GIF opens in a browser and plays the solve ending on the full loop. Delete the GIF afterwards unless the user wants to keep it.

- [ ] **Step 6: Commit**

```bash
git add cmd/aoc README.md
git commit -m "aoc gif: record a part's visualization as an animated GIF"
```
