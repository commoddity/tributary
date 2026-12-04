package corpus

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/internal/contract"
)

// Body is what an adapter returns: ordered sections or timed segments.
func TestExtractPlainText(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("First paragraph.\n\nSecond paragraph.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	item := Item{Line: 1, Kind: contract.KindOther, Locator: LocatorFile, File: path}
	body, err := Extract(context.Background(), item, Options{})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(body.Sections) != 1 {
		t.Fatalf("sections = %d, want 1", len(body.Sections))
	}
	if !strings.Contains(body.Sections[0].Text, "First paragraph") {
		t.Fatalf("text = %q", body.Sections[0].Text)
	}
	if len(body.Segments) != 0 {
		t.Fatal("segments must be empty for a text body")
	}
}

// A realistic article: long enough to clear the body floor, with navigation,
// an in-article sidebar and a footer that must all be excluded.
const articleBody = `Australia's record on speech is instructive. A country with no constitutional
protection at all cannot afford to be relaxed about new restrictions, because
every restriction it passes is one that a future government inherits. The
argument for caution is not abstract. It is the ordinary experience of living
under laws whose limits were set by people who assumed they would always be in
charge. That assumption has never survived contact with power, and it will not
survive this one either.` + "\n\n" + `The practical consequence is that a
proposal which looks modest today becomes the precedent for something larger
tomorrow. Each step is justified by the last. The pattern repeats across policy
areas and across decades, and the only reliable brake is a refusal to start.`

func TestExtractHTML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "page.html")
	page := `<!doctype html><html><head><title>A Sample Page</title>
<meta name="author" content="A. Writer"></head><body>
<nav>Home | About</nav>
<script>var tracking = 1;</script>
<article><h1>A Sample Page</h1><p>` + articleBody + `</p></article>
<aside class="article__sidebar">Also in this issue</aside>
<footer>Copyright notice</footer></body></html>`
	if err := os.WriteFile(path, []byte(page), 0o600); err != nil {
		t.Fatal(err)
	}
	item := Item{Line: 1, Kind: contract.KindArticle, Locator: LocatorFile, File: path, Title: "A Sample Page"}
	body, err := Extract(context.Background(), item, Options{})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(body.Sections) == 0 {
		t.Fatal("no sections")
	}
	all := body.Text()
	if !strings.Contains(all, "record on speech") {
		t.Fatalf("body missing article text: %q", all)
	}
	for _, unwanted := range []string{"Home | About", "tracking", "Copyright notice", "Also in this issue"} {
		if strings.Contains(all, unwanted) {
			t.Fatalf("body contains %q; navigation, script, sidebar and footer must be removed", unwanted)
		}
	}
}

// A client-rendered article has an empty body element and its navigation in the
// markup. The extractor's fallback returns that navigation, and importing it
// would produce a citation quoting a table of contents. It must be a failure.
func TestExtractHTMLRejectsClientRenderedPage(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "shell.html")
	page := `<!doctype html><html><head><title>Every week, another</title></head><body>
<nav>Skip to content</nav>
<div class="article__content"><article data-post-id="1"><div class="upt-loader"></div></article></div>
<div class="sidebar"><h3>Also in this issue</h3><ul>
<li>Braverman, Monopoly Capital, and AI</li>
<li>The Classic Transcending Borders and Ages</li>
<li>Article by Marge Piercy</li>
<li>They are killing us off</li>
</ul></div></body></html>`
	if err := os.WriteFile(path, []byte(page), 0o600); err != nil {
		t.Fatal(err)
	}
	item := Item{Line: 1, Kind: contract.KindArticle, Locator: LocatorFile, File: path, Title: "Every week, another"}
	_, err := Extract(context.Background(), item, Options{})
	if err == nil {
		t.Fatal("a page with no article body must not import as a document")
	}
	// Any of these is a correct rejection: the library finding nothing, our own
	// floor, or no main content. What must not happen is a document.
	if err == nil {
		t.Fatal("a page with no article body must not import as a document")
	}
	msg := err.Error()
	if !strings.Contains(msg, "no main content") && !strings.Contains(msg, "under the") &&
		!strings.Contains(msg, "not long enough") {
		t.Fatalf("error %q should say the page has no usable body", msg)
	}
}

