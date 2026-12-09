# Recording visualizations as animated GIFs

## Why
Visualizations live in the TUI. I want to post them on a forum, which needs
a file: the whole frame, not just the part that fits in the terminal. The forum
accepts up to **25 MB per file** and scales images to fit its box in the
browser, so the image doesn't have to be shown at 100% pixels.

## Goals
- `aoc gif` records one part's visualization to an animated GIF, using the input
  options `aoc run` already has.
- Every frame shows the whole board, drawn as real characters (day 9's pipe
  shapes must stay readable) in the solution's ANSI colours.
- Typical boards (e.g. day 9: 140×140 characters, ~650 frames) end up well under
  25 MB.
- Recording is fast: no 30 fps pacing.

## Non-goals
- A TUI key to record. Planned as the next step: it will just trigger the same
  recording as `aoc gif` (no realtime capture during playback), so keep the
  recording logic callable from code, not only from the CLI.
- Other formats (APNG, WebP, MP4).
- Changes to solutions: anything that calls `ctx.Frame` can be recorded.

## Anti-goals
- Holding every frame as a full image in memory (a 140×140 board is ~1.8 MB per
  frame at 7×13 px per character; ~650 frames would take over 1 GB).
- Changing what normal runs, tests or live TUI playback do.

## Approaches
1. **`aoc gif` subcommand** that runs the solution through the existing runner
   in JSON mode and turns frames into a GIF. **Picked**: fast, scriptable,
   no solution changes, and the GIF code can serve the TUI later.
2. TUI key. Later, on top of 1: a trigger for the same unpaced recording, not
   a capture of live playback.
3. `-gif FILE` flag on the solution binary, encoding inside `aoc.Ctx`.
   Rejected: puts image encoding into the package every solution imports and
   can't be reused by the TUI.

## Design
- **Command:** `aoc gif [-year Y] [-day D] [-part N] [-example | -input FILE] [-o FILE] [-every N]`.
  - `-part` defaults to 1.
  - `-o` defaults to `YYYY/dayNN/part<N>.gif`, or `part<N>-example.gif` for example runs.
  - `-every N` keeps every Nth frame (default 1), in case a GIF turns out too big.
  - Afterwards it prints the path, frame count, pixel size and file size,
    and warns when the file is over 25 MB.
  - Exits with an error if the solution sent no frames.
- **Unpaced frames:** add an `-unpaced` flag to `aoc.Run` (only valid with
  `-animate`). The solution then sends every frame immediately instead of
  sleeping to hold 30 fps. Add a `runner.Options` field to pass it.
- **New package `internal/gifrec`** (reusable by the TUI later), which takes
  frame strings one at a time:
  - Parses ANSI SGR colours with `charmbracelet/x/ansi`, supporting the 16
    standard and bright colours, 256 colours and truecolor, including bold
    as bright and reversed/background colours (day 9 uses black-on-yellow and
    white-on-red).
  - Draws characters with `golang.org/x/image/font/basicfont` (7×13 px per
    character; new dependency `golang.org/x/image`).
  - Uses a dark background and a light grey default foreground.
  - Uses one global palette: the 16 ANSI colours plus a fixed colour cube, with
    other colours mapped to the nearest entry.
  - The canvas size is the largest frame seen, plus a small margin, with
    frames aligned top-left.
  - Keeps only the frame **text** while recording (identical consecutive frames
    collapse into a longer delay), because the canvas size must be known before the
    GIF header is written. At the end it renders and writes the frames one at a
    time, so only the previous and current image are in memory. Each frame after
    the first holds only the bounding box of pixels that changed since the previous
    frame, with unchanged pixels inside that box transparent.
  - Plays at ~33 fps (3/100 s per frame), holds the last frame for 3 s and
    loops forever.
- **Where it can be found:** document the command in the README alongside the
  existing visualization section, and in `cmd/aoc` usage.

## Left to the builder
- Writing GIF frames one at a time: the standard `image/gif` package only encodes
  a finished list of frames, so write a minimal GIF writer on top of `compress/lzw`
  (decided in the plan).
- Colour hex values for the dark background, default foreground and ANSI colours.
- Unicode characters outside the font's range: draw them as the font's fallback glyph.
- Tests: ANSI parsing to colours, rendering a small frame, and a round-trip
  (encode a few frames, decode with `image/gif`, check frame count, size and pixels).
