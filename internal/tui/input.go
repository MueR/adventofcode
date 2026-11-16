package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/bubbles/v2/filepicker"
	bubblekey "charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// The input dialog (key i) chooses which file r/R run on: the day's own
// input.txt, the example, any other input*.txt in the day folder (such as
// larger, generated data sets), or any file found with the file browser.
// Only runs on the day's own input.txt can be submitted.

const (
	ownInput     = "input.txt"
	exampleInput = "input_example.txt"
)

type inputChoice struct {
	name string // shown in the list
	path string // absolute path; empty for "Browse…"
	size int64
}

type inputDialog struct {
	choices  []inputChoice
	sel      int
	browsing bool
	picker   filepicker.Model
}

// openInputs lists the candidate inputs and opens the dialog.
func (d *dayModel) openInputs() tea.Cmd {
	dlg := &inputDialog{}
	entries, _ := os.ReadDir(d.dir)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, "input") || !strings.HasSuffix(name, ".txt") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		dlg.choices = append(dlg.choices, inputChoice{name: name, path: filepath.Join(d.dir, name), size: info.Size()})
	}
	slices.SortStableFunc(dlg.choices, func(a, b inputChoice) int {
		if ra, rb := inputRank(a.name), inputRank(b.name); ra != rb {
			return ra - rb
		}
		return strings.Compare(a.name, b.name)
	})
	// A file picked with the browser earlier stays in the list.
	if cur := d.inputPath(); !slices.ContainsFunc(dlg.choices, func(c inputChoice) bool { return c.path == cur }) {
		if info, err := os.Stat(cur); err == nil {
			dlg.choices = append(dlg.choices, inputChoice{name: d.inputName(), path: cur, size: info.Size()})
		}
	}
	dlg.choices = append(dlg.choices, inputChoice{name: "Browse…"})
	for i, c := range dlg.choices {
		if c.path == d.inputPath() {
			dlg.sel = i
		}
	}
	d.inputs = dlg
	return nil
}

// inputRank orders input.txt first, then the example, then everything else.
func inputRank(name string) int {
	switch name {
	case ownInput:
		return 0
	case exampleInput:
		return 1
	}
	return 2
}

// inputPath is the file r and R run on.
func (d *dayModel) inputPath() string {
	if d.input != "" {
		return d.input
	}
	return filepath.Join(d.dir, ownInput)
}

// inputName is how the selected input is shown: relative to the day folder
// when it lives there, otherwise with ~ for the home directory.
func (d *dayModel) inputName() string { return displayPath(d.dir, d.inputPath()) }

func displayPath(dir, path string) string {
	if rel, err := filepath.Rel(dir, path); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(path, home+string(filepath.Separator)) {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}

// selectInput makes path the input for r and R.
func (d *dayModel) selectInput(path string) tea.Cmd {
	d.inputs = nil
	if path == filepath.Join(d.dir, ownInput) {
		path = ""
	}
	d.input = path
	return status(fmt.Sprintf("input: %s · r runs it", d.inputName()), false)
}

func (d *dayModel) inputKey(msg tea.KeyPressMsg) tea.Cmd {
	dlg := d.inputs
	if dlg.browsing {
		if keyName(msg) == "esc" {
			dlg.browsing = false
			return nil
		}
		var cmd tea.Cmd
		dlg.picker, cmd = dlg.picker.Update(msg)
		if ok, path := dlg.picker.DidSelectFile(msg); ok {
			return d.selectInput(path)
		}
		return cmd
	}
	switch keyName(msg) {
	case "esc", "q", "i":
		d.inputs = nil
	case "up", "k":
		dlg.sel = (dlg.sel + len(dlg.choices) - 1) % len(dlg.choices)
	case "down", "j":
		dlg.sel = (dlg.sel + 1) % len(dlg.choices)
	case "enter", "space":
		c := dlg.choices[dlg.sel]
		if c.path != "" {
			return d.selectInput(c.path)
		}
		return d.browse()
	}
	return nil
}

// browse opens the file browser in the day folder.
func (d *dayModel) browse() tea.Cmd {
	fp := filepicker.New()
	fp.CurrentDirectory = d.dir
	fp.ShowPermissions = false
	fp.AutoHeight = false
	fp.SetHeight(max(d.h-12, 5))
	// esc closes the browser instead of going up a directory.
	fp.KeyMap.Back = bubblekey.NewBinding(bubblekey.WithKeys("h", "backspace", "left"))
	d.inputs.picker = fp
	d.inputs.browsing = true
	return fp.Init()
}

// inputBox renders the dialog.
func (d *dayModel) inputBox(s styles) string {
	dlg := d.inputs
	box := s.pane.BorderForeground(s.gold.GetForeground()).Padding(1, 2)
	if dlg.browsing {
		body := lipgloss.JoinVertical(lipgloss.Left,
			s.bold.Render("Choose an input file"),
			s.dim.Render(displayPath(d.dir, dlg.picker.CurrentDirectory)),
			"",
			dlg.picker.View(),
			"",
			s.keys("↑↓", "move", "→/enter", "open", "←", "up", "esc", "back"),
		)
		return box.Width(min(d.w-4, 90)).Render(body)
	}
	var rows []string
	for i, c := range dlg.choices {
		cursor := "  "
		if i == dlg.sel {
			cursor = s.gold.Render("▸ ")
		}
		name := c.name
		switch {
		case c.path == "":
			name = s.accent.Render(name)
		case c.path == d.inputPath():
			name = s.gold.Render(name) + s.dim.Render("  (current)")
		default:
			name = s.text.Render(name)
		}
		size := ""
		if c.path != "" {
			size = s.dim.Render(fmtSize(c.size))
		}
		rows = append(rows, cursor+name+"  "+size)
	}
	body := lipgloss.JoinVertical(lipgloss.Left,
		s.bold.Render(fmt.Sprintf("Input for %d day %d", d.year, d.day)),
		s.dim.Render("Only runs on input.txt can be submitted."),
		"",
		strings.Join(rows, "\n"),
		"",
		s.keys("↑↓", "move", "enter", "select", "esc", "cancel"),
	)
	return box.Render(body)
}

func fmtSize(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}
