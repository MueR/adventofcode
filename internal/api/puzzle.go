package api

import (
	"bytes"
	"fmt"
	"strings"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/ericchiang/css"
	"golang.org/x/net/html"
)

// Puzzle is the parsed puzzle page.
type Puzzle struct {
	Title    string   // e.g. "Day 1: Secret Entrance"
	Markdown string   // all visible parts, converted to Markdown
	Parts    int      // number of visible description articles (1 or 2)
	Samples  []string // text of every <pre><code> block, in page order
	Answers  []string // answers already accepted, shown as "Your puzzle answer was ..."
}

var (
	selArticle = css.MustParse("article.day-desc")
	selSample  = css.MustParse("article.day-desc pre code")
	selTitle   = css.MustParse("article.day-desc h2")
	selAnswer  = css.MustParse("main > p > code")
)

// ParsePuzzle extracts the puzzle description from a puzzle page.
func ParsePuzzle(page []byte) (*Puzzle, error) {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return nil, fmt.Errorf("parsing puzzle page: %w", err)
	}
	articles := selArticle.Select(doc)
	if len(articles) == 0 {
		return nil, fmt.Errorf("no puzzle description found on page")
	}

	p := &Puzzle{Parts: len(articles)}
	if t := selTitle.Select(doc); len(t) > 0 {
		p.Title = strings.Trim(strings.TrimSpace(textContent(t[0])), "- ")
	}

	var md strings.Builder
	for _, a := range articles {
		var buf bytes.Buffer
		if err := html.Render(&buf, a); err != nil {
			return nil, fmt.Errorf("rendering description: %w", err)
		}
		part, err := htmltomarkdown.ConvertString(buf.String())
		if err != nil {
			return nil, fmt.Errorf("converting description to markdown: %w", err)
		}
		md.WriteString(strings.TrimSpace(part))
		md.WriteString("\n\n")
	}
	p.Markdown = md.String()

	for _, n := range selSample.Select(doc) {
		p.Samples = append(p.Samples, textContent(n))
	}
	for _, n := range selAnswer.Select(doc) {
		if strings.HasPrefix(textContent(n.Parent), "Your puzzle answer was") {
			p.Answers = append(p.Answers, textContent(n))
		}
	}
	return p, nil
}

// textContent returns the concatenated text of a node and its descendants,
// with HTML entities decoded and tags such as <em> stripped.
func textContent(n *html.Node) string {
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			sb.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return sb.String()
}
