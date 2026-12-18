package corpus

import (
	"strings"
	"testing"

	"github.com/go-pdfkit/document"
	"github.com/go-richdoc/richdoc"
)

func paraBlock(s string) richdoc.Block {
	return richdoc.Paragraph{Inlines: []richdoc.Inline{richdoc.Text{Value: s}}}
}

func headBlock(level int, s string) richdoc.Block {
	return richdoc.Heading{Level: level, Inlines: []richdoc.Inline{richdoc.Text{Value: s}}}
}

func TestCleanPDFPages_stripsRunningHeadersAndPageNumbers(t *testing.T) {
	pages := []document.Page{
		{Number: 1, Blocks: []richdoc.Block{paraBlock("Chapter Title 1"), paraBlock("first body paragraph")}},
		{Number: 2, Blocks: []richdoc.Block{paraBlock("Chapter Title 2"), paraBlock("second body paragraph")}},
		{Number: 3, Blocks: []richdoc.Block{paraBlock("Chapter Title 3"), paraBlock("third body paragraph")}},
		{Number: 4, Blocks: []richdoc.Block{paraBlock("Chapter Title 4"), paraBlock("fourth body paragraph")}},
	}
	doc := cleanPDFPages(pages)
	var joined []string
	for _, b := range doc.Blocks {
		joined = append(joined, plainTextOf(b))
	}
	all := strings.Join(joined, " | ")
	if strings.Contains(all, "Chapter Title") {
		t.Fatalf("running header survived: %q", all)
	}
	if !strings.Contains(all, "first body paragraph") || !strings.Contains(all, "fourth body paragraph") {
		t.Fatalf("body text lost: %q", all)
	}
}

func TestCleanPDFPages_rejoinsHyphenatedWordAcrossPages(t *testing.T) {
	pages := []document.Page{
		{Number: 1, Blocks: []richdoc.Block{paraBlock("infrastructure, ag-")}},
		{Number: 2, Blocks: []richdoc.Block{paraBlock("ricultural and energy protections")}},
	}
	doc := cleanPDFPages(pages)
	var sb strings.Builder
	for _, b := range doc.Blocks {
		sb.WriteString(plainTextOf(b))
	}
	if got := sb.String(); !strings.Contains(got, "agricultural") || strings.Contains(got, "ag-") {
		t.Fatalf("hyphen not rejoined: %q", got)
	}
}

func TestDropPDFApparatus_removesContentsAndFrontMatter(t *testing.T) {
	sections := []Section{
		{Title: "CABRAL", Text: "IntrFodução scrambled cover overprint"},
		{Title: "AMÍLCAR CABRAL", Text: "1804 Books (USA) https://1804books.com/ Batalla www.batalladeideas.com.ar"},
		{Title: "Index", Text: "Introduction: Amílcar Cabral .......... 9 Desmond Fonseca"},
		{Title: "Introduction: Amílcar Cabral", Text: "Amílcar Cabral was born nine months after Lenin died."},
	}
	got := dropPDFApparatus(sections)
	if len(got) != 1 {
		t.Fatalf("sections = %d, want 1: %+v", len(got), got)
	}
	if got[0].Title != "Introduction: Amílcar Cabral" {
		t.Fatalf("kept section = %q", got[0].Title)
	}
}

func TestSectionsFromRichdoc_mergesBareNumeralChapterHeading(t *testing.T) {
	doc := &richdoc.Document{Blocks: []richdoc.Block{
		headBlock(6, "1."),
		headBlock(2, "AGROECOLOGY: A LITTLE-KNOWN SOCIALIST ACHIEVEMENT"),
		paraBlock("The chapter body."),
	}}
	secs := sectionsFromRichdoc(doc)
	if len(secs) != 1 {
		t.Fatalf("sections = %d, want 1", len(secs))
	}
	if want := "1. AGROECOLOGY: A LITTLE-KNOWN SOCIALIST ACHIEVEMENT"; secs[0].Title != want {
		t.Fatalf("title = %q, want %q", secs[0].Title, want)
	}
}

func TestPromotePDFChapterHeadings_splitsPlainChapterParagraphs(t *testing.T) {
	doc := &richdoc.Document{Blocks: []richdoc.Block{
		paraBlock("BOOK ONE"),
		paraBlock("The first chapter body paragraph."),
		paraBlock("Chapter Two"),
		paraBlock("The second chapter body paragraph."),
	}}
	got := promotePDFChapterHeadings(doc.Blocks)
	headingCount := 0
	for _, b := range got {
		if _, ok := b.(richdoc.Heading); ok {
			headingCount++
		}
	}
	if headingCount != 2 {
		t.Fatalf("headings promoted = %d, want 2", headingCount)
	}
}

func TestNormalizeFurnitureKey_stripsLeadingAndTrailingPageNumber(t *testing.T) {
	cases := map[string]string{
		"64 The Accumulation of Waste Companion": "the accumulation of waste companion",
		"The Accumulation of Waste Companion 65": "the accumulation of waste companion",
	}
	for in, want := range cases {
		got, hasNum := normalizeFurnitureKey(in)
		if !hasNum || got != want {
			t.Fatalf("normalizeFurnitureKey(%q) = (%q, %v), want (%q, true)", in, got, hasNum, want)
		}
	}
}

func TestDropEPUBDotLeaderSections_removesTOCHeadings(t *testing.T) {
	sections := []Section{
		{Title: "Preface ............................................................................................", Text: "Contents Preface .... 3 Introduction .... 5"},
		{Title: "Chapter 1 - Ancient Society", Text: "Ancient body text."},
	}
	got := dropEPUBDotLeaderSections(sections)
	if len(got) != 1 || got[0].Title != "Chapter 1 - Ancient Society" {
		t.Fatalf("sections = %+v", got)
	}
}

func TestIsPDFApparatusSection_matchesListOfFigures(t *testing.T) {
	if !isPDFApparatusSection(Section{Title: "List of Figures", Text: "Fig. 1: A"}) {
		t.Error("isPDFApparatusSection(List of Figures) = false, want true")
	}
	if isPDFApparatusSection(Section{Title: "Introduction", Text: "Real prose."}) {
		t.Error("isPDFApparatusSection(Introduction) = true, want false")
	}
}
