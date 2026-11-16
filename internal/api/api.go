// Package api talks to adventofcode.com: fetching inputs and puzzle text.
//
// It follows the AoC automation guidelines: responses are cached on disk,
// requests are throttled, and every request carries an identifying User-Agent.
package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	DefaultBaseURL = "https://adventofcode.com"
	UserAgent      = "github.com/MueR/adventofcode (Go AoC framework)"

	// MinInterval is the minimum time between two requests to the site.
	MinInterval = time.Second
)

// ErrNoSession means no session token was configured.
var ErrNoSession = errors.New("no AoC session token: set AOC_SESSION_TOKEN or write it to ~/.config/aoc/session")

// Client fetches puzzle data. The zero value is not usable; use New.
type Client struct {
	BaseURL  string
	Session  string
	CacheDir string // empty disables the cache
	HTTP     *http.Client

	mu   sync.Mutex
	last time.Time
}

// New returns a client using the session token from AOC_SESSION_TOKEN or
// ~/.config/aoc/session, caching in the user cache directory. A missing token
// is not an error here; requests that need it return ErrNoSession.
func New() *Client {
	c := &Client{
		BaseURL: cmp.Or(os.Getenv("AOC_BASE_URL"), DefaultBaseURL), // override for local testing only
		Session: LoadSession(),
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
	if dir, err := os.UserCacheDir(); err == nil {
		c.CacheDir = filepath.Join(dir, "aoc")
	}
	return c
}

// LoadSession returns the configured session token, or "".
func LoadSession() string {
	if s := strings.TrimSpace(os.Getenv("AOC_SESSION_TOKEN")); s != "" {
		return s
	}
	if dir, err := os.UserConfigDir(); err == nil {
		if b, err := os.ReadFile(filepath.Join(dir, "aoc", "session")); err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	return ""
}

// Input returns the personal puzzle input. Inputs never change, so a cached
// copy is always used when present.
func (c *Client) Input(ctx context.Context, year, day int) ([]byte, error) {
	key := fmt.Sprintf("%d/%02d/input.txt", year, day)
	if b, ok := c.cached(key); ok {
		return b, nil
	}
	b, err := c.get(ctx, fmt.Sprintf("/%d/day/%d/input", year, day))
	if err != nil {
		return nil, fmt.Errorf("fetching input: %w", err)
	}
	c.store(key, b)
	return b, nil
}

// Puzzle returns the puzzle page. The page changes once part 1 is solved (part
// 2 appears), so pass refresh to bypass the cache.
func (c *Client) Puzzle(ctx context.Context, year, day int, refresh bool) (*Puzzle, error) {
	key := fmt.Sprintf("%d/%02d/puzzle.html", year, day)
	b, ok := c.cached(key)
	if !ok || refresh {
		var err error
		b, err = c.get(ctx, fmt.Sprintf("/%d/day/%d", year, day))
		if err != nil {
			return nil, fmt.Errorf("fetching puzzle: %w", err)
		}
		c.store(key, b)
	}
	return ParsePuzzle(b)
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	if c.Session == "" {
		return nil, ErrNoSession
	}
	c.throttle()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", UserAgent)
	req.AddCookie(&http.Cookie{Name: "session", Value: c.Session})

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, fmt.Errorf("%s: not found (puzzle not unlocked yet?)", path)
	case resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusInternalServerError:
		return nil, fmt.Errorf("%s: %s (session token expired?)", path, resp.Status)
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("%s: %s", path, resp.Status)
	}
	return body, nil
}

func (c *Client) throttle() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if wait := MinInterval - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func (c *Client) cached(key string) ([]byte, bool) {
	if c.CacheDir == "" {
		return nil, false
	}
	b, err := os.ReadFile(filepath.Join(c.CacheDir, key))
	return b, err == nil && len(b) > 0
}

func (c *Client) store(key string, b []byte) {
	if c.CacheDir == "" {
		return
	}
	p := filepath.Join(c.CacheDir, key)
	if os.MkdirAll(filepath.Dir(p), 0o700) == nil {
		_ = os.WriteFile(p, b, 0o600)
	}
}

// CachedPuzzle returns the puzzle from the on-disk cache only, never touching
// the network. Useful for cheap status display (e.g. answers already given).
func (c *Client) CachedPuzzle(year, day int) (*Puzzle, bool) {
	b, ok := c.cached(fmt.Sprintf("%d/%02d/puzzle.html", year, day))
	if !ok {
		return nil, false
	}
	p, err := ParsePuzzle(b)
	return p, err == nil
}
