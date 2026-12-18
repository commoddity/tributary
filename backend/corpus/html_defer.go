package corpus

import (
	"context"
	"net/url"
	"regexp"
	"strings"

	"github.com/markusmobius/go-trafilatura/v2"
)

// deferredArticlePattern matches an article element that carries a numeric post
// id and nothing else: the shell a theme leaves before its script fills it.
var deferredPostIDPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?is)<article[^>]*\bdata-post-id=["'](\d+)["']`),
	regexp.MustCompile(`(?is)<[a-z]+[^>]*\bdata-post-id=["'](\d+)["']`),
	regexp.MustCompile(`(?is)<[a-z]+[^>]*\bid=["']post-(\d+)["']`),
}

// adminAjaxPattern finds the WordPress AJAX endpoint in an inline script.
var adminAjaxPattern = regexp.MustCompile(`(?is)["']([^"']*admin-ajax\.php)["']`)

// fragmentActionPatterns are the action names themes use to return a body.
var fragmentActionPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?is)action["']?\s*[:=]\s*["']([a-z0-9_\-]*article[a-z0-9_\-]*)["']`),
	regexp.MustCompile(`(?is)["']action["']\s*,\s*["']([a-z0-9_\-]*(?:article|content|post)[a-z0-9_\-]*)["']`),
}

// deferrablePage reports whether a page is worth a fragment fetch.
func deferrablePage(page *HTMLPage) bool {
	return page.Bytes() > 0
}

var themeFragmentActions = map[string]string{
	// Supadu / University Press theme. Verified: returns the article HTML.
	// The page also expects a camelCase postId, handled below.
	"monthlyreview.org": "monthly_ajax_article_content",
}

// themeFragmentAction returns a known action for the page's host, or empty.
func themeFragmentAction(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return themeFragmentActions[strings.ToLower(u.Hostname())]
}

// postIDParam renders the post id the way a theme expects it. WordPress themes
// are inconsistent: some read `post_id`, the Supadu theme reads `postId`.
func postIDParam(action string) string {
	switch action {
	case "monthly_ajax_article_content":
		return "postId"
	default:
		return "post_id"
	}
}

func deferrableFragment(page *HTMLPage) (target string, ok bool) {
	pageURL := page.Item.URL
	if pageURL == "" {
		pageURL = page.Item.Canonical
	}
	if pageURL == "" {
		return "", false
	}
	raw := string(page.Raw)
	var postID string
	for _, re := range deferredPostIDPatterns {
		if m := re.FindStringSubmatch(raw); len(m) > 1 {
			postID = m[1]
			break
		}
	}
	if postID == "" {
		return "", false
	}
	ajax := ""
	if m := adminAjaxPattern.FindStringSubmatch(raw); len(m) > 1 {
		ajax = m[1]
	}
	if ajax == "" {
		return "", false
	}
	action := ""
	for _, re := range fragmentActionPatterns {
		if m := re.FindStringSubmatch(raw); len(m) > 1 {
			action = m[1]
			break
		}
	}
	if action == "" {
		action = themeFragmentAction(strings.ToLower(pageURL))
	}
	if action == "" {
		return "", false
	}

	base, err := url.Parse(pageURL)
	if err != nil {
		return "", false
	}
	ref, err := url.Parse(strings.TrimSpace(ajax))
	if err != nil {
		return "", false
	}
	resolved := base.ResolveReference(ref)
	q := resolved.Query()
	q.Set("action", action)
	q.Set(postIDParam(action), postID)
	resolved.RawQuery = q.Encode()
	return resolved.String(), true
}

// deferStrategy fetches the fragment a shell page publishes and re-analyses the
// merged document. It runs after the static rungs, so it costs a second request
// only for pages that have already failed to yield a body.
type deferStrategy struct{}

// Name identifies the rung in diagnostics.
func (deferStrategy) Name() string { return "deferred-fragment" }

func (deferStrategy) floor() int { return minFragmentRunes }

// minFragmentRunes is the floor for a body fetched from a declared fragment.
// It is small on purpose: the source is known, so length is not what proves the
// text is real.
const minFragmentRunes = 150

// Extract fetches the fragment and returns the body found in it.
func (deferStrategy) Extract(ctx context.Context, page *HTMLPage) (string, error) {
	text, _, err := (deferStrategy{}).extract(ctx, page)
	return text, err
}

func (deferStrategy) extract(ctx context.Context, page *HTMLPage) (string, []string, error) {
	if !deferrablePage(page) {
		return "", nil, errNoFragment
	}
	target, ok := deferrableFragment(page)
	if !ok {
		return "", nil, errNoFragment
	}
	if page.Fetcher == nil {
		return "", nil, errNoFragment
	}
	raw, err := page.Fetcher.Get(ctx, target, 8<<20)
	if err != nil {
		return "", nil, err
	}
	wrapped := append([]byte(`<!doctype html><html><head><title></title></head><body><article>`), raw...)
	wrapped = append(wrapped, []byte(`</article></body></html>`)...)

	inner := analyseHTML(page.Item, wrapped, page.Fetcher)
	text, paragraphs, err := trafilaturaStrategy{
		name:            "deferred-precise",
		focus:           trafilatura.FavorPrecision,
		pruneSelector:   pruneSelector,
		excludeComments: true,
	}.extract(ctx, inner)
	if err != nil {
		return "", nil, err
	}
	return text, paragraphs, nil
}

var errNoFragment = errNoFragmentError{}

type errNoFragmentError struct{}

func (errNoFragmentError) Error() string {
	return "page publishes no deferred fragment endpoint"
}
