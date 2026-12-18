package corpus

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func nodeFromHTML(t *testing.T, raw string) *html.Node {
	t.Helper()
	n, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	var out *html.Node
	var walk func(*html.Node)
	walk = func(x *html.Node) {
		if out != nil {
			return
		}
		if x.Type == html.ElementNode && x.Data != "html" && x.Data != "head" && x.Data != "body" {
			out = x
			return
		}
		for c := x.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return out
}

func TestValidHTMLHeadingRejectsDecksAndShareBoilerplate(t *testing.T) {
	cases := []struct {
		name string
		html string
		want bool
	}{
		{"short heading", "<h2>Chapter Two</h2>", true},
		{"share boilerplate", "<h2>Share this story</h2>", false},
		{"long deck with punctuation", "<h3>" + strings.Repeat("This is a long deck summary sentence. ", 5) + "</h3>", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n := nodeFromHTML(t, tc.html)
			got := validHTMLHeading(n, strings.TrimSpace(nodeText(n)))
			if got != tc.want {
				t.Fatalf("validHTMLHeading = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBoldHeadingParagraphRejectsShareBoilerplate(t *testing.T) {
	n := nodeFromHTML(t, "<p><strong>Share this story</strong></p>")
	if isBoldHeadingParagraph(n, "Share this story") {
		t.Fatal("bold share boilerplate must not be a heading")
	}
}
