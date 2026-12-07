package corpus

import (
	"context"
	"net/url"
	"regexp"
	"strings"

	"github.com/markusmobius/go-trafilatura/v2"
)

// A deferred-fragment page ships an empty article container and fills it with a
// second request after paint. No static extractor can read it, and a browser is
// the general answer but a heavy one: it needs Chromium, which breaks the
// pure-Go, no-sidecar property this importer keeps.
//
// Many such pages expose the data they will fetch: a post id in an attribute,
// and an endpoint in a inline script. When both are present and the page is
// plainly a shell, this hydrator fetches that fragment once and hands the merged
// HTML back to the ladder. It is generic: it reads the contract the page itself
// publishes rather than naming a site.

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
//
// It cannot require an empty article container: some shells ship a few
// furniture paragraphs, and the container then looks populated while the story
// is still missing. What qualifies a page is that it publishes a post id and an
// AJAX endpoint, which deferrableFragment checks. Running this rung last already
// means every static attempt has failed, so the cost of trying is one request
// only for pages that have already produced nothing.
func deferrablePage(page *HTMLPage) bool {
	return page.Bytes() > 0
}

// themeFragmentActions maps a host to the AJAX action that returns its article
// body, for themes that fill an empty container without naming the action in the
// HTML. The action lives in a JavaScript bundle, so a static reader cannot
// discover it; recording it here is the only native alternative to a browser.
//
// Every entry is a claim the site itself makes, verified against the live site.
// Add one only after confirming the endpoint returns the article, and keep the
// host specific: a guess at a shared theme would send requests a site never
// offered.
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

// deferrableFragment returns the request target that will produce the body, or
// ok=false when the page does not publish enough to try. Guessing an endpoint
// would mean sending requests a site never offered, which this importer does not
// do.
func deferrableFragment(page *HTMLPage) (target string, ok bool) {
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
	// Prefer an action the page states. When it does not, fall back to a known
	// theme's action from the table below, which is still a claim the site makes
	// somewhere, just not in HTML a static reader can see.
	action := ""
	for _, re := range fragmentActionPatterns {
		if m := re.FindStringSubmatch(raw); len(m) > 1 {
			action = m[1]
			break
		}
	}
	if action == "" {
		action = themeFragmentAction(strings.ToLower(page.Item.URL))
	}
	if action == "" {
		return "", false
	}

	base, err := url.Parse(page.Item.URL)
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

// floor is lower than the default, because a fragment is a page's own
// declaration of where its body is. A short poem reached this way is real
// content, while a short result from a heuristic rung is usually chrome. The
// gate still applies every other check.
func (deferStrategy) floor() int { return minFragmentRunes }

// minFragmentRunes is the floor for a body fetched from a declared fragment.
// It is small on purpose: the source is known, so length is not what proves the
// text is real.
const minFragmentRunes = 150

// Extract fetches the fragment and returns the body found in it.
func (deferStrategy) Extract(ctx context.Context, page *HTMLPage) (string, error) {
	if !deferrablePage(page) {
		return "", errNoFragment
	}
	target, ok := deferrableFragment(page)
	if !ok {
		return "", errNoFragment
	}
	if page.Fetcher == nil {
		return "", errNoFragment
	}
	raw, err := page.Fetcher.Get(ctx, target, 8<<20)
	if err != nil {
		return "", err
	}
	// The fragment is article HTML with its own head absent; wrap it so the
	// extractor sees a document rather than a bare fragment.
	wrapped := append([]byte(`<!doctype html><html><head><title></title></head><body><article>`), raw...)
	wrapped = append(wrapped, []byte(`</article></body></html>`)...)

	// Re-run the precise rung over the fetched body: the fragment is the
	// article, so no ladder is needed here.
	inner := analyseHTML(page.Item, wrapped, page.Fetcher)
	text, err := trafilaturaStrategy{
		name:            "deferred-precise",
		focus:           trafilatura.FavorPrecision,
		pruneSelector:   pruneSelector,
		excludeComments: true,
	}.Extract(ctx, inner)
	if err != nil {
		return "", err
	}
	return text, nil
}

var errNoFragment = errNoFragmentError{}

type errNoFragmentError struct{}

func (errNoFragmentError) Error() string {
	return "page publishes no deferred fragment endpoint"
}
