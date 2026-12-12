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
	if err := ctx.Err(); err != nil {
		return "", err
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
		return "", err
	}
	return res.ContentText, nil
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

// titleFor picks the section title: the item's own title wins over anything the
// page guessed, because the manifest is the operator's statement of intent.
func titleFor(page *HTMLPage, fallback string) string {
	if t := strings.TrimSpace(page.Item.Title); t != "" {
		return t
	}
	if t := strings.TrimSpace(fallback); t != "" {
		return t
	}
	return display(page.Item.File + page.Item.URL)
}
