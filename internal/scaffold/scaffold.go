// Package scaffold creates the files for a new day.
package scaffold

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/MueR/adventofcode/aoc"
	"github.com/MueR/adventofcode/internal/api"
	"github.com/MueR/adventofcode/internal/calendar"
)

//go:embed tmpl/*.tmpl
var tmplFS embed.FS

var templates = template.Must(template.New("").
	Funcs(template.FuncMap{"goString": goString}).
	ParseFS(tmplFS, "tmpl/*.tmpl"))

// Day describes what to write. Puzzle and Input are optional: without them the
// test has an empty example and no input.txt is written.
type Day struct {
	Year, Day int
	Puzzle    *api.Puzzle
	Input     []byte
}

// Result lists what Write did, relative to the repo root.
type Result struct {
	Created []string
	Updated []string
	Kept    []string // existing files that were left alone
}

// Write creates <root>/YYYY/dayNN with main.go and main_test.go (never
// overwritten), input.txt (written when missing) and README.md (always
// refreshed, since part 2 appears after solving part 1).
func Write(root string, d Day) (Result, error) {
	var res Result
	if err := calendar.Validate(d.Year, d.Day); err != nil {
		return res, err
	}
	rel := calendar.Dir(d.Year, d.Day)
	dir := filepath.Join(root, rel)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return res, err
	}

	data := struct {
		Year, Day int
		Samples   []string
	}{Year: d.Year, Day: d.Day}
	if d.Puzzle != nil {
		for _, s := range d.Puzzle.Samples {
			data.Samples = append(data.Samples, aoc.Trim(s))
		}
	}

	for _, name := range []string{"main.go", "main_test.go"} {
		path := filepath.Join(dir, name)
		if exists(path) {
			res.Kept = append(res.Kept, filepath.Join(rel, name))
			continue
		}
		var buf bytes.Buffer
		if err := templates.ExecuteTemplate(&buf, name+".tmpl", data); err != nil {
			return res, fmt.Errorf("rendering %s: %w", name, err)
		}
		src, err := format.Source(buf.Bytes())
		if err != nil {
			return res, fmt.Errorf("formatting %s: %w", name, err)
		}
		if err := os.WriteFile(path, src, 0o644); err != nil {
			return res, err
		}
		res.Created = append(res.Created, filepath.Join(rel, name))
	}

	if len(d.Input) > 0 {
		path := filepath.Join(dir, "input.txt")
		if exists(path) {
			res.Kept = append(res.Kept, filepath.Join(rel, "input.txt"))
		} else if err := os.WriteFile(path, d.Input, 0o644); err != nil {
			return res, err
		} else {
			res.Created = append(res.Created, filepath.Join(rel, "input.txt"))
		}
	}

	if d.Puzzle != nil {
		path := filepath.Join(dir, "README.md")
		existed := exists(path)
		md := d.Puzzle.Markdown + fmt.Sprintf("\n<https://adventofcode.com/%d/day/%d>\n", d.Year, d.Day)
		if err := os.WriteFile(path, []byte(md), 0o644); err != nil {
			return res, err
		}
		if existed {
			res.Updated = append(res.Updated, filepath.Join(rel, "README.md"))
		} else {
			res.Created = append(res.Created, filepath.Join(rel, "README.md"))
		}
	}
	return res, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, os.ErrNotExist)
}

// goString renders s as a Go string literal: a raw string when possible,
// a quoted string when s contains a backtick.
func goString(s string) string {
	if strings.Contains(s, "`") {
		return strconv.Quote(s)
	}
	return "`" + s + "`"
}