// The floor must not reject a real article, however plainly it is marked up.
func TestExtractHTMLKeepsRealArticle(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "short.html")
	page := `<!doctype html><html><head><title>Short</title></head><body>
<nav>Home | About</nav>
<article><h1>Short</h1><p>` + articleBody + `</p></article>
</body></html>`
	if err := os.WriteFile(path, []byte(page), 0o600); err != nil {
		t.Fatal(err)
	}
	item := Item{Line: 1, Kind: contract.KindArticle, Locator: LocatorFile, File: path, Title: "Short"}
	body, err := Extract(context.Background(), item, Options{})
	if err != nil {
		t.Fatalf("a real article must import: %v", err)
	}
	if !strings.Contains(body.Text(), "record on speech") {
		t.Fatalf("body = %q", body.Text())
	}
}

func TestSentenceCount(t *testing.T) {
	cases := map[string]int{
		"": 0,
		"Skip to content\nClose Menu\nBooks\nAuthors":          0,
		"One sentence here.\nSecond one here.":                 2,
		"a b c":                                                0,
		"The quick brown fox jumps over it.":                   1,
		"Also in this issue\nDecember 2024 (Volume 76, No. 7)": 0,
	}
	for text, want := range cases {
		if got := sentenceCount(text); got != want {
			t.Fatalf("sentenceCount(%q) = %d, want %d", text, got, want)
		}
	}
}

func TestExtractPDF(t *testing.T) {
	// The fixture is a small PDF with a text layer and numbered section
	// headings. Heading levels are inferred, so only titles and order are
	// asserted.
	item := Item{Line: 1, Kind: contract.KindBook, Locator: LocatorFile, File: "testdata/sample.pdf"}
	body, err := Extract(context.Background(), item, Options{})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(body.Sections) < 2 {
		t.Fatalf("sections = %d, want at least 2 from headings", len(body.Sections))
	}
	if !strings.Contains(body.Sections[0].Title, "Introduction") {
		t.Fatalf("first section title = %q", body.Sections[0].Title)
	}
	for i, s := range body.Sections {
		if s.Title == "" {
			t.Fatalf("section %d has no title", i)
		}
	}
}

func TestExtractEPUB(t *testing.T) {
	// The fixture's spine is the reverse of its filename order, so a reader
	// that sorts by name fails here.
	item := Item{Line: 1, Kind: contract.KindBook, Locator: LocatorFile, File: "testdata/sample.epub"}
	body, err := Extract(context.Background(), item, Options{})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(body.Sections) != 2 {
		t.Fatalf("sections = %d, want 2", len(body.Sections))
	}
	if body.Sections[0].Title != "Second Chapter" || body.Sections[1].Title != "First Chapter" {
		t.Fatalf("spine order not honoured: %q then %q", body.Sections[0].Title, body.Sections[1].Title)
	}
}

func TestExtractPDFScanned(t *testing.T) {
	item := Item{Line: 1, Kind: contract.KindBook, Locator: LocatorFile, File: "testdata/scanned.pdf"}
	_, err := Extract(context.Background(), item, Options{})
	if err == nil {
		t.Fatal("want an error for a PDF with no text layer")
	}
	var scanned *ScannedPDFError
	if !errors.As(err, &scanned) {
		t.Fatalf("err = %T (%v), want *ScannedPDFError", err, err)
	}
}

func TestExtractUnsupportedKind(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "x.docx")
	if err := os.WriteFile(path, []byte("not really docx"), 0o600); err != nil {
		t.Fatal(err)
	}
	item := Item{Line: 1, Kind: contract.KindBook, Locator: LocatorFile, File: path}
	_, err := Extract(context.Background(), item, Options{})
	if err == nil {
		t.Fatal("want an error for an unsupported file type")
	}
}

func TestBodyText(t *testing.T) {
	b := Body{Sections: []Section{{Title: "One", Text: "alpha"}, {Title: "Two", Text: "beta"}}}
	if got := b.Text(); !strings.Contains(got, "alpha") || !strings.Contains(got, "beta") {
		t.Fatalf("Text() = %q", got)
	}
	if b.IsEmpty() {
		t.Fatal("IsEmpty on a non-empty body")
	}
	if !(&Body{}).IsEmpty() {
		t.Fatal("IsEmpty on an empty body")
	}
}
