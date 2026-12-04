package corpus

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"

	"golang.org/x/net/html"

	"github.com/markusmobius/go-trafilatura/v2"

	"github.com/commoddity/tributary/internal/contract"
)

// PruneSelector removes layout chrome before extraction. Names are the common
// ones across WordPress and similar CMSes; a site that ships its sidebar in the
// article container (Monthly Review's `article__sidebar`) will otherwise be
// extracted as if the sidebar were the story.
const pruneSelector = "aside, [role='complementary'], " +
	".widget, .widget-area, " +
	".sidebar, .site-sidebar, .site-aside, #secondary, #tertiary, " +
	".article__sidebar, .article__sidebar--books, " +
	".jp-relatedposts, .related-articles, .post-navigation, " +
	".nav-links, .sharedaddy, .wpcnt"

// extractHTML reads a page with the Go port of trafilatura. The library never
// fetches: it is handed bytes the guarded fetcher already downloaded, so the
// importer's own client remains the only thing that touches the network.
func extractHTML(ctx context.Context, item Item, ref string, opts Options) (Body, error) {
	raw, err := readRef(ctx, item, ref, opts)
	if err != nil {
		return Body{}, err
	}

	res, err := trafilatura.Extract(bytes.NewReader(stripBoilerplate(raw)), trafilatura.Options{
		EnableFallback:  true,
		Deduplicate:     true,
		ExcludeComments: true,
		ExcludeTables:   true,
		IncludeImages:   false,
		IncludeLinks:    false,
		PruneSelector:   pruneSelector,
	})
	if err != nil {
		return Body{}, fmt.Errorf("extract html: %w", err)
	}
	text := strings.TrimSpace(res.ContentText)
	if text == "" {
		return Body{}, fmt.Errorf("extract html: no main content found in %s", display(ref))
	}
	// A non-empty extraction is not a good one. The fallback path returns
	// whatever text it can see, and on a page whose body is loaded by
	// JavaScript that is the navigation and the sidebar. Importing it produces
	// a citation that quotes a table of contents, which is worse than failing.
	//
	// A length floor is the reliable test. Sentence counting is not: a menu can
	// contain one line with a full stop and read as prose.
	if n := len([]rune(text)); n < minBodyRunes {
		return Body{}, fmt.Errorf(
			"extract html: %s returned %d characters, under the %d-character floor; "+
				"the page probably renders its body with JavaScript",
			display(ref), n, minBodyRunes)
	}

	title := firstNonEmpty(strings.TrimSpace(item.Title), strings.TrimSpace(res.Metadata.Title))
	if title == "" {
		title = display(ref)
	}
	return Body{Sections: []Section{{Path: []string{title}, Title: title, Text: text}}}, nil
}

// stripBoilerplate removes navigation, header, footer, aside and form elements
// before extraction. The extractor already drops scripts and most footers, but
// on a short page it has too little text to tell a nav bar from content, so the
// elements that are boilerplate by definition are removed explicitly.
func stripBoilerplate(raw []byte) []byte {
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return raw
	}
	removeElements(doc)
	var buf bytes.Buffer
	if err := html.Render(&buf, doc); err != nil {
		return raw
	}
	return buf.Bytes()
}

func removeElements(n *html.Node) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		if c.Type == html.ElementNode && boilerplateTags[c.Data] {
			n.RemoveChild(c)
		} else {
			removeElements(c)
		}
		c = next
	}
}

var boilerplateTags = map[string]bool{
	"nav": true, "header": true, "footer": true, "aside": true,
	"form": true, "noscript": true,
}

// minBodyRunes is the floor below which an extraction is treated as failed.
//
// It is deliberately the same order as the sibling importer's 750-character
// floor: an article that matters is longer than a menu, and a menu is what a
// client-rendered page yields. The general threshold stays this high so that
// stub content does not enter the index; a genuinely short post is a deliberate
// exception, not a reason to lower it.
const minBodyRunes = 500

// sentenceCount counts lines that look like sentences, which is a cheap proxy
// for "this is prose". A heading, a menu item or a list entry is a label: it has
// no terminal punctuation and few words. An article body has both.
//
// The terminal punctuation must be the last character of the line. A full stop
// inside a line is usually an abbreviation ("No. 7") or a decimal, and counting
// it is what makes a navigation menu look like text.
func sentenceCount(text string) int {
	n := 0
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		// Two words is the floor: a label is one word, a sentence is not.
		if len(strings.Fields(line)) < 2 {
			continue
		}
		if last := line[len(line)-1]; last == '.' || last == '!' || last == '?' {
			n++
		}
	}
	return n
}

// extractText reads a plain text file as exactly one section.
func extractText(ctx context.Context, item Item, ref string, opts Options) (Body, error) {
	raw, err := readRef(ctx, item, ref, opts)
	if err != nil {
		return Body{}, err
	}
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return Body{}, fmt.Errorf("extract text: %s is empty", display(ref))
	}
	title := firstNonEmpty(strings.TrimSpace(item.Title), display(ref))
	return Body{Sections: []Section{{Path: []string{title}, Title: title, Text: text}}}, nil
}

// readRef reads a locator into memory under the byte bound.
//
// A book uses the redirect-following download, because a book file usually
// lives on object storage rather than at the address the catalogue gives.
func readRef(ctx context.Context, item Item, ref string, opts Options) ([]byte, error) {
	limit := opts.maxBytes()
	if item.Locator == LocatorURL {
		if item.Kind == contract.KindBook && itemMediaIsBookFile(item) {
			return opts.Fetch.GetBookFile(ctx, ref, limit)
		}
		return opts.Fetch.Get(ctx, ref, limit)
	}
	f, err := os.Open(ref)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", display(ref), err)
	}
	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", display(ref), err)
	}
	if info.Size() > limit {
		return nil, fmt.Errorf("%s exceeds %d bytes", display(ref), limit)
	}
	buf, err := readAllLimited(f, limit)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", display(ref), err)
	}
	return buf, nil
}
