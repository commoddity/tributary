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

// extractHTML reads a page with the Go port of trafilatura. The library never
// fetches: it is handed bytes the guarded fetcher already downloaded, so the
// importer's own client remains the only thing that touches the network.
func extractHTML(ctx context.Context, item Item, ref string, opts Options) (Body, error) {
	raw, err := readRef(ctx, item, ref, opts)
	if err != nil {
		return Body{}, err
	}

	res, err := trafilatura.Extract(bytes.NewReader(stripBoilerplate(raw)), trafilatura.Options{
		EnableFallback: true,
	})
	if err != nil {
		return Body{}, fmt.Errorf("extract html: %w", err)
	}
	text := strings.TrimSpace(res.ContentText)
	if text == "" {
		return Body{}, fmt.Errorf("extract html: no main content found in %s", display(ref))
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
