package scaffold

import (
	"context"
	"errors"
	"time"

	"github.com/MueR/adventofcode/internal/api"
	"github.com/MueR/adventofcode/internal/calendar"
)

// Fetched is what Fetch did.
type Fetched struct {
	Result
	Puzzle *api.Puzzle // nil when the puzzle could not be fetched
	Locked bool        // the puzzle is not unlocked yet; only code was scaffolded
}

// Fetch downloads the puzzle and input (when unlocked) and writes the day's
// files. With refresh the puzzle page bypasses the cache, so part 2 shows up
// after solving part 1. Download problems are returned joined in err, but
// files are still written with whatever was available.
func Fetch(ctx context.Context, c *api.Client, root string, year, day int, refresh bool) (Fetched, error) {
	var f Fetched
	if err := calendar.Validate(year, day); err != nil {
		return f, err
	}
	d := Day{Year: year, Day: day}
	var errs []error
	if !calendar.Unlocked(year, day, time.Now()) {
		f.Locked = true
	} else {
		var err error
		if d.Puzzle, err = c.Puzzle(ctx, year, day, refresh); err != nil {
			errs = append(errs, err)
		}
		if d.Input, err = c.Input(ctx, year, day); err != nil {
			errs = append(errs, err)
		}
	}
	f.Puzzle = d.Puzzle
	res, err := Write(root, d)
	f.Result = res
	return f, errors.Join(append(errs, err)...)
}
