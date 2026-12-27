package corpus

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// stubStrategy returns fixed text or an error, and records that it ran.
type stubStrategy struct {
	name  string
	text  string
	err   error
	calls *int
}

func (s stubStrategy) Name() string { return s.name }

func (s stubStrategy) Extract(context.Context, *HTMLPage) (string, error) {
	if s.calls != nil {
		*s.calls++
	}
	return s.text, s.err
}

func longBody() string { return prose + "\n\n" + prose }

// The precise rung succeeding must not be followed by the others: escalation is
// a cost, and a page that already worked should not pay it.
func TestPipelineStopsAtFirstAcceptedStrategy(t *testing.T) {
	var first, second int
	p := HTMLPipeline{Strategies: []HTMLStrategy{
		stubStrategy{name: "first", text: longBody(), calls: &first},
		stubStrategy{name: "second", text: longBody(), calls: &second},
	}}
	text, attempts, err := p.Run(context.Background(), chromePage())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if text == "" || first != 1 {
		t.Fatalf("first ran %d times, text %d chars", first, len(text))
	}
	if second != 0 {
		t.Fatal("a later strategy ran after the first was accepted")
	}
	if len(attempts) != 1 || attempts[0].Strategy != "first" {
		t.Fatalf("attempts = %+v, want only the first", attempts)
	}
}

// A strategy that returns garbage must be recorded with the reason, and the
// ladder must continue rather than accept it.
func TestPipelineEscalatesPastGarbage(t *testing.T) {
	var third int
	p := HTMLPipeline{Strategies: []HTMLStrategy{
		stubStrategy{name: "empty", err: errors.New("nothing found")},
		stubStrategy{name: "menu", text: "Skip to content\nClose Menu\nBooks\nAuthors"},
		stubStrategy{name: "good", text: longBody(), calls: &third},
	}}
	text, attempts, err := p.Run(context.Background(), chromePage())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if text == "" {
		t.Fatal("no text accepted")
	}
	if third != 1 {
		t.Fatal("the last strategy should have run")
	}
	if len(attempts) != 3 {
		t.Fatalf("attempts = %+v, want three", attempts)
	}
	if attempts[0].Err == "" {
		t.Fatal("an errored strategy should record its error")
	}
	if attempts[1].Verdict == "accepted" || attempts[1].Verdict == "" {
		t.Fatalf("the menu should record a refusal, got %q", attempts[1].Verdict)
	}
}

// When every rung fails, the error must say what each one did. This is the
// diagnostic that turns "it failed" into something actionable.
func TestPipelineFailureExplainsEveryAttempt(t *testing.T) {
	p := HTMLPipeline{Strategies: []HTMLStrategy{
		stubStrategy{name: "empty", err: errors.New("nothing found")},
		stubStrategy{name: "menu", text: "Skip to content\nClose Menu\nBooks"},
	}}
	_, attempts, err := p.Run(context.Background(), chromePage())
	if err == nil {
		t.Fatal("want a failure")
	}
	if len(attempts) != 2 {
		t.Fatalf("attempts = %+v, want two", attempts)
	}
	msg := err.Error()
	for _, want := range []string{"empty", "menu", "nothing found", "runes"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("message %q missing %q", msg, want)
		}
	}
}

// The page description must be in the failure, so an operator can tell an empty
// JS shell from a paywall without fetching the page themselves.
func TestPipelineFailureDescribesPage(t *testing.T) {
	page := chromePage()
	page.Raw = []byte(strings.Repeat("x", 2048))
	page.ParagraphsInArticle = 0
	p := HTMLPipeline{Strategies: []HTMLStrategy{stubStrategy{name: "only", err: errors.New("no")}}}
	_, _, err := p.Run(context.Background(), page)
	if err == nil {
		t.Fatal("want a failure")
	}
	msg := err.Error()
	for _, want := range []string{"2048 bytes", "0 paragraph", "JavaScript"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("message %q missing %q", msg, want)
		}
	}
}

func TestPipelineRequiresAStrategy(t *testing.T) {
	if _, _, err := (HTMLPipeline{}).Run(context.Background(), chromePage()); err == nil {
		t.Fatal("want an error when no strategies are configured")
	}
}

func TestPipelineStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var calls int
	p := HTMLPipeline{Strategies: []HTMLStrategy{
		stubStrategy{name: "a", text: longBody(), calls: &calls},
	}}
	if _, _, err := p.Run(ctx, chromePage()); err == nil {
		t.Fatal("want a cancellation error")
	}
	if calls != 0 {
		t.Fatal("a strategy ran after cancellation")
	}
}

