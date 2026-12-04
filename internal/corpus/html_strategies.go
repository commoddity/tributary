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

// DefaultHTMLStrategies is the ladder: precise, then permissive, then the middle
// ground.
//
// The order is not cosmetic. FavorPrecision finds the article on an ordinary CMS
// page without help. FavorRecall is the rescue for templates where precision's
// heuristics find nothing at all, and it is also the rung most likely to return
// a sidebar, so the gate must run before it can win. Balanced sits last because
// it is the least predictable of the three: it is neither a strict filter nor a
// wide net, so it is tried only when both clear judgements have failed.
//
// A future strategy (a fragment hydrator, a browser render) appends here. The
// ladder is data, so adding one needs no change to the pipeline.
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

// pruneSelector removes layout chrome before extraction. These are the class
// names common to WordPress and similar CMSes; a template that ships its sidebar
// inside the article container will otherwise be extracted as if the sidebar
// were the story.
//
// `.widget` is deliberately absent. Blogger wraps the whole post in a widget
// container, so pruning it deletes the article: a 120 KB page with 29 paragraphs
// extracted 0 runes until it was removed. A generic class name that a CMS also
// uses for content is not safe to prune.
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
