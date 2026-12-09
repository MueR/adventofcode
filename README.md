# 🎄 Advent of Code 🎄

Year-agnostic Advent of Code framework in Go: solutions live in `YYYY/dayNN/`.

## Setup
Put your AoC session cookie in `AOC_SESSION_TOKEN` or `~/.config/aoc/session`, then:

```shell
go build -o bin/aoc ./cmd/aoc     # or: go install ./cmd/aoc
```

## TUI
```shell
aoc                      # calendar for the current event
aoc -year 2025 -day 1    # straight into a day
```
**Calendar:** `←↑↓→` select · `enter` open (fetches first if needed) · `n` scaffold/fetch · `[` `]` year · `q` quit

**Day:** four tabs: **Puzzle** (the puzzle text), **Part 1** and **Part 2** (visualization on the left;
result, timing, accepted answer, submissions, that part's tests and the build on the right) and **Output**
(logs, panics, build and test failures). Tab badges show status: ★ solved, a spinner while running, ✘ on
an error or failing test, ● on Output when there is something new to read. The day folder is watched:
saving any `.go` file or input re-runs both parts and the tests.

| Key | Action |
|---|---|
| `1`–`4`, `tab` / `shift+tab`, mouse click | switch tabs |
| `r` / `e` | run on `input.txt` / `input_example.txt` (created from the first sample when missing): only the current part on a part tab, both parts elsewhere |
| `R` / `E` | same, animated: the visualization plays back at 30 fps (timings are meaningless); `r` / `e` show none |
| `t` / `a` | run tests / run and test |
| `i` | choose the input for `r`/`R`: `input.txt`, the example, any other `input*.txt` in the day folder, or any file via Browse… |
| `s` | submit the answer of the current part tab (asks for confirmation) |
| `z` | full-screen visualization of the current part |
| `c` | copy the answer of the current part (elsewhere: the latest) to the clipboard |
| `x` | kill a running solution |
| `w` | toggle watching |
| `f` | re-fetch the puzzle (part 2 appears after solving part 1) |
| `↑↓ jk pgup pgdn ctrl+u ctrl+d g G`, mouse wheel | scroll the current tab · `←→ hl` / shift+wheel: sideways |
| `esc` | back to the calendar |

The full-screen visualization (`z` on a part tab) draws nothing but the frame, centered, without borders,
titles or status messages, which makes it suitable for screen recordings: start recording, press `R`
(or `E` for the example) to play that part back, and `esc` to leave. Frames larger than the screen
scroll with the usual keys or the mouse wheel.

**Recording a GIF.** `aoc gif -day 9 -part 2` runs the solution, records every frame of that part
(without the 30 fps pacing, so it takes about as long as the solve) and writes the whole frame, not just
what fits on screen, to `YYYY/dayNN/part2.gif` in the solution's colours. Each frame only stores what
changed, which keeps big boards small; the command prints the size and warns above 25 MB, in which case
`-every 2` keeps every second frame. `-example`, `-input FILE` and `-o FILE` work as you'd expect.

**Other inputs.** Larger or generated data sets can be dropped into the day folder as `input_<name>.txt`
(gitignored like the real input) and picked with `i`, or picked from anywhere with Browse…; the header
shows the current input. From the shell: `aoc run -input FILE`. Answers from anything but the day's own
`input.txt` are never submitted and not compared with accepted answers.

Results are compared with answers you've already had accepted on the site.

## Submitting
Nothing is ever submitted automatically. In a day, press `s` on the Part 1 or Part 2 tab to submit that
part's latest answer; a dialog shows the answer and only `y` sends it. From the shell: `aoc submit -part 1 [-year Y] [-day D] ANSWER`,
which asks for the same confirmation.

Every attempt is recorded in `.aoc/state.json` (gitignored), and answers are refused locally, without contacting
the site, when:
- they came from an example run or any input other than the day's own `input.txt`,
- the part is already solved,
- the same answer was already rejected,
- the number is outside the bounds learned from earlier "too high" / "too low" responses,
- the cooldown after a wrong answer is still running (at least one minute, or whatever the site said).

A correct answer refreshes the puzzle so part 2 shows up.

## Commands
Year and day default to today's puzzle.

```shell
aoc new   [-year Y] [-day D]   # scaffold YYYY/dayNN, fetch input + description
aoc fetch [-year Y] [-day D]   # refresh README.md (part 2 appears after solving part 1)
aoc test  [-year Y] [-day D]   # go test the day
aoc run   [-year Y] [-day D] [-part N] [-example | -input FILE]   # -example reads input_example.txt
aoc submit -part N [-year Y] [-day D] ANSWER        # asks for confirmation
aoc gif   [-year Y] [-day D] [-part N] [-example | -input FILE] [-o FILE] [-every N]   # record the visualization as a GIF
```

A solution is two functions:

```go
func main() { aoc.Run(part1, part2) }

func part1(ctx *aoc.Ctx, input string) any { ... }
func part2(ctx *aoc.Ctx, input string) any { ... }
```

Tests use `aoc/aoctest`; the input case is skipped while `input.txt` is missing or the answer is `nil`:

```go
func TestPart1(t *testing.T) {
	aoctest.Run(t, part1,
		aoctest.Example(example, 3),
		aoctest.Input(1195),
	)
}
```

`ctx` is nil-safe. `ctx.Logf`, `ctx.Progress` and `ctx.Frame` feed the TUI, and `ctx.Example()`
tells you whether you're running against example input. Frames are only sent in an animated run
(`R` / `E`), where every frame is played back at 30 fps; a normal run (`r` / `e`) shows no visualization
and pays nothing for it. Guard visualization-only work with `ctx.Visualizing()`. Inputs and puzzle text are gitignored,
per the AoC rules.

## Utilities (`pkg/`)
Coordinates: X to the right, Y downwards (row index).

| Package | What |
|---|---|
| `parse` | `Lines`, `Sections`, `Int`, `Ints` (signed, beware `3-5`), `UInts`, `IntLines`, `Digits`, `Cut` |
| `geom` | `Point`/`P(x,y)`, 8-way `Dir` (`Right()`, `Left()`, `Opposite()`, `ParseDir('^')`), `Pose` walker, `Point3` |
| `grid` | `Grid[T]` from `Parse`/`ParseFunc`/`Digits`; `At`, `Get`, `Set`, `All`, `Neighbors4/8`, `Ray`, `Find`, `Count`, rotate/transpose; `String()` works with `ctx.Frame` |
| `search` | `BFS`, `BFSMulti`, `Dijkstra`, `AStar` over any comparable node, `Result.Path`; `FindCycle` and `Nth` for "after a billion iterations" |
| `set` | `Set[T]` with `Add` returning whether it was new, union/intersect/difference |
| `heap` | generic priority queue: `New(less)`, `NewMin`, `NewMax` |
| `maths` | `Sum`, `Product`, `Abs`, `Sign`, `Mod` (always positive), `Pow`, `GCD`, `LCM`, `CRT`, `Concat`, `Digits`, primes |
