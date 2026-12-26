package corpus

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/net/html"
)

// Extracting an HTML page is a ladder, not a single call.

// HTMLStrategy is one attempt at turning a fetched page into article text.
type HTMLStrategy interface {
	// Name identifies the strategy in diagnostics. Keep it short and stable,
	// because it appears in operator-facing error messages.
	Name() string
	// Extract returns the article text, or an error when this strategy cannot
	// produce anything at all. Returning a short result is not an error: the
	// gate decides whether a result is good enough.
	Extract(ctx context.Context, page *HTMLPage) (string, error)
}

type fragmentFetcher interface {
	Get(ctx context.Context, ref string, limit int64) ([]byte, error)
}

// paragraphExtractor is implemented by strategies that can report their block
// paragraphs and which of those blocks are headings.
type paragraphExtractor interface {
	extract(ctx context.Context, page *HTMLPage) (string, []string, []int, error)
}

// HTMLPage is one fetched page, analysed once so every strategy shares the work
// and a diagnostic can describe what the page actually looked like.
type HTMLPage struct {
	// Item is the manifest or export item this page belongs to.
	Item Item
	// Fetcher is the guarded client, for a strategy that needs a second
	// request (a fragment hydrator, for example). May be nil on a file-only run.
	Fetcher fragmentFetcher
	// Raw is the response body exactly as fetched.
	Raw []byte
	// Stripped is Raw with elements that are boilerplate by definition
	// removed. Strategies read this, not Raw.
	Stripped []byte
	// Chrome is the text of the page's navigation, sidebars, widgets, related
	// links and footers. A body that overlaps it heavily is not the story.
	Chrome string
	// ParagraphsInArticle counts <p> elements inside the first <article> or
	// <main>. Zero on a page that returns 200 with an empty body container,
	// which is the signature of client-side rendering.
	ParagraphsInArticle int
	ArticleParagraphs   []string
}

// Bytes is the fetched size, for diagnostics.
func (p *HTMLPage) Bytes() int { return len(p.Raw) }

// analyseHTML parses the page once and records the facts every strategy and the
// gate need.
func analyseHTML(item Item, raw []byte, fetcher fragmentFetcher) *HTMLPage {
	page := &HTMLPage{Item: item, Fetcher: fetcher, Raw: raw, Stripped: raw}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return page
	}

	var chrome strings.Builder
	collectChrome(doc, &chrome)
	page.Chrome = chrome.String()
	page.ParagraphsInArticle = countArticleParagraphs(doc)
	page.ArticleParagraphs = collectArticleParagraphs(doc)

	removeElements(doc)
	var buf bytes.Buffer
	if err := html.Render(&buf, doc); err == nil {
		page.Stripped = buf.Bytes()
	}
	return page
}

var chromePatterns = []string{
	"sidebar", "widget", "related-posts", "related-articles", "navigation",
	"breadcrumb", "menu", "share-", "social", "comments-area", "comment-list",
	"site-footer", "site-header", "cookie", "newsletter", "subscribe",
	"promo", "advert", "sponsor", "episode-related", "field-report-list",
	"related-episodes", "episode-playlist-link", "video-tags",
}

func collectChrome(n *html.Node, sb *strings.Builder) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (boilerplateTags[c.Data] || isChromeElement(c)) && !holdsProse(c) {
			sb.WriteString(nodeText(c))
			sb.WriteByte(' ')
			continue
		}
		collectChrome(c, sb)
	}
}

func isChromeElement(n *html.Node) bool {
	attr := strings.ToLower(attrOf(n, "class") + " " + attrOf(n, "id") + " " + attrOf(n, "role"))
	if strings.TrimSpace(attr) == "" {
		return false
	}
	if countTag(n, "p") > 0 && (countTag(n, "article") > 0 || n.Data == "article") {
		return false
	}
	for _, token := range strings.FieldsFunc(attr, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		for _, p := range chromePatterns {
			if strings.Contains(token, p) {
				return true
			}
		}
	}
	return false
}

