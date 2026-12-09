package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/internal/calendar"
	"github.com/MueR/adventofcode/internal/gifrec"
	"github.com/MueR/adventofcode/internal/runner"
)

// forumLimit is the upload limit the GIFs are meant to fit under.
const forumLimit = 25 << 20

type gifArgs struct {
	year, day, part, every int
	example                bool
	input, out             string
}

// parseGifArgs parses the flags of `aoc gif` into fs, which already holds
// -year and -day, and fills in the default output path (relative to the repo root).
func parseGifArgs(fs *flag.FlagSet, year, day *int, args []string) (gifArgs, error) {
	part := fs.Int("part", 1, "part to record (1 or 2)")
	example := fs.Bool("example", false, "record a run on input_example.txt")
	input := fs.String("input", "", "record a run on this input file instead of input.txt")
	out := fs.String("o", "", "output file (default: <day dir>/part<N>[-example].gif)")
	every := fs.Int("every", 1, "keep every Nth frame, for smaller files (playback keeps its length)")
	if err := fs.Parse(args); err != nil {
		return gifArgs{}, err
	}
	a := gifArgs{year: *year, day: *day, part: *part, every: *every, example: *example, out: *out}
	switch {
	case *example && *input != "":
		return a, errors.New("use either -example or -input")
	case a.part != 1 && a.part != 2:
		return a, fmt.Errorf("-part must be 1 or 2, got %d", a.part)
	case a.every < 1:
		return a, fmt.Errorf("-every must be at least 1, got %d", a.every)
	}
	if err := calendar.Validate(a.year, a.day); err != nil {
		return a, err
	}
	if *input != "" {
		abs, err := filepath.Abs(*input)
		if err != nil {
			return a, err
		}
		a.input = abs
	}
	if a.out == "" {
		name := fmt.Sprintf("part%d", a.part)
		if a.example {
			name += "-example"
		}
		a.out = filepath.Join(calendar.Dir(a.year, a.day), name+".gif")
	}
	return a, nil
}

// record runs the solution with unpaced frames and collects the frames of
// the chosen part. It reports what it is doing on progress.
func record(ctx context.Context, root string, a gifArgs, progress io.Writer) (*gifrec.Recorder, error) {
	opts := runner.Options{Root: root, Year: a.year, Day: a.day, Part: a.part, Input: a.input, Example: a.example, Animate: true, Unpaced: true}
	if a.example {
		opts.Input = filepath.Join(root, calendar.Dir(a.year, a.day), "input_example.txt")
		if _, err := os.Stat(opts.Input); err != nil {
			return nil, fmt.Errorf("%w (open the day in the TUI and press e to create it from the puzzle)", err)
		}
	}

	rec := gifrec.NewRecorder(a.every)
	var output []string
	var runErr error
	seen := 0
	var lastReport time.Time
	for u := range runner.Run(ctx, opts) {
		switch u.Kind {
		case runner.Building:
			fmt.Fprintln(progress, "building…")
		case runner.BuildFailed, runner.Stderr:
			output = append(output, u.Text)
		case runner.Event:
			switch e := u.Event; {
			case e.T == aoc.EventFrame && e.Part == a.part:
				rec.Add(e.Frame)
				seen++
				if time.Since(lastReport) > 200*time.Millisecond {
					fmt.Fprintf(progress, "\rrecording… %d frames", seen)
					lastReport = time.Now()
				}
			case e.T == aoc.EventError:
				msg, _, _ := strings.Cut(e.Msg, "\n")
				runErr = errors.New(msg)
			}
		case runner.Exited:
			if runErr == nil {
				runErr = u.Err
			}
		}
	}
	if seen > 0 {
		fmt.Fprintf(progress, "\rrecording… %d frames\n", seen)
	}
	if runErr != nil {
		if len(output) > 0 {
			return nil, fmt.Errorf("%w\n%s", runErr, strings.Join(output, "\n"))
		}
		return nil, runErr
	}
	if rec.Len() == 0 {
		return nil, errors.New("the solution sent no frames: call ctx.Frame (or ctx.FrameFunc) to visualize")
	}
	return rec, nil
}

// cmdGif records a part's visualization and writes it to a.out (relative
// paths are against the repo root).
func cmdGif(ctx context.Context, root string, a gifArgs, progress io.Writer) error {
	rec, err := record(ctx, root, a, progress)
	if err != nil {
		return err
	}
	out := a.out
	if !filepath.IsAbs(out) {
		out = filepath.Join(root, out)
	}
	fmt.Fprintln(progress, "rendering…")
	// Write next to the target and rename, so a failure never leaves half a GIF.
	tmp, err := os.CreateTemp(filepath.Dir(out), filepath.Base(out)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	st, err := rec.Encode(tmp)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), out); err != nil {
		return err
	}
	info, err := os.Stat(out)
	if err != nil {
		return err
	}
	shown, _ := filepath.Rel(root, out)
	if strings.HasPrefix(shown, "..") || shown == "" {
		shown = out
	}
	fmt.Fprintf(progress, "wrote %s · %d frames · %d×%d px · %.1f MB\n", shown, st.Frames, st.Width, st.Height, float64(info.Size())/(1<<20))
	if info.Size() > forumLimit {
		fmt.Fprintf(progress, "warning: larger than 25 MB; try -every %d\n", 2*a.every)
	}
	return nil
}
