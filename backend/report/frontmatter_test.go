package report

import (
	"strings"
	"testing"
	"time"
)

func frontSample() Report {
	return Report{
		Question:    "How did the Wagner Group operate in Africa?",
		Method:      "literature-review",
		GeneratedAt: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC),
		Summary:     "It traded security for concessions [1].",
		Sections: []Section{
			{Title: "Business model", Blocks: []Block{{Text: "Security for minerals [1].", Footnotes: []int{1}}}},
			{Title: "Aftermath", Blocks: []Block{{Text: "States lost leverage [2].", Footnotes: []int{2}}}},
		},
		Sources: []Source{
			{ChunkID: 1, DocumentID: 10, Title: "A Report", Kind: "article", Quote: "q"},
			{ChunkID: 2, DocumentID: 11, Title: "A Book", Kind: "book", Quote: "q"},
			{ChunkID: 3, DocumentID: 10, Title: "A Report", Kind: "article", Quote: "q2"},
		},
	}
}

func TestPrintPageOpensWithACoverAndItsStats(t *testing.T) {
	page := frontSample().PrintHTML()
	for _, want := range []string{
		"<p class=\"kicker\">Research report</p>",
		"How did the Wagner Group operate in Africa?",
		"Method: Literature Review",
		"26 December 2026",
		"1 article",
		"1 book",
		"3 passages",
		"minutes to read",
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("print page is missing %q", want)
		}
	}
}

func TestPrintPageHasAnAbstractAndAContentsList(t *testing.T) {
	page := frontSample().PrintHTML()
	abstractAt := strings.Index(page, "<h2>Abstract</h2>")
	contentsAt := strings.Index(page, "<h2>Contents</h2>")
	bodyAt := strings.Index(page, "Business model")
	if abstractAt < 0 || contentsAt < 0 {
		t.Fatalf("print page lacks an abstract or contents:\n%s", page)
	}
	if abstractAt >= contentsAt || contentsAt >= bodyAt {
		t.Fatalf("order is abstract=%d contents=%d body=%d", abstractAt, contentsAt, bodyAt)
	}
	if !strings.Contains(page, `<a href="#business-model">Business model</a>`) {
		t.Fatalf("contents does not link the section:\n%s", page)
	}
	if !strings.Contains(page, `<section id="business-model">`) {
		t.Fatalf("the section carries no anchor:\n%s", page)
	}
}

func TestPrintPageSaysNothingAboutThreadsOrTurns(t *testing.T) {
	page := frontSample().PrintHTML()
	for _, banned := range []string{"thread", "Thread", "Turn 1", "Turn 2", "Every report", "turn 1", "turn 2"} {
		if strings.Contains(page, banned) {
			t.Fatalf("the standalone document still says %q", banned)
		}
	}
}

func TestPrintPageCarriesItsPaginationScript(t *testing.T) {
	page := frontSample().PrintHTML()
	if !strings.Contains(page, "Page \" + (index + 1) + \" of \" + total") {
		t.Fatal("print page has no page-number footer")
	}
	if !strings.Contains(page, ".sheet { position: relative;") {
		t.Fatal("print page has no sheet styles")
	}
	if !strings.Contains(page, "beforeprint") {
		t.Fatal("print page does not re-paginate before printing")
	}
}

func TestTheStatsCountWorksOnceAndIgnoreDuplicatePassages(t *testing.T) {
	stats := countSources(frontSample().Sources)
	if stats.Articles != 1 || stats.Books != 1 {
		t.Fatalf("stats = %+v, want one article and one book", stats)
	}
	if stats.Sources != 3 {
		t.Fatalf("passages = %d, want the three cited passages", stats.Sources)
	}
}

func TestAnEmptyReportStillReadsAsADocument(t *testing.T) {
	page := Report{Question: "What is the mechanism?"}.PrintHTML()
	if !strings.Contains(page, "What is the mechanism?") {
		t.Fatal("the question is missing")
	}
	if !strings.Contains(page, "<h2>Abstract</h2>") {
		t.Fatal("an empty report has no abstract")
	}
	if !strings.Contains(page, "answers the question above") {
		t.Fatal("an empty report has no fallback abstract")
	}
}
