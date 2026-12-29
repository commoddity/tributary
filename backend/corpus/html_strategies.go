package corpus

import (
	"bytes"
	"context"
	"net/url"
	"strings"
	"unicode"

	"github.com/markusmobius/go-trafilatura/v2"
	"golang.org/x/net/html"
)

var _ HTMLStrategy = trafilaturaStrategy{}
var _ paragraphExtractor = trafilaturaStrategy{}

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
	text, _, _, err := s.extract(ctx, page)
	return text, err
}

// extract returns the text and the block paragraphs Trafilatura's plain text
// separated with newlines, plus the paragraph indexes that came from headings.
func (s trafilaturaStrategy) extract(ctx context.Context, page *HTMLPage) (string, []string, []int, error) {
	if err := ctx.Err(); err != nil {
		return "", nil, nil, err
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
		return "", nil, nil, err
	}
	_, paras := dropDuplicateOpeningBlock(res.ContentText)
	pageTitle := titleFor(page, page.Item.Title)
	paras = dropBoilerplateParagraphs(paras)
	text := strings.Join(paras, "\n")
	headings := headingParagraphIndexes(res.ContentNode, paras, pageTitle)
	return text, paras, headings, nil
}

func dropBoilerplateParagraphs(paras []string) []string {
	if len(paras) == 0 {
		return paras
	}
	out := make([]string, 0, len(paras))
	for _, p := range paras {
		if isBoilerplateParagraph(p) {
			continue
		}
		out = append(out, p)
	}
	for i, p := range out {
		if isNotesHeading(p) {
			rest := out[i+1:]
			if len(rest) > 0 && allNoteEntries(rest) {
				out = out[:i]
			}
			break
		}
	}
	if n := len(out); n >= 2 {
		name, bio := out[n-2], out[n-1]
		if isAuthorBioHeading(name) && looksLikeBioParagraph(name, bio) {
			out = out[:n-2]
		}
	}
	if n := len(out); n > 0 {
		if trimmed, ok := cutTrailingBio(out[n-1]); ok {
			out[n-1] = trimmed
		}
	}
	return out
}

func cutTrailingBio(text string) (string, bool) {
	best := -1
	for _, hook := range []string{" is a ", " is an ", " is the ", " is currently "} {
		low := strings.ToLower(text)
		idx := 0
		for {
			i := strings.Index(low[idx:], ". ")
			if i < 0 {
				break
			}
			i += idx
			idx = i + 2
			rest := text[i+2:]
			if len([]rune(rest)) > 900 {
				continue
			}
			if strings.Contains(strings.ToLower(rest), hook) && looksLikeBioTail(rest) {
				if best < 0 || i < best {
					best = i
				}
			}
		}
	}
	low := strings.ToLower(text)
	idx := 0
	for {
		i := strings.Index(low[idx:], ". ")
		if i < 0 {
			break
		}
		i += idx
		idx = i + 2
		rest := text[i+2:]
		if len([]rune(rest)) > 400 {
			continue
		}
		if strings.Contains(rest, ", ") && looksLikeNameTail(rest) && hasRoleKeyword(rest) && !looksLikeSentenceTail(rest) {
			if best < 0 || i < best {
				best = i
			}
		}
	}
	if best < 0 {
		return text, false
	}
	return strings.TrimSpace(text[:best+1]), true
}

func hasRoleKeyword(text string) bool {
	low := strings.ToLower(text)
	for _, k := range []string{"political observer", "researcher", "journalist", "correspondent",
		"writer", "editor", "professor", "analyst", "author", "historian", "reporter"} {
		if strings.Contains(low, k) {
			return true
		}
	}
	return false
}

func looksLikeSentenceTail(rest string) bool {
	t := strings.TrimSpace(rest)
	if strings.Contains(t, ": ") {
		return true
	}
	if len([]rune(t)) > 160 {
		return true
	}
	return false
}

// name: two capitalized words among the first four.
func looksLikeNameTail(rest string) bool {
	words := strings.Fields(rest)
	if len(words) < 4 {
		return false
	}
	head := words[:min(4, len(words))]
	nameLike := 0
	for _, w := range head {
		r := []rune(w)
		if len(r) == 0 {
			continue
		}
		if r[0] >= 'A' && r[0] <= 'Z' {
			nameLike++
		}
	}
	return nameLike >= 2
}

