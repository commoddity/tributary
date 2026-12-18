package corpus

import (
	"bytes"
	"context"
	"net/url"
	"strings"

	"github.com/markusmobius/go-trafilatura/v2"
)

// The rungs, cheapest and most precise first. Each is one guess about where the
// article is; the gate between rungs decides whether the guess was right.

// trafilaturaStrategy is one go-trafilatura configuration.
type trafilaturaStrategy struct {
	name            string
	focus           trafilatura.ExtractionFocus
	pruneSelector   string
	excludeComments bool
}

// Name identifies the rung in diagnostics.
func (s trafilaturaStrategy) Name() string { return s.name }

// Extract runs the extraction with this configuration.
func (s trafilaturaStrategy) Extract(ctx context.Context, page *HTMLPage) (string, error) {
	text, _, err := s.extract(ctx, page)
	return text, err
}

// extract returns the text and the block paragraphs Trafilatura's plain text
// separated with newlines.
func (s trafilaturaStrategy) extract(ctx context.Context, page *HTMLPage) (string, []string, error) {
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	opts := trafilatura.Options{
		EnableFallback:  true,
		Deduplicate:     true,
		ExcludeComments: s.excludeComments,
		ExcludeTables:   true,
		IncludeImages:   false,
		IncludeLinks:    false,
		PruneSelector:   s.pruneSelector,
		Focus:           s.focus,
	}
	if page.Item.Locator == LocatorURL {
		if u, err := url.Parse(page.Item.URL); err == nil {
			opts.OriginalURL = u
		}
	}
	res, err := trafilatura.Extract(bytes.NewReader(page.Stripped), opts)
	if err != nil {
		return "", nil, err
	}
	return res.ContentText, blockParagraphs(res.ContentText), nil
}

func blockParagraphs(content string) []string {
	var out []string
	for _, line := range strings.Split(content, "\n") {
		if p := strings.Join(strings.Fields(line), " "); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// DefaultHTMLStrategies is the ladder: precise, then recall, then balanced.
var DefaultHTMLStrategies = []HTMLStrategy{
	trafilaturaStrategy{
		name:            "precise",
		focus:           trafilatura.FavorPrecision,
		pruneSelector:   pruneSelector,
		excludeComments: true,
	},
	trafilaturaStrategy{
		name:            "recall",
		focus:           trafilatura.FavorRecall,
		pruneSelector:   pruneSelector,
		excludeComments: true,
	},
	trafilaturaStrategy{
		name:            "balanced",
		focus:           trafilatura.Balanced,
		pruneSelector:   pruneSelector,
		excludeComments: true,
	},
	// Last, because it costs a second request. It only runs for a page the
	// static rungs could not read, and only when that page publishes the
	// endpoint that will return its body.
	deferStrategy{},
}

const pruneSelector = "aside, [role='complementary'], " +
	".widget-area, .sidebar, .site-sidebar, .site-aside, #secondary, #tertiary, " +
	".article__sidebar, .article__sidebar--books, " +
	".jp-relatedposts, .related-articles, .post-navigation, " +
	".nav-links, .sharedaddy, .wpcnt"

func titleFor(page *HTMLPage, fallback string) string {
	if t := strings.TrimSpace(page.Item.Title); t != "" {
		return t
	}
	if t := strings.TrimSpace(fallback); t != "" {
		return t
	}
	return display(page.Item.File + page.Item.URL)
}
