package corpus

import (
	"strings"
	"testing"

	"github.com/go-pdfkit/document"
	"github.com/go-pdfkit/extract"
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

func TestCleanPDFPages_preservesShortWordsBeforeSingleLetter(t *testing.T) {
	pages := []document.Page{
		{Number: 1, Blocks: []richdoc.Block{paraBlock("It is a deeply rooted idea in a given context of a party.")}},
	}
	doc := cleanPDFPages(pages)
	got := plainTextOf(doc.Blocks[0])
	for _, bad := range []string{"isa", "ina", "ofa", "toa", "asa"} {
		if strings.Contains(got, bad) {
			t.Fatalf("munged word %q in %q", bad, got)
		}
	}
}

func TestCleanPDFPages_healsTrailingYKerning(t *testing.T) {
	pages := []document.Page{
		{Number: 1, Blocks: []richdoc.Block{paraBlock("the ideolog y and strateg y of the technolog y")}},
	}
	doc := cleanPDFPages(pages)
	got := plainTextOf(doc.Blocks[0])
	for _, good := range []string{"ideology", "strategy", "technology"} {
		if !strings.Contains(got, good) {
			t.Fatalf("kerning not healed: %q", got)
		}
	}
}

func TestCleanPDFPages_dropsBottomFootnoteBlock(t *testing.T) {
	pages := []document.Page{
		{Number: 1, Blocks: []richdoc.Block{
			paraBlock("First page body sentence."),
			paraBlock("4 Throughout his work, the author develops the theory of society."),
		}},
		{Number: 2, Blocks: []richdoc.Block{paraBlock("Second page body sentence.")}},
	}
	doc := cleanPDFPages(pages)
	all := plainTextOf(doc.Blocks[0]) + " " + plainTextOf(doc.Blocks[len(doc.Blocks)-1])
	if strings.Contains(all, "Throughout his work") {
		t.Fatalf("footnote survived: %q", all)
	}
}

func TestCleanPDFPages_stitchesSentenceAcrossPageBreak(t *testing.T) {
	pages := []document.Page{
		{Number: 1, Blocks: []richdoc.Block{
			paraBlock("The geopolitical struggle heightens, most notably in the AW where"),
			paraBlock("5 footnote text here with citation."),
		}},
		{Number: 2, Blocks: []richdoc.Block{
			paraBlock("the permanence of war has become a principal component."),
		}},
	}
	doc := cleanPDFPages(pages)
	got := plainTextOf(doc.Blocks[0])
	if !strings.Contains(got, "in the AW where the permanence") {
		t.Fatalf("not stitched: %q", got)
	}
	if strings.Contains(got, "footnote") {
		t.Fatalf("footnote leaked into stitch: %q", got)
	}
}

func TestCleanPDFPages_healsSoftHyphensPreservingCompounds(t *testing.T) {
	pages := []document.Page{
		{Number: 1, Blocks: []richdoc.Block{paraBlock("possible development anti-capitalist self-made well-known")}},
	}
	doc := cleanPDFPages(pages)
	got := plainTextOf(doc.Blocks[0])
	for _, good := range []string{"possible", "development", "anti-capitalist", "self-made", "well-known"} {
		if !strings.Contains(got, good) {
			t.Fatalf("dehyphenation wrong: %q", got)
		}
	}
}

func TestDropEPUBDotLeaderSections_removesBodyTOCWithDots(t *testing.T) {
	sections := []Section{
		{Title: "Example Author", Text: "Example Author Example Title and Subtitle ................................................."},
		{Title: "Chapter 1", Text: "Real body text without any leaders."},
	}
	got := dropEPUBDotLeaderSections(sections)
	if len(got) != 1 || got[0].Title != "Chapter 1" {
		t.Fatalf("sections = %+v", got)
	}
}

func TestCleanPDFPages_dropsTableOfContentsBlocks(t *testing.T) {
	toc := "Contents 3.4.3 Chinese Characteristics .................... 4.1 Opening Remarks . . . . . . . . . . . . . . 4.2 One Big Pot . . . . . ."
	pages := []document.Page{
		{Number: 1, Blocks: []richdoc.Block{
			paraBlock("Real preface prose that should stay."),
			paraBlock(toc),
		}},
	}
	doc := cleanPDFPages(pages)
	if len(doc.Blocks) != 1 {
		t.Fatalf("blocks = %d, want 1: %+v", len(doc.Blocks), doc.Blocks)
	}
	if got := plainTextOf(doc.Blocks[0]); strings.Contains(got, "....") || !strings.Contains(got, "Real preface prose") {
		t.Fatalf("TOC block survived or prose lost: %q", got)
	}
}

func TestPDFWantsSpace_keepsTightlyJustifiedWordGaps(t *testing.T) {
	prev := extract.Run{Text: "during", X: 78.3, Width: 25.7, Size: 10, Space: 4.78}
	next := extract.Run{Text: "the", X: 105.3, Width: 12.1, Size: 10, Space: 4.78}
	if !pdfWantsSpace(prev, next, 105.3-(78.3+25.7), pdfPositionalSpaceThreshold) {
		t.Fatal("word gap at 0.29 of a space was not recognised")
	}
}

func TestPDFWantsSpace_joinsKerningPieces(t *testing.T) {
	prev := extract.Run{Text: "ideolog", X: 100, Width: 22.5, Size: 10, Space: 2.5}
	next := extract.Run{Text: "y", X: 122.4, Width: 2.4, Size: 10, Space: 2.5}
	if pdfWantsSpace(prev, next, 122.4-(100+22.5), pdfPositionalSpaceThreshold) {
		t.Fatal("kerning gap was read as a space")
	}
}

func TestPDFWantsSpace_keepsKerningInsideWordsWithExplicitSpaces(t *testing.T) {
	prev := extract.Run{Text: "inter", X: 100, Width: 22.5, Size: 11, Space: 2.19}
	next := extract.Run{Text: "vention", X: 123.6, Width: 30, Size: 11, Space: 2.19}
	if pdfWantsSpace(prev, next, 123.6-(100+22.5), pdfExplicitSpaceThreshold) {
		t.Fatal("kerning gap inside a word was read as a space")
	}
}

func TestPDFSpaceThreshold_detectsExplicitRuns(t *testing.T) {
	positional := [][]extract.Run{{{Text: "capitalism"}, {Text: "during"}}}
	explicit := [][]extract.Run{{{Text: "capitalism during"}, {Text: "the last"}}}
	if got := pdfSpaceThreshold(positional); got != pdfPositionalSpaceThreshold {
		t.Fatalf("positional threshold = %.1f", got)
	}
	if got := pdfSpaceThreshold(explicit); got != pdfExplicitSpaceThreshold {
		t.Fatalf("explicit threshold = %.1f", got)
	}
}

func TestPDFKeepHyphenLex_prefersWordFormsInDocument(t *testing.T) {
	lex := &pdfLexicon{
		hyphenated: map[string]int{"co-operation": 4},
		plain:      map[string]int{"developed": 5, "operation": 1},
	}
	if !pdfKeepHyphenLex("co", "operation", lex) {
		t.Fatal("hyphenated compound present in document was dropped")
	}
	if pdfKeepHyphenLex("de", "veloped", lex) {
		t.Fatal("soft hyphen was kept even though the plain word appears in the document")
	}
}

func TestPDFDropSuperscriptLines_removesOwnLineMarkers(t *testing.T) {
	runs := []extract.Run{
		{Text: "49", X: 68, Y: 570, Width: 6, Size: 5.5, Space: 2},
		{Text: "Early on the morning of March 6, 1942", X: 60, Y: 567, Width: 180, Size: 9.5, Space: 2},
	}
	got := pdfDropSuperscriptLines(runs, 9.5, pdfPositionalSpaceThreshold)
	for _, r := range got {
		if r.Text == "49" {
			t.Fatal("superscript marker line survived")
		}
	}
	if len(got) != 1 || !strings.Contains(got[0].Text, "Early on") {
		t.Fatalf("body run lost: %+v", got)
	}
}

func TestPDFDropSuperscriptLines_attachesOrdinalSuffix(t *testing.T) {
	runs := []extract.Run{
		{Text: "th", X: 268.7, Y: 211.3, Width: 5.2, Size: 6.41, Space: 2},
		{Text: "away on the 28", X: 60, Y: 207.6, Width: 208.7, Size: 11, Space: 2},
	}
	got := pdfDropSuperscriptLines(runs, 11, pdfPositionalSpaceThreshold)
	if len(got) != 1 {
		t.Fatalf("want 1 run, got %d: %+v", len(got), got)
	}
	if got[0].Text != "away on the 28th" {
		t.Fatalf("ordinal suffix not attached: %q", got[0].Text)
	}
}

func TestPDFDropSuperscriptLines_dropsUnattachedOrdinalSuffix(t *testing.T) {
	runs := []extract.Run{
		{Text: "th", X: 500, Y: 211.3, Width: 5.2, Size: 6.41, Space: 2},
		{Text: "passed away on the 28 of June 2018", X: 60, Y: 207.6, Width: 180, Size: 11, Space: 2},
	}
	got := pdfDropSuperscriptLines(runs, 11, pdfPositionalSpaceThreshold)
	for _, r := range got {
		if strings.TrimSpace(r.Text) == "th" {
			t.Fatal("unattached ordinal superscript survived")
		}
	}
	if len(got) != 1 || !strings.Contains(got[0].Text, "passed away") {
		t.Fatalf("body run lost: %+v", got)
	}
}

func TestPDFJoin_healsSoftHyphenButKeepsCompounds(t *testing.T) {
	if got := pdfJoin("impor-", "tant"); got != "important" {
		t.Fatalf("soft hyphen not healed: %q", got)
	}
	if got := pdfJoin("well-", "known"); got != "well-known" {
		t.Fatalf("compound hyphen dropped: %q", got)
	}
	if got := pdfJoin("60-", "yearlong"); got != "60-yearlong" {
		t.Fatalf("numeral compound dropped: %q", got)
	}
}

func TestPDFStitchDropCaps_reattachesFloatingInitial(t *testing.T) {
	body := 10.0
	lines := [][]extract.Run{
		{{Text: "hy? Kadri", X: 60, Y: 100, Width: 40, Size: body}},
		{{Text: "W", X: 30, Y: 88, Width: 12, Size: body * 2.4}, {Text: "once", X: 45, Y: 88, Width: 20, Size: body}},
	}
	got := pdfStitchDropCaps(lines, body)
	if len(got) != 2 {
		t.Fatalf("want 2 lines, got %d", len(got))
	}
	if joined := pdfJoinLine(got[0], pdfPositionalSpaceThreshold); !strings.HasPrefix(joined, "W") && !strings.Contains(joined, "Why?") {
		t.Fatalf("drop cap not stitched to previous line: %q", joined)
	}
	if joined := pdfJoinLine(got[1], pdfPositionalSpaceThreshold); strings.HasPrefix(joined, "W") {
		t.Fatalf("drop cap remained on second line: %q", joined)
	}
}

func TestPDFJoinLine_lowercasesSmallCapRuns(t *testing.T) {
	line := []extract.Run{
		{Text: "Tri-", X: 10, Y: 100, Width: 18, Size: 11, Space: 2},
		{Text: "CY", X: 28, Y: 100, Width: 12, Size: 7.7, Space: 2},
		{Text: "cle", X: 40, Y: 100, Width: 18, Size: 7.7, Space: 2},
	}
	if got := pdfJoinLine(line, pdfPositionalSpaceThreshold); got != "Tri-cycle" {
		t.Fatalf("small caps not normalized: %q", got)
	}
}

func TestPDFJoinLine_dropsOverlappingSpaceGlyph(t *testing.T) {
	line := []extract.Run{
		{Text: "Th", X: 121.9, Y: 500, Width: 12.6, Size: 12, Space: 2.39},
		{Text: " ", X: 128.2, Y: 500, Width: 2.9, Size: 12, Space: 2.39},
		{Text: "e aggravation", X: 134.5, Y: 500, Width: 60, Size: 12, Space: 2.39},
	}
	if got := pdfJoinLine(line, pdfPositionalSpaceThreshold); !strings.HasPrefix(got, "The aggravation") {
		t.Fatalf("overlapping space not removed: %q", got)
	}
}

func TestPDFPlausibleTable_rejectsSingleColumnText(t *testing.T) {
	heading := extract.Table{Rows: [][]string{{"Additional bibliographical references"}, {"For the english edition"}, {""}}}
	if pdfPlausibleTable(heading) {
		t.Fatal("single-column prose parsed as table")
	}
	real := extract.Table{Rows: [][]string{{"Year", "Rate"}, {"2020", "4.2"}, {"2021", "5.1"}}}
	if !pdfPlausibleTable(real) {
		t.Fatal("two-column table rejected")
	}
}

func TestHealPDFKerning_splitsGluedPartHeading(t *testing.T) {
	if got := healPDFKerning("PART IIThe History of Revolutions"); got != "PART II The History of Revolutions" {
		t.Fatalf("glued heading not healed: %q", got)
	}
}

func TestDropPDFDebrisSections_dropsSingleCharacterSections(t *testing.T) {
	sections := []Section{
		{Title: "Opening", Text: "k"},
		{Title: "Opening", Text: "/"},
		{Title: "Chapter", Text: "Real prose here."},
	}
	got := dropDebrisSections(sections)
	if len(got) != 1 || got[0].Text != "Real prose here." {
		t.Fatalf("debris sections kept: %+v", got)
	}
}

func TestIsPDFTOCBlock_matchesVariableDotLeaders(t *testing.T) {
	for _, text := range []string{
		"Section 1. Formation .....17",
		"Part 2. Threats ... 3",
		"Introduction ......................19",
	} {
		if !isPDFTOCBlock(text) {
			t.Fatalf("TOC block not matched: %q", text)
		}
	}
	if isPDFTOCBlock("An ordinary sentence with no leaders.") {
		t.Fatal("plain prose matched as TOC")
	}
}

func TestPDFJoinLine_reconstructsSmallCapsTitleCase(t *testing.T) {
	line := []extract.Run{
		{Text: "l", X: 10, Y: 100, Width: 6, Size: 16, Space: 2},
		{Text: "iber", X: 16, Y: 100, Width: 26, Size: 11.2, Space: 2},
		{Text: "A", X: 42, Y: 100, Width: 8, Size: 11.2, Space: 2},
		{Text: "l", X: 50, Y: 100, Width: 5, Size: 11.2, Space: 2},
		{Text: " ", X: 55, Y: 100, Width: 4, Size: 16, Space: 2},
		{Text: "s", X: 59, Y: 100, Width: 5, Size: 16, Space: 2},
		{Text: "oci", X: 64, Y: 100, Width: 18, Size: 11.2, Space: 2},
		{Text: "A", X: 82, Y: 100, Width: 8, Size: 11.2, Space: 2},
		{Text: "lism", X: 90, Y: 100, Width: 26, Size: 11.2, Space: 2},
	}
	if got := pdfJoinLine(line, pdfPositionalSpaceThreshold); got != "Liberal Socialism" {
		t.Fatalf("small caps title case wrong: %q", got)
	}
}

func TestIsPDFTOCBlock_detectsSlashLeaders(t *testing.T) {
	for _, s := range []string{
		"Preface to the Second Edition / ix",
		"Preface to the Author Edition/ xv Rethinking Design",
		"Appendix / 177 Appendix / 180",
	} {
		if !isPDFTOCBlock(s) {
			t.Fatalf("slash leader not detected as TOC: %q", s)
		}
	}
	if isPDFTOCBlock("A normal sentence with a / slash and 12 words.") {
		t.Fatal("plain slash sentence treated as TOC")
	}
}

func TestIsPDFFrontMatterStub_dropsSeriesFrontMatter(t *testing.T) {
	text := strings.Repeat("A series editorial board and advisory board list. ", 45) + " Series Editors; Translation © Example."
	if !isPDFFrontMatterStub(Section{Title: "Series", Text: text}) {
		t.Fatal("long series front matter not treated as stub")
	}
}

func TestSectionsFromRichdoc_joinsChapterHeadingWithSubsection(t *testing.T) {
	doc := &richdoc.Document{Blocks: []richdoc.Block{
		headBlock(6, "1. Chapter Title as Subheading?"),
		headBlock(6, "First Subsection Heading"),
		paraBlock("Body prose."),
	}}
	secs := sectionsFromRichdoc(doc)
	if len(secs) != 1 {
		t.Fatalf("sections = %d, want 1", len(secs))
	}
	want := "1. Chapter Title as Subheading? First Subsection Heading"
	if secs[0].Title != want {
		t.Fatalf("title = %q, want %q", secs[0].Title, want)
	}
}

func TestIsPDFApparatusSection_dropsIndexLetterSection(t *testing.T) {
	body := strings.Repeat("Dahrendorf, Ralf 31 Smith, Adam 81, 103-4 ", 40)
	if !isPDFApparatusSection(Section{Title: "L", Text: body}) {
		t.Fatal("index letter section not treated as apparatus")
	}
	if isPDFApparatusSection(Section{Title: "L", Text: "Ordinary chapter prose without reference numbers."}) {
		t.Fatal("chapter with single-letter title wrongly dropped")
	}
}

func TestIsPDFTOCBlock_detectsUppercaseRomanSlashLeaders(t *testing.T) {
	for _, s := range []string{
		"Introduction / Vii",
		"Appendices / Xii",
		"Notes / IV",
	} {
		if !isPDFTOCBlock(s) {
			t.Fatalf("uppercase roman slash leader not detected as TOC: %q", s)
		}
	}
}

func TestIsPDFApparatusSection_matchesMergedContentsTitle(t *testing.T) {
	title := "CONTENTS Introduction / Vii Appendices to the Shorter Works"
	if !isPDFApparatusSection(Section{Title: title, Text: "Body."}) {
		t.Fatalf("merged contents title not treated as apparatus: %q", title)
	}
}

func TestIsPDFFrontMatterStub_dropsPraisePage(t *testing.T) {
	text := "Praise for The Unexamined Work\n\nA striking and original contribution to the field, widely discussed today."
	if !isPDFFrontMatterStub(Section{Title: "Opening", Text: text}) {
		t.Fatal("praise front matter not treated as stub")
	}
}

func TestDropPDFApparatus_cleansFrontMatterAfterPraisePage(t *testing.T) {
	sections := []Section{
		{Title: "Opening", Text: "Praise for The Book\n\nA short blurb."},
		{Title: "Series Page", Text: "Series Editors: A, B, and C."},
		{Title: "Copyright", Text: "Published by Example Press\nISBN-13: 9790000000000"},
		{Title: "Contents Abbreviations", Text: "Contents\n\nChapter One .... 1"},
		{Title: "Introduction", Text: "Real prose begins here."},
	}
	got := dropPDFApparatus(sections)
	if len(got) != 1 || got[0].Title != "Introduction" {
		t.Fatalf("front matter survived: %+v", got)
	}
}

func TestPDFJoinLine_uppercasesLowercaseRomanCapRun(t *testing.T) {
	line := []extract.Run{
		{Text: "C", X: 72, Y: 100, Width: 14.4, Size: 20, Space: 2},
		{Text: "h", X: 86.4, Y: 100, Width: 10.1, Size: 14, Space: 2},
		{Text: "A", X: 96.6, Y: 100, Width: 10.1, Size: 14, Space: 2},
		{Text: "pter", X: 106.7, Y: 100, Width: 37.3, Size: 14, Space: 2},
		{Text: " ", X: 144, Y: 100, Width: 5.6, Size: 20, Space: 2},
		{Text: "ii", X: 149.6, Y: 100, Width: 11.1, Size: 20, Space: 2},
		{Text: ": ", X: 160.7, Y: 100, Width: 12.2, Size: 20, Space: 2},
	}
	if got := pdfJoinLine(line, pdfPositionalSpaceThreshold); got != "Chapter II:" {
		t.Fatalf("roman numeral small caps wrong: %q", got)
	}
}

func TestPDFListMark_onlyMatchesBullets(t *testing.T) {
	line := func(mark, rest string) []extract.Run {
		return []extract.Run{
			{Text: mark, X: 10, Y: 100, Width: 4, Size: 11, Space: 2},
			{Text: rest, X: 18, Y: 100, Width: 60, Size: 11, Space: 2},
		}
	}
	if _, rest, ok := pdfListMark(line("•", "item"), pdfPositionalSpaceThreshold); !ok || rest != "item" {
		t.Fatalf("bullet not recognised: ok=%v rest=%q", ok, rest)
	}
	for _, mark := range []string{"[", "(", "“", "\"", "—"} {
		if _, _, ok := pdfListMark(line(mark, "Tr. Note"), pdfPositionalSpaceThreshold); ok {
			t.Fatalf("punctuation %q treated as a list marker", mark)
		}
	}
}

func TestPDFBuilder_breaksParagraphOnFirstLineIndent(t *testing.T) {
	b := pdfBuilder{bodySize: 11}
	b.take([]extract.Run{{Text: "First paragraph runs", X: 54, Y: 300, Width: 100, Size: 11, Space: 2}})
	b.take([]extract.Run{{Text: "to the margin and ends.", X: 54, Y: 287, Width: 100, Size: 11, Space: 2}})
	b.take([]extract.Run{{Text: "Second paragraph starts indented", X: 72, Y: 274, Width: 100, Size: 11, Space: 2}})
	b.flush()
	if len(b.out) != 2 {
		t.Fatalf("blocks = %d, want 2 paragraphs", len(b.out))
	}
	first := plainTextOf(b.out[0])
	second := plainTextOf(b.out[1])
	if !strings.HasPrefix(first, "First paragraph") || !strings.HasPrefix(second, "Second paragraph") {
		t.Fatalf("paragraphs = %q then %q", first, second)
	}
}

func TestPromotePDFChapterHeadings_workTitleMarker(t *testing.T) {
	blocks := []richdoc.Block{
		paraBlock("***** ERIN’S HOPE – THE END AND THE MEANS"),
		paraBlock("Body text follows."),
	}
	got := promotePDFChapterHeadings(blocks)
	h, ok := got[0].(richdoc.Heading)
	if !ok || plainTextOf(h) != "ERIN’S HOPE – THE END AND THE MEANS" {
		t.Fatalf("work title not promoted: %#v", got[0])
	}
}

func TestIsPDFApparatusSection_dropsChapterListFragment(t *testing.T) {
	body := "Chapter Liberal Socialism Chapter “Radical Democracy” Chapter Luddism and “Degrowth” Chapter Return to Utopian Socialism? –"
	if !isPDFApparatusSection(Section{Title: "Part One The Possible Alternatives to Communism", Text: body}) {
		t.Fatal("chapter list fragment not treated as apparatus")
	}
	prose := "Chapter One introduces the theme. Chapter Two develops the argument further, and chapter Three concludes it."
	if isPDFApparatusSection(Section{Title: "Prose", Text: prose}) {
		t.Fatal("ordinary prose with chapter references dropped")
	}
}

func TestPDFSmallCapsLine_requiresTwoSmallLetters(t *testing.T) {
	line := []extract.Run{
		{Text: "2", X: 100, Y: 100, Width: 6, Size: 12.7},
		{Text: " edition, 1906", X: 108, Y: 100, Width: 60, Size: 10.8},
	}
	if pdfSmallCapsLine(line) {
		t.Fatal("numeric edition line treated as small caps")
	}
	heading := []extract.Run{
		{Text: "C", X: 72, Y: 100, Width: 14, Size: 20},
		{Text: "hapter ", X: 86, Y: 100, Width: 50, Size: 14},
		{Text: "iii", X: 140, Y: 100, Width: 16, Size: 20},
	}
	if !pdfSmallCapsLine(heading) {
		t.Fatal("chapter heading small caps not detected")
	}
}
