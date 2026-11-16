// Package calendar knows when Advent of Code puzzles exist and unlock.
package calendar

import (
	"fmt"
	"time"
)

// FirstYear is the first Advent of Code event.
const FirstYear = 2015

// Zone is the time zone puzzles unlock in: midnight UTC-5.
var Zone = time.FixedZone("EST", -5*60*60)

// Days returns how many puzzles a year has. From 2025 on the event is 12 days long.
func Days(year int) int {
	if year >= 2025 {
		return 12
	}
	return 25
}

// Unlock returns the moment a puzzle becomes available.
func Unlock(year, day int) time.Time {
	return time.Date(year, time.December, day, 0, 0, 0, 0, Zone)
}

// Unlocked reports whether the puzzle is available at now.
func Unlocked(year, day int, now time.Time) bool {
	return !now.Before(Unlock(year, day))
}

// Latest returns the most recent year that has (or will have this December) puzzles.
func Latest(now time.Time) int {
	return now.In(Zone).Year()
}

// Today returns a sensible default year and day: today's puzzle during the
// event, the last puzzle of the latest finished event otherwise, and day 1 of
// the upcoming event during the run-up in November.
func Today(now time.Time) (year, day int) {
	now = now.In(Zone)
	year = now.Year()
	switch {
	case now.Month() == time.December && now.Day() <= Days(year):
		return year, now.Day()
	case now.Month() == time.December:
		return year, Days(year)
	case now.Month() == time.November:
		return year, 1
	default:
		return year - 1, Days(year - 1)
	}
}

// Validate checks that a puzzle exists for year and day.
func Validate(year, day int) error {
	if year < FirstYear {
		return fmt.Errorf("year %d is before the first Advent of Code (%d)", year, FirstYear)
	}
	if day < 1 || day > Days(year) {
		return fmt.Errorf("day must be 1 through %d for %d, got %d", Days(year), year, day)
	}
	return nil
}

// Dir returns the repo-relative directory of a solution, e.g. "2026/day01".
func Dir(year, day int) string {
	return fmt.Sprintf("%d/day%02d", year, day)
}
