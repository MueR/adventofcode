package tui

import (
	"net/http"
	"net/http/httptest"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/MueR/adventofcode/internal/api"
	"github.com/MueR/adventofcode/internal/state"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func press(d *dayModel, k string) tea.Cmd {
	return d.update(tea.KeyPressMsg{Code: rune(k[0]), Text: k})
}

// fakeSite answers every submission with the given page and counts posts.
func fakeSite(t *testing.T, page string) (*api.Client, *int) {
	posts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		posts++
		_, _ = w.Write([]byte("<main><article><p>" + page + "</p></article></main>"))
	}))
	t.Cleanup(srv.Close)
	return &api.Client{BaseURL: srv.URL, Session: "x", HTTP: srv.Client()}, &posts
}

// runCmd executes a command tree and returns the submitDoneMsg it produces.
func runCmd(cmd tea.Cmd) tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			if m := runCmd(c); m != nil {
				if _, ok := m.(submitDoneMsg); ok {
					return m
				}
			}
		}
		return nil
	}
	return msg
}

func dayWithAnswer(t *testing.T, client *api.Client) *dayModel {
	store, err := state.Open(t.TempDir())
	require.NoError(t, err)
	d := newDay(t.TempDir(), 2025, 1, client, store)
	d.resize(100, 30, newStyles(true))
	d.parts[0].status, d.parts[0].value = partDone, "1234"
	d.parts[0].input, d.parts[0].official = ownInput, true
	d.setTab(tabPart1)
	return d
}

func TestSubmitNeedsConfirmation(t *testing.T) {
	client, posts := fakeSite(t, "That's the right answer!  You are one gold star closer.")
	d := dayWithAnswer(t, client)
	s := newStyles(true)

	assert.Nil(t, press(d, "s"))
	require.NotNil(t, d.confirm)
	view := ansi.Strip(d.view(s))
	assert.Contains(t, view, "Submit part 1 of 2025 day 1?")
	assert.Contains(t, view, "1234")

	assert.Equal(t, statusMsg{"submission cancelled", false}, press(d, "n")())
	assert.Nil(t, d.confirm)
	assert.Zero(t, *posts, "nothing is sent without confirming")

	press(d, "s")
	msg := runCmd(press(d, "y"))
	require.IsType(t, submitDoneMsg{}, msg)
	assert.Equal(t, 1, *posts)

	d.update(msg)
	assert.Equal(t, 1, d.celebrate, "a correct answer starts the star burst")
	assert.Contains(t, ansi.Strip(d.view(s)), "That's the right answer!")
	assert.Equal(t, "1234", d.store.Part(2025, 1, 1).Solved)

	for range celebrateFrames + 1 {
		d.update(celebrateMsg{})
	}
	assert.Zero(t, d.celebrate, "the burst ends")
}

func TestSubmitRefusals(t *testing.T) {
	client, posts := fakeSite(t, "That's not the right answer; your answer is too high.  Please wait one minute before trying again.")
	d := dayWithAnswer(t, client)

	d.parts[0].example = true
	assert.Contains(t, press(d, "s")().(statusMsg).text, "example input")
	d.parts[0].example = false

	press(d, "1") // Puzzle tab: no part to submit
	assert.Contains(t, press(d, "s")().(statusMsg).text, "switch to the Part 1 or Part 2 tab")
	press(d, "3")
	assert.Contains(t, press(d, "s")().(statusMsg).text, "part 2 has no answer yet")

	press(d, "2")
	press(d, "s")
	d.update(runCmd(press(d, "y")))
	assert.Equal(t, 1, *posts)
	view := ansi.Strip(d.view(newStyles(true)))
	assert.Contains(t, view, "1 wrong · answer in ?..1233")
	assert.Contains(t, view, "cooldown 00:01:00")

	// During the cooldown a new answer is refused before any dialog opens.
	d.parts[0].value = "1000"
	msg := press(d, "s")().(statusMsg)
	assert.True(t, msg.err)
	assert.Contains(t, msg.text, "cooldown")
	assert.Nil(t, d.confirm)
	assert.Equal(t, 1, *posts, "the site is not contacted during a cooldown")
}

func TestSubmitRefusesOtherInputs(t *testing.T) {
	client, posts := fakeSite(t, "That's the right answer!")
	d := dayWithAnswer(t, client)
	d.parts[0].input, d.parts[0].official = "input_big.txt", false

	msg := press(d, "s")().(statusMsg)
	assert.True(t, msg.err)
	assert.Contains(t, msg.text, "came from input_big.txt, not your puzzle input")
	assert.Nil(t, d.confirm)
	assert.Zero(t, *posts)
	assert.Contains(t, ansi.Strip(d.view(newStyles(true))), "input_big.txt · not submittable")
}