func looksLikeBioTail(rest string) bool {
	if !looksLikeNameTail(rest) {
		return false
	}
	low := strings.ToLower(rest)
	for _, hook := range []string{" is a ", " is an ", " is the ", " is currently "} {
		if strings.Contains(low, hook) {
			return true
		}
	}
	return false
}

func looksLikeBioParagraph(name, text string) bool {
	t := strings.TrimSpace(text)
	if len([]rune(t)) < 30 || len([]rune(t)) > 900 {
		return false
	}
	lowName := strings.ToLower(strings.TrimSpace(name))
	lowText := strings.ToLower(t)
	if lowName == "" {
		return false
	}
	nameWords := strings.Fields(lowName)
	surname := nameWords[len(nameWords)-1]
	surname = strings.TrimRight(surname, ",.")
	openWords := strings.Fields(lowText)
	limit := min(6, len(openWords))
	found := false
	for _, w := range openWords[:limit] {
		if strings.TrimRight(w, ",.") == surname {
			found = true
			break
		}
	}
	if !found {
		return false
	}
	rest := lowText
	for _, m := range []string{"is a ", "is an ", "is the ", "is currently ",
		"is an investigative ", "is a historian", "is a political ",
		"is a senior ", "is a researcher"} {
		if strings.Contains(rest, m) {
			return true
		}
	}
	return false
}

func isBoilerplateParagraph(text string) bool {
	t := strings.TrimSpace(text)
	if t == "" {
		return true
	}
	if isShareBoilerplate(t) {
		return true
	}
	low := strings.ToLower(t)
	for _, prefix := range []string{
		"follow new articles", "follow us on", "follow us at",
		"share this story", "share this article", "share on social",
		"sign up for", "subscribe to our newsletter",
	} {
		if strings.HasPrefix(low, prefix) && len([]rune(t)) <= 140 {
			return true
		}
	}
	if len([]rune(t)) <= 240 && strings.Contains(t, ", ") && looksLikeNameTail(t) &&
		hasRoleKeyword(t) && !looksLikeSentenceTail(t) {
		return true
	}
	if len([]rune(t)) <= 400 && startsLikeContactCTA(low) {
		return true
	}
	return false
}

func startsLikeContactCTA(low string) bool {
	for _, k := range []string{
		"follow us on instagram", "follow us on x,", "follow us on twitter",
		"follow us on telegram", "follow us on facebook", "follow us on youtube",
		"subscribe to our newsletter", "sign up for our newsletter",
	} {
		if strings.Contains(low, k) {
			return true
		}
	}
	return false
}

func allNoteEntries(paras []string) bool {
	for _, p := range paras {
		if !strings.HasPrefix(strings.TrimSpace(p), "\u21a9") {
			return false
		}
	}
	return true
}

func dropDuplicateOpeningBlock(content string) (string, []string) {
	paras := blockParagraphs(content)
	kept := make([]string, 0, len(paras))
	for i, p := range paras {
		if i > 0 && normalizedMatchText(p) == normalizedMatchText(paras[i-1]) {
			continue
		}
		kept = append(kept, p)
	}
	if len(kept) == len(paras) {
		return content, paras
	}
	return strings.Join(kept, "\n"), kept
}

func headingParagraphIndexes(node *html.Node, paras []string, _ string) []int {
	if node == nil || len(paras) == 0 {
		return nil
	}
	var blocks []string
	var headings []bool
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "head", "noscript":
				return
			case "p", "li", "blockquote", "h1", "h2", "h3", "h4", "h5", "h6":
				if t := nodeChunkText(n); t != "" {
					blocks = append(blocks, t)
					ok := n.Data[0] == 'h' && validHTMLHeading(n, t) || isBoldHeadingParagraph(n, t)
					if ok && (isCaptionHeading(t) || isNotesHeading(t) || isAuthorBioHeading(t)) {
						ok = false
					}
					headings = append(headings, ok)
				}
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(node)
	normalizedParas := make([]string, len(paras))
	for i, p := range paras {
		normalizedParas[i] = normalizedMatchText(p)
	}
	var out []int
	pi := 0
	for bi, block := range blocks {
		needle := normalizedMatchText(block)
		if needle == "" {
			continue
		}
		found := -1
		for j := pi; j < len(normalizedParas); j++ {
			if normalizedParas[j] == needle {
				found = j
				break
			}
		}
		if found < 0 {
			continue
		}
		pi = found + 1
		if !headings[bi] {
			continue
		}
		if found == 0 {
			continue
		}
		out = append(out, found)
	}
	return out
}

