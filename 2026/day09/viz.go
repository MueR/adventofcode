package main

import (
	"strings"

	"github.com/MueR/adventofcode/aoc"
)

// framesPerSweep is roughly how many frames a full deduction pass over the
// board takes, keeping playback of the real input around ten seconds.
const framesPerSweep = 300

const (
	ansiReset  = "\x1b[0m"
	ansiDim    = "\x1b[90m"
	ansiFresh  = "\x1b[1;32m" // decided since the previous frame
	ansiGuess  = "\x1b[1;30;43m"
	ansiFailed = "\x1b[1;37;41m"
)

// viz collects tiles that changed since the previous frame and sends a frame
// every stride changes. Clones of a board share it. All methods are no-ops on
// a nil viz, so the solver only pays for it in animated runs.
type viz struct {
	ctx     *aoc.Ctx
	stride  int
	pending int
	fresh   []bool
}

func (b *board) animate(ctx *aoc.Ctx) {
	if !ctx.Visualizing() {
		return
	}
	b.viz = &viz{ctx: ctx, stride: max(1, b.traces/framesPerSweep), fresh: make([]bool, len(b.cand))}
}

func (v *viz) touch(b *board, i int) {
	if v == nil {
		return
	}
	v.fresh[i] = true
	if v.pending++; v.pending >= v.stride {
		v.flush(b)
	}
}

// guess shows the tile the search just fixed, or, when failed, the guess it
// had to take back.
func (v *viz) guess(b *board, i int, failed bool) {
	if v == nil {
		return
	}
	style := ansiGuess
	if failed {
		style = ansiFailed
	}
	v.send(b, i, style)
}

func (v *viz) flush(b *board) {
	if v == nil {
		return
	}
	v.send(b, -1, "")
}

func (v *viz) send(b *board, mark int, markStyle string) {
	v.ctx.FrameFunc(func() string { return v.render(b, mark, markStyle) })
	v.pending = 0
	clear(v.fresh)
}

func (v *viz) render(b *board, mark int, markStyle string) string {
	var sb strings.Builder
	sb.Grow(len(b.cand) * 4)
	style := ""
	for i := range b.cand {
		ch, want := byte('.'), ansiDim
		switch k := b.known(i); {
		case b.wall[i]:
			ch = '#'
		case k >= 0:
			ch, want = shapes[k].char, ""
			if v.fresh[i] {
				want = ansiFresh
			}
		}
		if i == mark {
			want = markStyle
		}
		if want != style {
			sb.WriteString(ansiReset)
			sb.WriteString(want)
			style = want
		}
		sb.WriteByte(ch)
		if i%b.w == b.w-1 {
			if style != "" {
				sb.WriteString(ansiReset)
				style = ""
			}
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}
