package report

import (
	"strings"
	"testing"
	"time"
)

func scopedReport() Report {
	r := sample()
	after := time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	r.Scope = &Scope{
		Method: "compare-sources", Works: []string{"A Study", "Another Work"},
		Kinds: []string{"book", "article"}, NewsExcluded: true,
		After: &after,
	}
	return r
}

func TestScopeLineComesFirstAndNamesTheMethod(t *testing.T) {
	r := scopedReport()
	line := r.ScopeLine()
	if !strings.HasPrefix(line, "Compared") {
		t.Fatalf("the line does not open with the method: %q", line)
	}
	for _, want := range []string{"A Study", "Another Work", "book", "article", "news outlets excluded", "2010"} {
		if !strings.Contains(line, want) {
			t.Fatalf("the line does not name %q:\n%s", want, line)
		}
	}
}

func TestScopeLineIsAbsentOnAnUnscopedReport(t *testing.T) {
	if got := sample().ScopeLine(); got != "" {
		t.Fatalf("a report with no scope printed a line: %q", got)
	}
}

func TestEveryExportCarriesTheSameScopeLine(t *testing.T) {
	r := scopedReport()
	if r.ScopeLine() == "" {
		t.Fatal("the fixture produced no scope line")
	}
	if md := r.Markdown(); !strings.Contains(md, "news outlets excluded") {
		t.Fatalf("the Markdown export lost the scope line:\n%s", md)
	}
	if page := r.PrintHTML(); !strings.Contains(page, "news outlets excluded") {
		t.Fatal("the print page lost the scope line")
	}
	book, err := r.EPUB()
	if err != nil {
		t.Fatalf("EPUB: %v", err)
	}
	if len(book) == 0 {
		t.Fatal("the EPUB export is empty")
	}
}