func validHTMLHeading(n *html.Node, text string) bool {
	if len([]rune(text)) > maxHTMLHeadingRunes {
		return false
	}
	if !holdsWords(text) {
		return false
	}
	if isShareBoilerplate(text) {
		return false
	}
	if n.Data[0] == 'h' && len([]rune(text)) > 100 && strings.ContainsAny(text, ".!?") {
		return false
	}
	return true
}

func isShareBoilerplate(text string) bool {
	low := strings.ToLower(strings.TrimSpace(text))
	switch low {
	case "share this story", "share this article", "share this post", "share",
		"share on social media", "follow us on social media",
		"follow new articles on our telegram channel":
		return true
	}
	return false
}

func isNotesHeading(text string) bool {
	low := strings.ToLower(strings.TrimSpace(text))
	low = strings.TrimRight(low, " \u21a9\u21b5")
	return low == "notes" || low == "endnotes" || low == "footnotes"
}

func isCaptionHeading(text string) bool {
	low := strings.ToLower(strings.TrimSpace(text))
	for _, prefix := range []string{"chart ", "table ", "figure ", "fig. ", "fig ", "graph ", "diagram "} {
		if strings.HasPrefix(low, prefix) {
			return true
		}
	}
	return false
}

func isAuthorBioHeading(text string) bool {
	t := strings.TrimSpace(text)
	if t == "" || len([]rune(t)) > 80 {
		return false
	}
	low := strings.ToLower(t)
	for _, p := range []string{"by ", "written by ", "author:", "author: "} {
		if strings.HasPrefix(low, p) {
			return true
		}
	}
	words := strings.Fields(t)
	if len(words) >= 2 && len(words) <= 5 {
		upper, lower, capFirst := 0, 0, 0
		hasLower := false
		for _, w := range words {
			r := []rune(w)
			if len(r) == 0 {
				continue
			}
			if strings.ToLower(w) != w {
				upper++
			}
			if strings.ToUpper(w) == w && len(r) > 1 {
				continue
			}
			if len(r) > 1 && r[0] >= 'A' && r[0] <= 'Z' {
				capFirst++
			}
			if len(r) > 1 && r[0] >= 'a' && r[0] <= 'z' {
				hasLower = true
			}
		}
		if upper == len(words) && hasLower {
			lower++
		}
		if capFirst >= 2 && len(words) <= 4 {
			return true
		}
		_ = lower
	}
	return false
}

const maxHTMLHeadingRunes = 120

func normalizedMatchText(s string) string {
	s = strings.ReplaceAll(s, " \u2014 ", "\u2014")
	s = strings.ReplaceAll(s, " \u2013 ", "\u2013")
	s = strings.ReplaceAll(s, "\u2019", "'")
	s = strings.ReplaceAll(s, "\u2018", "'")
	s = strings.ReplaceAll(s, "\u201c", "\"")
	s = strings.ReplaceAll(s, "\u201d", "\"")
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return strings.Join(strings.Fields(s), " ")
}

func isBoldHeadingParagraph(n *html.Node, text string) bool {
	if n.Data != "p" {
		return false
	}
	if len([]rune(text)) > 120 {
		return false
	}
	if !holdsWords(text) || isShareBoilerplate(text) {
		return false
	}
	allBold := true
	seenText := false
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch c.Type {
		case html.TextNode:
			if strings.TrimSpace(c.Data) == "" {
				continue
			}
			seenText = true
			allBold = false
		case html.ElementNode:
			if c.Data == "strong" || c.Data == "b" {
				seenText = true
				continue
			}
			if c.Data == "br" {
				continue
			}
			if outer := nodeChunkText(c); outer != "" {
				seenText = true
				allBold = false
			}
		}
	}
	return seenText && allBold
}

func holdsWords(s string) bool {
	for _, f := range strings.Fields(s) {
		for _, r := range f {
			if unicode.IsLetter(r) {
				return true
			}
		}
	}
	return false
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
	".nav-links, .sharedaddy, .wpcnt, " +
	".episode-related, .field-report-list, .related-episodes, .episode-playlist-link"

func titleFor(page *HTMLPage, fallback string) string {
	if t := strings.TrimSpace(page.Item.Title); t != "" {
		return t
	}
	if t := strings.TrimSpace(fallback); t != "" {
		return t
	}
	return display(page.Item.File + page.Item.URL)
}