// analyseHTML must find the chrome and count the article paragraphs, because
// every strategy and the validator depend on those two facts.
func TestAnalyseHTMLFindsChromeAndParagraphs(t *testing.T) {
	raw := []byte(`<!doctype html><html><body>
<nav>Home About Contact</nav>
<div class="sidebar"><h3>Also in this issue</h3><ul><li>One</li><li>Two</li></ul></div>
<article><p>First paragraph of the piece.</p><p>Second paragraph of the piece.</p></article>
<footer>Copyright notice</footer>
</body></html>`)
	page := analyseHTML(Item{Title: "A Piece"}, raw, nil)
	for _, want := range []string{"Home About Contact", "Also in this issue", "Copyright notice"} {
		if !strings.Contains(page.Chrome, want) {
			t.Fatalf("chrome %q missing %q", page.Chrome, want)
		}
	}
	if page.ParagraphsInArticle != 2 {
		t.Fatalf("paragraphs = %d, want 2", page.ParagraphsInArticle)
	}
	if strings.Contains(string(page.Stripped), "Also in this issue") {
		t.Fatal("the sidebar should be stripped from the extraction input")
	}
}

// A deferred-fragment page publishes its body through an AJAX endpoint the HTML
// does not name. The action comes from the theme table, and the post id uses the
// camelCase spelling this theme expects.
func TestDeferrableFragmentUsesThemeAction(t *testing.T) {
	raw := []byte(`<!doctype html><html><body>
<div class="article__content"><article data-post-id="202787" class="js-article-content">
<div class="upt-loader"></div></article></div>
<script>var s = {"wordpressAjaxUrl":"https://example.org/wp-admin/admin-ajax.php"};</script>
</body></html>`)
	page := analyseHTML(Item{URL: "https://monthlyreview.org/articles/x/"}, raw, nil)
	target, ok := deferrableFragment(page)
	if !ok {
		t.Fatal("want a fragment target")
	}
	for _, want := range []string{"action=monthly_ajax_article_content", "postId=202787"} {
		if !strings.Contains(target, want) {
			t.Fatalf("target %q missing %q", target, want)
		}
	}
}

func TestDeferrableFragmentUsesCanonicalURLForFileItem(t *testing.T) {
	raw := []byte(`<!doctype html><html><body>
<article data-post-id="202787" class="js-article-content"><div class="upt-loader"></div></article>
<script>var s = {"wordpressAjaxUrl":"https://monthlyreview.org/wp-admin/admin-ajax.php"};</script>
</body></html>`)
	page := analyseHTML(Item{Locator: LocatorFile, Canonical: "https://monthlyreview.org/articles/x/"}, raw, nil)
	target, ok := deferrableFragment(page)
	if !ok {
		t.Fatal("want a fragment target from the canonical URL")
	}
	for _, want := range []string{"action=monthly_ajax_article_content", "postId=202787"} {
		if !strings.Contains(target, want) {
			t.Fatalf("target %q missing %q", target, want)
		}
	}
}

// A page with furniture paragraphs still qualifies: the container looking
// populated is exactly what a skeleton does.
func TestDeferrablePageIgnoresParagraphCount(t *testing.T) {
	page := &HTMLPage{Raw: []byte("x"), ParagraphsInArticle: 9}
	if !deferrablePage(page) {
		t.Fatal("a populated-looking shell must still be deferrable")
	}
}

// An unknown host with no stated action is not guessed at.
func TestDeferrableFragmentDeclinesUnknownTheme(t *testing.T) {
	raw := []byte(`<!doctype html><html><body>
<article data-post-id="7"><div class="loader"></div></article>
<script>var s = {"wordpressAjaxUrl":"https://example.com/wp-admin/admin-ajax.php"};</script>
</body></html>`)
	page := analyseHTML(Item{URL: "https://example.com/a/"}, raw, nil)
	if _, ok := deferrableFragment(page); ok {
		t.Fatal("an unknown theme must not be guessed at")
	}
}

func TestAnalyseHTMLEmptyArticleContainer(t *testing.T) {
	raw := []byte(`<!doctype html><html><body>
<article class="js-article-content"><div class="loader"></div></article>
</body></html>`)
	page := analyseHTML(Item{}, raw, nil)
	if page.ParagraphsInArticle != 0 {
		t.Fatalf("paragraphs = %d, want 0 for a client-rendered shell", page.ParagraphsInArticle)
	}
}

type stubFetcher struct {
	target string
	body   []byte
	err    error
}

func (s *stubFetcher) Get(_ context.Context, ref string, _ int64) ([]byte, error) {
	s.target = ref
	if s.err != nil {
		return nil, s.err
	}
	return s.body, nil
}

