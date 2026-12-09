package gifrec

import (
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// cell is one character position of a text frame. r is 0 for the second
// half of a wide character. fg and bg are palette indexes.
type cell struct {
	r      rune
	fg, bg uint8
}

// sgr is the text style set by ANSI SGR sequences.
type sgr struct {
	fg, bg        uint8
	bold, reverse bool
}

func defaultStyle() sgr { return sgr{fg: idxForeground, bg: idxBackground} }

// colours resolves bold (brightens the 8 basic colours) and reverse video.
func (s sgr) colours() (fg, bg uint8) {
	fg, bg = s.fg, s.bg
	if s.bold && fg >= idxANSI && fg < idxANSI+8 {
		fg += 8
	}
	if s.reverse {
		fg, bg = bg, fg
	}
	return fg, bg
}

// apply updates the style from the parameters of one SGR sequence.
func (s *sgr) apply(params []int) {
	if len(params) == 0 {
		params = []int{0}
	}
	for i := 0; i < len(params); i++ {
		switch p := params[i]; {
		case p == 0:
			*s = defaultStyle()
		case p == 1:
			s.bold = true
		case p == 22:
			s.bold = false
		case p == 7:
			s.reverse = true
		case p == 27:
			s.reverse = false
		case p >= 30 && p <= 37:
			s.fg = uint8(idxANSI + p - 30)
		case p == 39:
			s.fg = idxForeground
		case p >= 40 && p <= 47:
			s.bg = uint8(idxANSI + p - 40)
		case p == 49:
			s.bg = idxBackground
		case p >= 90 && p <= 97:
			s.fg = uint8(idxANSI + 8 + p - 90)
		case p >= 100 && p <= 107:
			s.bg = uint8(idxANSI + 8 + p - 100)
		case p == 38 || p == 48:
			c, used, ok := extendedColour(params[i+1:])
			i += used
			if !ok {
				continue
			}
			if p == 38 {
				s.fg = c
			} else {
				s.bg = c
			}
		}
	}
}

// extendedColour reads the "5;n" or "2;r;g;b" after a 38 or 48.
func extendedColour(params []int) (c uint8, used int, ok bool) {
	at := func(i int) uint8 { return uint8(min(max(params[i], 0), 255)) }
	switch {
	case len(params) >= 2 && params[0] == 5:
		return colour256(int(at(1))), 2, true
	case len(params) >= 4 && params[0] == 2:
		return nearest(at(1), at(2), at(3)), 4, true
	}
	return 0, len(params), false
}

// parseFrame splits a text frame with ANSI colours into rows of cells and
// reports the width of the widest row in cells.
func parseFrame(frame string) (rows [][]cell, width int) {
	frame = strings.TrimSuffix(frame, "\n")
	p := ansi.NewParser()
	style := defaultStyle()
	var row []cell
	var state byte
	for len(frame) > 0 {
		seq, w, n, newState := ansi.DecodeSequence(frame, state, p)
		state, frame = newState, frame[n:]
		switch {
		case seq == "\n":
			rows, width = append(rows, row), max(width, len(row))
			row = nil
		case w > 0:
			r, _ := utf8.DecodeRuneInString(seq)
			fg, bg := style.colours()
			row = append(row, cell{r, fg, bg})
			for range w - 1 {
				row = append(row, cell{0, fg, bg})
			}
		case strings.HasPrefix(seq, "\x1b[") && ansi.Cmd(p.Command()).Final() == 'm':
			params := make([]int, 0, len(p.Params()))
			for _, prm := range p.Params() {
				params = append(params, prm.Param(0))
			}
			style.apply(params)
		}
	}
	return append(rows, row), max(width, len(row))
}