func attrOf(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// countArticleParagraphs counts <p> under the first article or main element.
func countArticleParagraphs(n *html.Node) int {
	if n.Type == html.ElementNode && (n.Data == "article" || n.Data == "main") {
		return countTag(n, "p")
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if got := countArticleParagraphs(c); got > 0 {
			return got
		}
	}
	return 0
}

func collectArticleParagraphs(n *html.Node) []string {
	if n.Type == html.ElementNode && (n.Data == "article" || n.Data == "main") {
		var out []string
		var walk func(*html.Node)
		walk = func(cur *html.Node) {
			if cur.Type == html.ElementNode && cur.Data == "p" {
				if text := nodeText(cur); text != "" {
					out = append(out, text)
				}
			}
			for c := cur.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
		}
		walk(n)
		return out
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if got := collectArticleParagraphs(c); len(got) > 0 {
			return got
		}
	}
	return nil
}

func restoreTruncatedTail(text string, page *HTMLPage) string {
	lines := strings.Split(text, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		tail := strings.TrimSpace(lines[i])
		if tail == "" {
			continue
		}
		if full, ok := continuedParagraph(tail, page.ArticleParagraphs); ok {
			lines[i] = full
			return strings.Join(lines, "\n")
		}
		return text
	}
	return text
}

const minTruncatedTailLetters = 24

func continuedParagraph(tail string, paragraphs []string) (string, bool) {
	key := paragraphKey(tail)
	if len(key) < minTruncatedTailLetters {
		return "", false
	}
	for _, p := range paragraphs {
		pk := paragraphKey(p)
		if pk != key && strings.HasPrefix(pk, key) {
			return p, true
		}
	}
	return "", false
}

func paragraphKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func countTag(n *html.Node, tag string) int {
	total := 0
	if n.Type == html.ElementNode && n.Data == tag {
		total++
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		total += countTag(c, tag)
	}
	return total
}

// BodyGate decides whether extracted text is believable article text. It is the
// full Validator; the name is kept because it reads better at the call site.
type BodyGate = Validator

// minWordsForChromeCheck is the point below which a chrome ratio is not
// meaningful. A very short extraction is already refused by the floor, and
// judging ratio on a handful of words invites a false rejection.
const minWordsForChromeCheck = 20

// Verdict is why the gate accepted or refused a candidate.
type Verdict struct {
	OK     bool
	Reason string
}

func (v Verdict) String() string {
	if v.OK {
		return "accepted"
	}
	return "refused: " + v.Reason
}

// Check judges one candidate body against the page it came from.
func (g BodyGate) Check(text string, page *HTMLPage) Verdict {
	issues := g.Validate(text, page)
	if len(issues) == 0 {
		return Verdict{OK: true}
	}
	parts := make([]string, len(issues))
	for i, iss := range issues {
		parts[i] = iss.String()
	}
	return Verdict{Reason: strings.Join(parts, "; ")}
}

// chromeOverlap reports the share of an extraction's distinctive words that also
// appear in the page's chrome. The second result is false when the extraction is
// too short for the ratio to mean anything.
func chromeOverlap(text, chrome string) (float64, bool) {
	words := distinctiveWords(text)
	if len(words) < minWordsForChromeCheck {
		return 0, false
	}
	inChrome := distinctiveWords(chrome)
	shared := 0
	for w := range words {
		if inChrome[w] {
			shared++
		}
	}
	return float64(shared) / float64(len(words)), true
}

func distinctiveWords(s string) map[string]bool {
	out := map[string]bool{}
	for _, f := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len(f) >= 4 {
			out[f] = true
		}
	}
	return out
}

// Attempt records one strategy's outcome. A run's attempts are the diagnostic
// that turns "it failed" into something an operator or the next change can act
// on.
type Attempt struct {
	Strategy string
	Runes    int
	Verdict  string
	Err      string
}

// ExtractionFailure is why no strategy produced a usable body.
type ExtractionFailure struct {
	Ref      string
	Page     *HTMLPage
	Attempts []Attempt
}

func (e *ExtractionFailure) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "extract html: no strategy produced an article body for %s\n", e.Ref)
	fmt.Fprintf(&b, "  page: %d bytes, %d paragraph(s) in the article container\n",
		e.Page.Bytes(), e.Page.ParagraphsInArticle)
	for i, a := range e.Attempts {
		fmt.Fprintf(&b, "  %d. %s: ", i+1, a.Strategy)
		if a.Err != "" {
			fmt.Fprintf(&b, "error (%s)\n", a.Err)
			continue
		}
		fmt.Fprintf(&b, "%d runes, %s\n", a.Runes, a.Verdict)
	}
	if hint := e.Page.hint(); hint != "" {
		fmt.Fprintf(&b, "  hint: %s\n", hint)
	}
	return b.String()
}

func (p *HTMLPage) hint() string {
	switch {
	case p.ParagraphsInArticle == 0 && p.Bytes() > 0:
		return "the article container is empty, so this page renders its body with JavaScript; " +
			"importing it needs a browser render, which is not implemented"
	case p.ParagraphsInArticle == 0:
		return "the page was empty at fetch time"
	default:
		return "the body may be behind a paywall, a consent gate, or an unusual template"
	}
}

type HTMLPipeline struct {
	Strategies []HTMLStrategy
	Gate       BodyGate
}

// Parse runs the strategy ladder and returns the accepted text with the
// paragraphs its accepted strategy found and the paragraph indexes that are
// headings.
func (p HTMLPipeline) Parse(ctx context.Context, page *HTMLPage) (string, []string, []int, []Attempt, error) {
	if len(p.Strategies) == 0 {
		return "", nil, nil, nil, fmt.Errorf("extract html: no strategies configured")
	}
	attempts := make([]Attempt, 0, len(p.Strategies))
	for _, s := range p.Strategies {
		if err := ctx.Err(); err != nil {
			return "", nil, nil, attempts, err
		}
		var (
			text     string
			paras    []string
			headings []int
			err      error
		)
		if pa, ok := s.(paragraphExtractor); ok {
			text, paras, headings, err = pa.extract(ctx, page)
		} else {
			text, err = s.Extract(ctx, page)
		}
		if err != nil {
			attempts = append(attempts, Attempt{Strategy: s.Name(), Err: err.Error()})
			continue
		}
		text = restoreTruncatedTail(strings.TrimSpace(text), page)
		gate := p.Gate
		v := gate.Check(text, page)
		attempts = append(attempts, Attempt{
			Strategy: s.Name(),
			Runes:    len([]rune(text)),
			Verdict:  v.String(),
		})
		if v.OK {
			if len(paras) == 0 {
				paras = blockParagraphs(text)
			}
			return text, paras, headings, attempts, nil
		}
	}
	return "", nil, nil, attempts, &ExtractionFailure{
		Ref:      display(page.Item.File + page.Item.URL),
		Page:     page,
		Attempts: attempts,
	}
}

// Run returns the first accepted body, the audit of every attempt, and an error
// when none was accepted. A non-nil error always carries an ExtractionFailure,
// so the caller's message explains the page rather than only that it failed.
func (p HTMLPipeline) Run(ctx context.Context, page *HTMLPage) (string, []Attempt, error) {
	text, _, _, attempts, err := p.Parse(ctx, page)
	return text, attempts, err
}
