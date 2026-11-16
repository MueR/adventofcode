package api

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ericchiang/css"
	"golang.org/x/net/html"
)

// Verdict is how the site judged a submitted answer.
type Verdict int

const (
	VerdictUnknown Verdict = iota // the response was not recognized; see Message
	Correct
	Wrong
	TooRecent     // submitted during a cooldown; nothing was judged
	AlreadySolved // this part was solved before (or part 1 is not solved yet)
)

func (v Verdict) String() string {
	return [...]string{"unknown", "correct", "wrong", "too recent", "already solved"}[v]
}

// SubmitResult is the parsed answer page.
type SubmitResult struct {
	Verdict Verdict
	Hint    string        // "too high" or "too low", when the site says so
	Wait    time.Duration // cooldown before the next attempt is allowed
	Message string        // the site's message as plain text
}

// Submit posts an answer for one part. It is only ever called on an explicit
// user action: the framework never submits on its own. Responses are not cached.
func (c *Client) Submit(ctx context.Context, year, day, part int, answer string) (SubmitResult, error) {
	if c.Session == "" {
		return SubmitResult{}, ErrNoSession
	}
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return SubmitResult{}, fmt.Errorf("empty answer")
	}
	c.throttle()

	form := url.Values{"level": {strconv.Itoa(part)}, "answer": {answer}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/%d/day/%d/answer", c.BaseURL, year, day), strings.NewReader(form.Encode()))
	if err != nil {
		return SubmitResult{}, err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(&http.Cookie{Name: "session", Value: c.Session})

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return SubmitResult{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return SubmitResult{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return SubmitResult{}, fmt.Errorf("submitting: %s", resp.Status)
	}
	return ParseSubmitResponse(body), nil
}

var (
	selMainArticle = css.MustParse("main article")
	reLeftToWait   = regexp.MustCompile(`You have (?:(\d+)m )?(\d+)s left to wait`)
	rePleaseWait   = regexp.MustCompile(`(?i)wait (\w+) (second|minute)s? before trying again`)
	reSpaces       = regexp.MustCompile(`\s+`)
	words          = map[string]int{"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10}
)

// ParseSubmitResponse interprets the page returned after submitting.
func ParseSubmitResponse(page []byte) SubmitResult {
	var r SubmitResult
	if doc, err := html.Parse(bytes.NewReader(page)); err == nil {
		if a := selMainArticle.Select(doc); len(a) > 0 {
			r.Message = strings.TrimSpace(reSpaces.ReplaceAllString(textContent(a[0]), " "))
		}
	}
	msg := r.Message
	switch {
	case strings.Contains(msg, "That's the right answer"):
		r.Verdict = Correct
	case strings.Contains(msg, "That's not the right answer"):
		r.Verdict = Wrong
		switch {
		case strings.Contains(msg, "too high"):
			r.Hint = "too high"
		case strings.Contains(msg, "too low"):
			r.Hint = "too low"
		}
	case strings.Contains(msg, "You gave an answer too recently"):
		r.Verdict = TooRecent
	case strings.Contains(msg, "Did you already complete it"):
		r.Verdict = AlreadySolved
	}

	if m := reLeftToWait.FindStringSubmatch(msg); m != nil {
		mins, _ := strconv.Atoi(m[1])
		secs, _ := strconv.Atoi(m[2])
		r.Wait = time.Duration(mins)*time.Minute + time.Duration(secs)*time.Second
	} else if m := rePleaseWait.FindStringSubmatch(msg); m != nil {
		n, ok := words[strings.ToLower(m[1])]
		if !ok {
			n, _ = strconv.Atoi(m[1])
		}
		unit := time.Second
		if strings.EqualFold(m[2], "minute") {
			unit = time.Minute
		}
		r.Wait = time.Duration(n) * unit
	}
	return r
}