func TestDeferStrategyFetchesFragmentAndAcceptsBody(t *testing.T) {
	shell := []byte(`<!doctype html><html><body>
<article data-post-id="202787" class="js-article-content"><div class="upt-loader"></div></article>
<script>var s = {"wordpressAjaxUrl":"https://monthlyreview.org/wp-admin/admin-ajax.php"};</script>
</body></html>`)
	body := "<div><p>" + strings.ReplaceAll(prose, "\n", " ") + "</p></div>"
	fetcher := &stubFetcher{body: []byte(body)}
	page := analyseHTML(Item{
		Locator: LocatorURL,
		URL:     "https://monthlyreview.org/articles/x/",
		Title:   "A Piece",
	}, shell, fetcher)
	p := HTMLPipeline{Strategies: DefaultHTMLStrategies}
	text, attempts, err := p.Run(context.Background(), page)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !strings.Contains(text, "speech protection") {
		t.Fatalf("text = %q, want the fetched fragment prose", text)
	}
	if fetcher.target == "" {
		t.Fatal("the deferred strategy did not fetch a fragment")
	}
	for _, want := range []string{"action=monthly_ajax_article_content", "postId=202787"} {
		if !strings.Contains(fetcher.target, want) {
			t.Fatalf("target %q missing %q", fetcher.target, want)
		}
	}
	if len(attempts) == 0 || attempts[len(attempts)-1].Strategy != "deferred-fragment" {
		t.Fatalf("attempts = %+v, want deferred-fragment last", attempts)
	}
	if attempts[len(attempts)-1].Verdict != "accepted" {
		t.Fatalf("deferred attempt verdict = %q, want accepted", attempts[len(attempts)-1].Verdict)
	}
}

func TestDeferStrategyAppliesUnifiedFloor(t *testing.T) {
	shell := []byte(`<!doctype html><html><body>
<article data-post-id="202787" class="js-article-content"><div class="upt-loader"></div></article>
<script>var s = {"wordpressAjaxUrl":"https://monthlyreview.org/wp-admin/admin-ajax.php"};</script>
</body></html>`)
	short := "<div><p>Three hundred runes is too short for an article body, even when the fragment endpoint returns it verbatim and clean.</p></div>"
	fetcher := &stubFetcher{body: []byte(short)}
	page := analyseHTML(Item{
		Locator: LocatorURL,
		URL:     "https://monthlyreview.org/articles/x/",
		Title:   "A Short Piece",
	}, shell, fetcher)
	p := HTMLPipeline{Strategies: DefaultHTMLStrategies}
	_, attempts, err := p.Run(context.Background(), page)
	if err == nil {
		t.Fatalf("Run accepted a short fragment; attempts = %+v", attempts)
	}
	for _, a := range attempts {
		if a.Strategy == "deferred-fragment" && a.Verdict == "accepted" {
			t.Fatalf("deferred-fragment accepted below the floor: %+v", a)
		}
	}
}

func TestExtractionKeepsAClosingParagraphWhole(t *testing.T) {
	const bio = "Gerald Horne holds the John J. and Rebecca Moores Chair of History and " +
		"African American Studies at the University of Houston. He is the author of more " +
		"than thirty books, including most recently The Apocalypse of Settler Colonialism."
	raw := []byte(`<!doctype html><html><body><article>` +
		strings.Repeat(`<p>`+strings.Repeat("The argument runs through the sources at length. ", 8)+`</p>`, 10) +
		`<p>` + bio + `</p></article></body></html>`)
	page := analyseHTML(Item{Title: "A Piece"}, raw, nil)
	text, _, err := (HTMLPipeline{Strategies: DefaultHTMLStrategies, Gate: BodyGate{}}).Run(context.Background(), page)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if !strings.HasSuffix(text, bio) {
		t.Fatalf("the closing paragraph is not whole:\n%s", text)
	}
}

func TestRestoreTruncatedTailLeavesAWholeParagraphAlone(t *testing.T) {
	const bio = "Gerald Horne holds the John J. and Rebecca Moores Chair of History."
	page := &HTMLPage{ArticleParagraphs: []string{bio}}
	if got := restoreTruncatedTail(bio, page); got != bio {
		t.Fatalf("a whole paragraph was rewritten:\n%s", got)
	}
}

func TestRestoreTruncatedTailIgnoresAMereCoincidenceOfOpeningWords(t *testing.T) {
	page := &HTMLPage{ArticleParagraphs: []string{"Gerald Horne holds the John J. and Rebecca Moores Chair of History."}}
	if got := restoreTruncatedTail("Gerald Horne holds", page); got != "Gerald Horne holds" {
		t.Fatalf("a short fragment was treated as a cut-off paragraph:\n%s", got)
	}
}
