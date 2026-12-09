// Command aoc is the Advent of Code cockpit.
//
//	aoc [-year Y] [-day D]    start the TUI (on the calendar, or on a day with -day)
//	aoc new   [-year] [-day]  scaffold a day and fetch its input and description
//	aoc fetch [-year] [-day]  re-fetch the description (e.g. after solving part 1)
//	aoc run   [-year] [-day] [-part N] [-example | -input FILE]
//	aoc test  [-year] [-day]
//	aoc gif   [-year] [-day] [-part N] [-example | -input FILE] [-o FILE] [-every N]
//	aoc submit -part N [-year] [-day] ANSWER   (asks for confirmation)
//
// Year and day default to today's puzzle (or the nearest sensible one).
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/MueR/adventofcode/internal/api"
	"github.com/MueR/adventofcode/internal/calendar"
	"github.com/MueR/adventofcode/internal/scaffold"
	"github.com/MueR/adventofcode/internal/state"
	"github.com/MueR/adventofcode/internal/tui"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "aoc:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	root, err := repoRoot()
	if err != nil {
		return err
	}
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return cmdTUI(root, args)
	}

	cmd, args := args[0], args[1:]
	fs := flag.NewFlagSet("aoc "+cmd, flag.ExitOnError)
	defYear, defDay := calendar.Today(time.Now())
	year := fs.Int("year", defYear, "event year")
	day := fs.Int("day", defDay, "puzzle day")

	switch cmd {
	case "new":
		_ = fs.Parse(args)
		return cmdNew(ctx, root, *year, *day, false)
	case "fetch":
		_ = fs.Parse(args)
		return cmdNew(ctx, root, *year, *day, true)
	case "run":
		part := fs.Int("part", 0, "run only this part")
		example := fs.Bool("example", false, "run with example input (input_example.txt)")
		input := fs.String("input", "", "run on this input file instead of input.txt (e.g. a larger generated data set)")
		_ = fs.Parse(args)
		if *example && *input != "" {
			return errors.New("use either -example or -input")
		}
		if err := calendar.Validate(*year, *day); err != nil {
			return err
		}
		goArgs := []string{"run", "./" + calendar.Dir(*year, *day)}
		if *part != 0 {
			goArgs = append(goArgs, "-part", strconv.Itoa(*part))
		}
		label := "input.txt"
		switch {
		case *example:
			goArgs = append(goArgs, "-example", "-input", filepath.Join(calendar.Dir(*year, *day), "input_example.txt"))
			label = "input_example.txt"
		case *input != "":
			// go run executes in the repo root: make the path independent of it.
			abs, err := filepath.Abs(*input)
			if err != nil {
				return err
			}
			if _, err := os.Stat(abs); err != nil {
				return err
			}
			goArgs = append(goArgs, "-input", abs)
			label = *input
		}
		fmt.Printf("🎄 %d day %d · %s\n", *year, *day, label)
		return goCmd(ctx, root, goArgs...)
	case "submit":
		part := fs.Int("part", 0, "part to submit (1 or 2)")
		_ = fs.Parse(args)
		if fs.NArg() != 1 || (*part != 1 && *part != 2) {
			return errors.New("usage: aoc submit -part 1|2 [-year Y] [-day D] ANSWER")
		}
		return cmdSubmit(ctx, root, *year, *day, *part, fs.Arg(0))
	case "gif":
		a, err := parseGifArgs(fs, year, day, args)
		if err != nil {
			return err
		}
		return cmdGif(ctx, root, a, os.Stdout)
	case "test":
		_ = fs.Parse(args)
		if err := calendar.Validate(*year, *day); err != nil {
			return err
		}
		return goCmd(ctx, root, "test", "./"+calendar.Dir(*year, *day))
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
}

// cmdTUI starts the TUI on the calendar, or directly on a day when -day is given.
func cmdTUI(root string, args []string) error {
	fs := flag.NewFlagSet("aoc", flag.ExitOnError)
	defYear, defDay := calendar.Today(time.Now())
	year := fs.Int("year", defYear, "event year")
	day := fs.Int("day", defDay, "open this day directly")
	_ = fs.Parse(args)
	open := false
	fs.Visit(func(f *flag.Flag) { open = open || f.Name == "day" })
	if err := calendar.Validate(*year, min(*day, calendar.Days(*year))); err != nil {
		return err
	}
	store, err := state.Open(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: submitting disabled:", err)
	}
	return tui.Run(tui.Config{Root: root, Client: api.New(), State: store, Year: *year, Day: min(*day, calendar.Days(*year)), Open: open})
}

// cmdSubmit submits one answer after an explicit confirmation. The state store
// refuses known-wrong answers and anything during a cooldown first.
func cmdSubmit(ctx context.Context, root string, year, day, part int, answer string) error {
	if err := calendar.Validate(year, day); err != nil {
		return err
	}
	store, err := state.Open(root)
	if err != nil {
		return err
	}
	client := api.New()
	var accepted []string
	if p, ok := client.CachedPuzzle(year, day); ok {
		accepted = p.Answers
	}
	if err := store.Check(year, day, part, answer, accepted, time.Now()); err != nil {
		return err
	}

	fmt.Printf("Submit %q as the answer to %d day %d part %d? [y/N] ", answer, year, day, part)
	reply, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if r := strings.TrimSpace(reply); r != "y" && r != "Y" {
		return errors.New("cancelled")
	}

	res, err := store.Submit(ctx, client, year, day, part, answer, accepted)
	if err != nil {
		return err
	}
	fmt.Println(res.Message)
	switch res.Verdict {
	case api.Correct:
		fmt.Println("★ Correct! Refreshing the puzzle…")
		_, err := scaffold.Fetch(ctx, client, root, year, day, true)
		return err
	case api.Wrong, api.TooRecent:
		if res.Wait > 0 {
			fmt.Printf("Next attempt allowed in %s.\n", res.Wait)
		}
		return fmt.Errorf("answer not accepted (%s)", res.Verdict)
	}
	return nil
}

// cmdNew scaffolds a day. With refresh it bypasses the cached puzzle page so
// part 2 shows up after solving part 1.
func cmdNew(ctx context.Context, root string, year, day int, refresh bool) error {
	if err := calendar.Validate(year, day); err != nil {
		return err
	}
	f, err := scaffold.Fetch(ctx, api.New(), root, year, day, refresh)
	if f.Locked {
		fmt.Printf("⏳ %d day %d unlocks in %s; scaffolded without input\n",
			year, day, time.Until(calendar.Unlock(year, day)).Round(time.Second))
	}
	for _, p := range f.Created {
		fmt.Println("  created", p)
	}
	for _, p := range f.Updated {
		fmt.Println("  updated", p)
	}
	for _, p := range f.Kept {
		fmt.Println("  kept   ", p)
	}
	if f.Puzzle != nil {
		fmt.Printf("✨ %s (%d sample(s), %d part(s) visible)\n", f.Puzzle.Title, len(f.Puzzle.Samples), f.Puzzle.Parts)
	}
	return err
}

func goCmd(ctx context.Context, dir string, args ...string) error {
	c := exec.CommandContext(ctx, "go", args...)
	c.Dir = dir
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

// repoRoot walks up from the working directory to the directory holding go.mod.
func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("not inside the adventofcode repo (no go.mod found)")
		}
		dir = parent
	}
}
