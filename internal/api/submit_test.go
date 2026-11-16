package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The fixtures reproduce the site's wording for each kind of response.

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	require.NoError(t, err)
	return b
}

func TestParseSubmitResponse(t *testing.T) {
	tests := []struct {
		file    string
		verdict Verdict
		hint    string
		wait    time.Duration
	}{
		{"submit_correct.html", Correct, "", 0},
		{"submit_too_high.html", Wrong, "too high", time.Minute},
		{"submit_too_low.html", Wrong, "too low", 5 * time.Minute},
		{"submit_wrong.html", Wrong, "", time.Minute},
		{"submit_too_recent.html", TooRecent, "", 2*time.Minute + 17*time.Second},
		{"submit_already.html", AlreadySolved, "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			r := ParseSubmitResponse(fixture(t, tt.file))
			assert.Equal(t, tt.verdict, r.Verdict)
			assert.Equal(t, tt.hint, r.Hint)
			assert.Equal(t, tt.wait, r.Wait)
			assert.NotEmpty(t, r.Message)
			assert.NotContains(t, r.Message, "<", "message is plain text")
		})
	}

	r := ParseSubmitResponse([]byte("<html><main><article><p>Something new</p></article></main></html>"))
	assert.Equal(t, VerdictUnknown, r.Verdict)
	assert.Equal(t, "Something new", r.Message)
}

func TestSubmit(t *testing.T) {
	var got url.Values
	var cookie, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.Method + " " + r.URL.Path
		body, _ := io.ReadAll(r.Body)
		got, _ = url.ParseQuery(string(body))
		if c, err := r.Cookie("session"); err == nil {
			cookie = c.Value
		}
		_, _ = w.Write(fixture(t, "submit_too_high.html"))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, Session: "s3cret", HTTP: srv.Client()}
	r, err := c.Submit(t.Context(), 2025, 7, 2, " 1234 ")
	require.NoError(t, err)
	assert.Equal(t, "POST /2025/day/7/answer", path)
	assert.Equal(t, url.Values{"level": {"2"}, "answer": {"1234"}}, got)
	assert.Equal(t, "s3cret", cookie)
	assert.Equal(t, Wrong, r.Verdict)

	_, err = (&Client{BaseURL: srv.URL}).Submit(t.Context(), 2025, 7, 2, "1")
	assert.ErrorIs(t, err, ErrNoSession)
	_, err = c.Submit(t.Context(), 2025, 7, 2, "  ")
	assert.Error(t, err)
}
