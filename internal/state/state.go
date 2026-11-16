// Package state remembers submission attempts in .aoc/state.json, so the
// framework can refuse answers that are certain to be wrong before they cost a
// cooldown: repeats of rejected answers, numbers outside the known too-high /
// too-low bounds, and anything submitted while a cooldown is still running.
package state

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/MueR/adventofcode/internal/api"
)

// Attempt is one submission.
type Attempt struct {
	Answer  string    `json:"answer"`
	Verdict string    `json:"verdict"`
	Hint    string    `json:"hint,omitempty"`
	At      time.Time `json:"at"`
}

// Part is what is known about one part of one puzzle.
type Part struct {
	Attempts    []Attempt `json:"attempts,omitempty"`
	Solved      string    `json:"solved,omitempty"` // the accepted answer, or "?" if solved elsewhere
	Above       *int64    `json:"above,omitempty"`  // the answer is greater than this (was "too low")
	Below       *int64    `json:"below,omitempty"`  // the answer is less than this (was "too high")
	NextAllowed time.Time `json:"next_allowed,omitzero"`
}

// Store is the state file. Methods are safe for concurrent use.
type Store struct {
	path string
	mu   sync.Mutex
	days map[string]*[2]Part // key "2025/01"
}

// Open loads <root>/.aoc/state.json; a missing file is an empty store.
func Open(root string) (*Store, error) {
	s := &Store{path: filepath.Join(root, ".aoc", "state.json"), days: map[string]*[2]Part{}}
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &s.days); err != nil {
		return nil, fmt.Errorf("reading %s: %w", s.path, err)
	}
	return s, nil
}

func key(year, day int) string { return fmt.Sprintf("%d/%02d", year, day) }

// Part returns a copy of the state of one part (1 or 2).
func (s *Store) Part(year, day, part int) Part {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := s.days[key(year, day)]; d != nil {
		p := d[part-1]
		p.Attempts = append([]Attempt(nil), p.Attempts...)
		return p
	}
	return Part{}
}

// Stars returns how many parts of the day are known to be solved.
func (s *Store) Stars(year, day int) (n int) {
	for part := 1; part <= 2; part++ {
		if s.Part(year, day, part).Solved != "" {
			n++
		}
	}
	return n
}

// MinWrongCooldown is the shortest wait the site imposes after a wrong answer.
const MinWrongCooldown = time.Minute

// Submit is the only way answers leave the machine: it checks the answer
// (refusing known-wrong answers, out-of-bounds numbers and anything during a
// cooldown), submits it, and records the outcome. It returns a *Refusal
// without contacting the site when the check fails.
func (s *Store) Submit(ctx context.Context, c *api.Client, year, day, part int, answer string, accepted []string) (api.SubmitResult, error) {
	if err := s.Check(year, day, part, answer, accepted, time.Now()); err != nil {
		return api.SubmitResult{}, err
	}
	r, err := c.Submit(ctx, year, day, part, answer)
	if err != nil {
		return r, err
	}
	return r, s.Record(year, day, part, answer, r, time.Now())
}

// Refusal explains why an answer should not be submitted.
type Refusal struct{ Reason string }

func (r *Refusal) Error() string { return r.Reason }

// Check decides whether answer may be submitted for a part. accepted lists
// answers the puzzle page shows as already accepted (index 0 = part 1); pass
// nil when unknown. A non-nil error is a *Refusal.
func (s *Store) Check(year, day, part int, answer string, accepted []string, now time.Time) error {
	answer = strings.TrimSpace(answer)
	p := s.Part(year, day, part)
	refuse := func(format string, args ...any) error { return &Refusal{fmt.Sprintf(format, args...)} }

	if answer == "" {
		return refuse("no answer to submit")
	}
	if part == 2 && s.Part(year, day, 1).Solved == "" && len(accepted) == 0 {
		return refuse("solve part 1 first")
	}
	solved := p.Solved
	if part <= len(accepted) {
		solved = accepted[part-1]
	}
	switch {
	case solved == answer:
		return refuse("part %d is already solved with this answer", part)
	case solved == "?":
		return refuse("part %d is already solved", part)
	case solved != "":
		return refuse("part %d is already solved (accepted answer: %s)", part, solved)
	}
	if wait := p.NextAllowed.Sub(now); wait > 0 {
		return refuse("cooldown: wait %s before the next attempt", wait.Round(time.Second))
	}
	for _, a := range p.Attempts {
		if a.Answer == answer && a.Verdict == api.Wrong.String() {
			return refuse("%s was already rejected%s", answer, hintSuffix(a.Hint))
		}
	}
	if n, err := strconv.ParseInt(answer, 10, 64); err == nil {
		if p.Below != nil && n >= *p.Below {
			return refuse("%s is too high: %d was already too high", answer, *p.Below)
		}
		if p.Above != nil && n <= *p.Above {
			return refuse("%s is too low: %d was already too low", answer, *p.Above)
		}
	}
	return nil
}

func hintSuffix(hint string) string {
	if hint == "" {
		return ""
	}
	return " (" + hint + ")"
}

// Record stores the outcome of a submission and saves the file.
func (s *Store) Record(year, day, part int, answer string, r api.SubmitResult, now time.Time) error {
	answer = strings.TrimSpace(answer)
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.days[key(year, day)]
	if d == nil {
		d = &[2]Part{}
		s.days[key(year, day)] = d
	}
	p := &d[part-1]
	p.Attempts = append(p.Attempts, Attempt{Answer: answer, Verdict: r.Verdict.String(), Hint: r.Hint, At: now})
	wait := r.Wait
	if r.Verdict == api.Wrong {
		// Every wrong answer starts a cooldown on the site. Never record less
		// than the minimum, even if the wait could not be read from the page.
		wait = max(wait, MinWrongCooldown)
	}
	if wait > 0 {
		p.NextAllowed = now.Add(wait)
	}

	switch r.Verdict {
	case api.Correct:
		p.Solved = answer
		p.NextAllowed = time.Time{}
	case api.AlreadySolved:
		if p.Solved == "" {
			p.Solved = "?"
		}
	case api.Wrong:
		if n, err := strconv.ParseInt(answer, 10, 64); err == nil {
			switch r.Hint {
			case "too high":
				if p.Below == nil || n < *p.Below {
					p.Below = &n
				}
			case "too low":
				if p.Above == nil || n > *p.Above {
					p.Above = &n
				}
			}
		}
	}
	return s.save()
}

// save writes the file atomically. Callers hold mu.
func (s *Store) save() error {
	b, err := json.MarshalIndent(s.days, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
