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
//
// Every strategy is a different guess about where the article is. The cheapest
// and most precise guess goes first; each later one is more permissive and
// likelier to drag in chrome. A gate sits between the rungs and judges the
// output rather than the input, because the input is what we do not understand:
// a template that hides its body in a sidebar, loads it from an AJAX endpoint,
// or renders it in the browser all look like ordinary HTML at this layer.
//
// Adding an approach means implementing HTMLStrategy and appending it to the
// ladder. Nothing else changes.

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

// floorSetter is a strategy whose confidence in its own source justifies a
// different length floor than the default.
//
// A heuristic rung guesses where the article is, so a short result from it is
// usually chrome. A rung that followed the page's own declaration of its body is
// not guessing, so a short result there is real content: a poem, a notice, a
// single-paragraph statement. Only such a rung sets this.
type floorSetter interface {
	floor() int
}

// HTMLPage is one fetched page, analysed once so every strategy shares the work
// and a diagnostic can describe what the page actually looked like.
type HTMLPage struct {
	// Item is the manifest or export item this page belongs to.
	Item Item
	// Fetcher is the guarded client, for a strategy that needs a second
	// request (a fragment hydrator, for example). May be nil on a file-only run.
	Fetcher *Fetcher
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
}

// Bytes is the fetched size, for diagnostics.
func (p *HTMLPage) Bytes() int { return len(p.Raw) }

// analyseHTML parses the page once and records the facts every strategy and the
// gate need.
func analyseHTML(item Item, raw []byte, fetcher *Fetcher) *HTMLPage {
	page := &HTMLPage{Item: item, Fetcher: fetcher, Raw: raw, Stripped: raw}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return page
	}

	var chrome strings.Builder
	collectChrome(doc, &chrome)
	page.Chrome = chrome.String()
	page.ParagraphsInArticle = countArticleParagraphs(doc)

	removeElements(doc)
	var buf bytes.Buffer
	if err := html.Render(&buf, doc); err == nil {
		page.Stripped = buf.Bytes()
	}
	return page
}

// chromePatterns match class and id fragments that mark layout rather than
// content. They cover the common CMS conventions so a page does not have to be
// named for its chrome to be recognised.
//
// Each pattern must be specific enough not to match a content container. A bare
// "main" would delete `<div id="main" class="entry-content main">`, which on many
// themes is the article itself. The same applies to "header" and "footer": a
// theme may name a content block that way, so the match is on the word as it is
// normally written on chrome, not on any class containing the letters.
var chromePatterns = []string{
	"sidebar", "widget", "related-posts", "related-articles", "navigation",
	"breadcrumb", "menu", "share-", "social", "comments-area", "comment-list",
	"site-footer", "site-header", "cookie", "newsletter", "subscribe",
	"promo", "advert", "sponsor",
}

// collectChrome gathers the text of elements that are layout, for the gate to
// compare an extraction against.
//
// A node holding prose is not chrome, even if its class says it is. Blogger's
// post lives in a `.widget` container, so collecting that class made the article
// part of the "chrome" it was then compared against: an extraction of real prose
// scored 97% overlap with itself and was refused.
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
	// An element that contains the article is never chrome, whatever its class.
	// A theme commonly wraps the whole page in `#main` or `.content`, and
	// deleting that wrapper deletes the story.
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

// distinctiveWords returns the words long enough to be a label rather than
// grammar. "the" appears in every nav bar and every article, so counting it
// would flatten the difference the check exists to detect.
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

// hint is the most likely cause, inferred from the page rather than guessed from
// the URL. It is advice, never used to choose a strategy: a wrong hint is
// harmless, a wrong automatic choice is not.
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

// HTMLPipeline tries strategies in order and stops at the first body the gate
// accepts.
//
// Every rung works from the same in-memory page, so escalation costs parses and
// never another request. That is what makes an optimistic first rung affordable.
type HTMLPipeline struct {
	Strategies []HTMLStrategy
	Gate       BodyGate
}

// Run returns the first accepted body, the audit of every attempt, and an error
// when none was accepted. A non-nil error always carries an ExtractionFailure,
// so the caller's message explains the page rather than only that it failed.
func (p HTMLPipeline) Run(ctx context.Context, page *HTMLPage) (string, []Attempt, error) {
	if len(p.Strategies) == 0 {
		return "", nil, fmt.Errorf("extract html: no strategies configured")
	}
	attempts := make([]Attempt, 0, len(p.Strategies))
	for _, s := range p.Strategies {
		if err := ctx.Err(); err != nil {
			return "", attempts, err
		}
		text, err := s.Extract(ctx, page)
		if err != nil {
			attempts = append(attempts, Attempt{Strategy: s.Name(), Err: err.Error()})
			continue
		}
		text = strings.TrimSpace(text)
		gate := p.Gate
		if fs, ok := s.(floorSetter); ok {
			if f := fs.floor(); f > 0 && f < gate.resolve().MinRunes {
				gate.MinRunes = f
			}
		}
		v := gate.Check(text, page)
		attempts = append(attempts, Attempt{
			Strategy: s.Name(),
			Runes:    len([]rune(text)),
			Verdict:  v.String(),
		})
		if v.OK {
			return text, attempts, nil
		}
	}
	return "", attempts, &ExtractionFailure{
		Ref:      display(page.Item.File + page.Item.URL),
		Page:     page,
		Attempts: attempts,
	}
}
