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

func TestExtractHTML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "page.html")
	page := `<!doctype html><html><head><title>A Sample Page</title>
<meta name="author" content="A. Writer"></head><body>
<nav>Home | About</nav>
<script>var tracking = 1;</script>
<article><h1>A Sample Page</h1><p>The first paragraph of the article.</p>
<p>The second paragraph carries the argument further.</p></article>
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
	if !strings.Contains(all, "first paragraph") {
		t.Fatalf("body missing article text: %q", all)
	}
	for _, unwanted := range []string{"Home | About", "tracking", "Copyright notice"} {
		if strings.Contains(all, unwanted) {
			t.Fatalf("body contains %q; navigation, script and footer must be removed", unwanted)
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
