package state

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/MueR/adventofcode/internal/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var t0 = time.Date(2025, 12, 1, 6, 0, 0, 0, time.UTC)

func refusal(t *testing.T, err error) string {
	t.Helper()
	var r *Refusal
	require.ErrorAs(t, err, &r)
	return r.Reason
}

func TestCheckAndRecord(t *testing.T) {
	root := t.TempDir()
	s, err := Open(root)
	require.NoError(t, err)

	require.NoError(t, s.Check(2025, 1, 1, "500", nil, t0))
	assert.Contains(t, refusal(t, s.Check(2025, 1, 2, "1", nil, t0)), "solve part 1 first")
	assert.Contains(t, refusal(t, s.Check(2025, 1, 1, " ", nil, t0)), "no answer")

	// 500 is too high, with a one minute cooldown.
	require.NoError(t, s.Record(2025, 1, 1, "500", api.SubmitResult{Verdict: api.Wrong, Hint: "too high", Wait: time.Minute}, t0))
	assert.Contains(t, refusal(t, s.Check(2025, 1, 1, "100", nil, t0.Add(30*time.Second))), "cooldown: wait 30s")

	later := t0.Add(2 * time.Minute)
	assert.Contains(t, refusal(t, s.Check(2025, 1, 1, "500", nil, later)), "already rejected (too high)")
	assert.Contains(t, refusal(t, s.Check(2025, 1, 1, "600", nil, later)), "600 is too high")
	require.NoError(t, s.Check(2025, 1, 1, "499", nil, later))
	require.NoError(t, s.Check(2025, 1, 1, "not-a-number", nil, later), "bounds only apply to numbers")

	// 100 is too low: now the answer must be in 101..499.
	require.NoError(t, s.Record(2025, 1, 1, "100", api.SubmitResult{Verdict: api.Wrong, Hint: "too low"}, later))
	later = later.Add(MinWrongCooldown)
	assert.Contains(t, refusal(t, s.Check(2025, 1, 1, "50", nil, later)), "50 is too low")
	// A weaker bound does not overwrite a stronger one.
	require.NoError(t, s.Record(2025, 1, 1, "40", api.SubmitResult{Verdict: api.Wrong, Hint: "too low"}, later))
	assert.Equal(t, int64(100), *s.Part(2025, 1, 1).Above)
	later = later.Add(MinWrongCooldown)

	require.NoError(t, s.Record(2025, 1, 1, "321", api.SubmitResult{Verdict: api.Correct}, later))
	assert.Contains(t, refusal(t, s.Check(2025, 1, 1, "321", nil, later)), "already solved with this answer")
	assert.Contains(t, refusal(t, s.Check(2025, 1, 1, "322", nil, later)), "accepted answer: 321")
	require.NoError(t, s.Check(2025, 1, 2, "7", nil, later), "part 2 unlocked by solving part 1")
	assert.Equal(t, 1, s.Stars(2025, 1))

	// Everything survives a reload.
	s2, err := Open(root)
	require.NoError(t, err)
	assert.Equal(t, s.Part(2025, 1, 1), s2.Part(2025, 1, 1))
	assert.Len(t, s2.Part(2025, 1, 1).Attempts, 4)
}

func TestAcceptedFromPuzzlePage(t *testing.T) {
	s, err := Open(t.TempDir())
	require.NoError(t, err)
	accepted := []string{"1034"}
	assert.Contains(t, refusal(t, s.Check(2025, 1, 1, "1034", accepted, t0)), "already solved")
	require.NoError(t, s.Check(2025, 1, 2, "6166", accepted, t0), "page shows part 1 solved")

	require.NoError(t, s.Record(2025, 2, 1, "1", api.SubmitResult{Verdict: api.AlreadySolved}, t0))
	assert.Contains(t, refusal(t, s.Check(2025, 2, 1, "2", nil, t0)), "part 1 is already solved")
	assert.Equal(t, 1, s.Stars(2025, 2))
}

func TestTooRecentOnlySetsCooldown(t *testing.T) {
	s, err := Open(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, s.Record(2025, 3, 1, "42", api.SubmitResult{Verdict: api.TooRecent, Wait: 20 * time.Second}, t0))
	assert.Contains(t, refusal(t, s.Check(2025, 3, 1, "43", nil, t0)), "cooldown")
	require.NoError(t, s.Check(2025, 3, 1, "42", nil, t0.Add(time.Minute)), "a too-recent answer was never judged")
}

func TestWrongAnswerAlwaysCoolsDown(t *testing.T) {
	s, err := Open(t.TempDir())
	require.NoError(t, err)
	// The wait could not be parsed from the page: the minimum still applies.
	require.NoError(t, s.Record(2025, 4, 1, "1", api.SubmitResult{Verdict: api.Wrong}, t0))
	assert.Equal(t, t0.Add(MinWrongCooldown), s.Part(2025, 4, 1).NextAllowed)
	assert.Contains(t, refusal(t, s.Check(2025, 4, 1, "2", nil, t0.Add(59*time.Second))), "cooldown: wait 1s")
	require.NoError(t, s.Check(2025, 4, 1, "2", nil, t0.Add(MinWrongCooldown)))
}

func TestSubmitGoesThroughCheck(t *testing.T) {
	posts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		posts++
		_, _ = w.Write([]byte(`<main><article><p>That's not the right answer; your answer is too low.  Please wait one minute before trying again.</p></article></main>`))
	}))
	defer srv.Close()
	c := &api.Client{BaseURL: srv.URL, Session: "x", HTTP: srv.Client()}
	s, err := Open(t.TempDir())
	require.NoError(t, err)

	r, err := s.Submit(t.Context(), c, 2025, 5, 1, "10", nil)
	require.NoError(t, err)
	assert.Equal(t, api.Wrong, r.Verdict)
	assert.Equal(t, 1, posts)

	// Immediately trying again is refused locally: the site is not contacted.
	_, err = s.Submit(t.Context(), c, 2025, 5, 1, "20", nil)
	assert.Contains(t, refusal(t, err), "cooldown")
	assert.Equal(t, 1, posts, "a refused answer never reaches the site")
}
