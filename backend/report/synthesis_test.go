package report

import (
	"strings"
	"testing"
	"time"
)

// turn is one finished report as the thread stored it.
func turn(question, summary string, numbers ...int) Turn {
	out := Turn{Question: question, Summary: summary}
	for _, n := range numbers {
		out.Sources = append(out.Sources, Source{
			ChunkID: int64(n), DocumentID: int64(n), Title: "A Work",
			Quote: "It said so.", N: n,
		})
	}
	return out
}

// A continuation must say it continues, and which report it extends.
func TestAContinuationSaysWhatItExtends(t *testing.T) {
	r := sample()
	r.Question = "Please address these open questions:\n- Where does the money go?"
	r.Continues = &Continuation{
		Question: "Where does the mechanism sit?",
		Summary:  "It sits in unequal exchange [3], not in finance capital.",
	}
	preamble := r.Preamble()
	if !strings.Contains(preamble, "continues an earlier one") {
		t.Fatalf("preamble does not say it continues: %q", preamble)
	}
	if !strings.Contains(preamble, "Where does the mechanism sit?") {
		t.Fatalf("preamble does not name the earlier question: %q", preamble)
	}
	if !strings.Contains(preamble, "\n- ") {
		t.Fatalf("preamble is not a bullet list: %q", preamble)
	}
	if !strings.Contains(preamble, "unequal exchange") {
		t.Fatalf("preamble does not say what the earlier report concluded: %q", preamble)
	}
	if !strings.Contains(preamble, "Where does the money go?") {
		t.Fatalf("preamble does not name the follow-up question: %q", preamble)
	}
	if strings.Contains(preamble, "[3]") {
		t.Fatalf("the parent's marker leaked into the preamble: %q", preamble)
	}
}

func TestAFirstReportHasNoPreamble(t *testing.T) {
	if p := sample().Preamble(); p != "" {
		t.Fatalf("a first report rendered a preamble: %q", p)
	}
}

func TestAContinuationIsHeadedAsOne(t *testing.T) {
	r := sample()
	r.Continues = &Continuation{Question: "An earlier question?"}
	if !strings.HasPrefix(r.Heading(), "Continued: ") {
		t.Fatalf("heading = %q", r.Heading())
	}
	md := r.Markdown()
	if !strings.Contains(md, "This report continues an earlier one") {
		t.Fatalf("markdown has no preamble:\n%s", md)
	}
	if !strings.Contains(r.PrintHTML(), "This report continues an earlier one") {
		t.Fatal("print page has no preamble")
	}
	epub, err := r.EPUB()
	if err != nil {
		t.Fatal(err)
	}
	if len(epub) == 0 {
		t.Fatal("epub is empty")
	}
}

// Compile merges the thread's reports without rewriting a word of them.
func TestCombineKeepsEveryClaimAndMergesTheSources(t *testing.T) {
	first := Turn{
		Question: "Where does the mechanism sit?",
		Summary:  "It sits in unequal exchange [1].",
		Sections: []Section{{Title: "Unequal exchange", Blocks: []Block{
			{Text: "Prices are the mechanism [1].", Footnotes: []int{1}},
		}}},
		OpenQuestions: []string{"Which edition?"},
		Sources: []Source{
			{ChunkID: 11, DocumentID: 7, Title: "River Notes", Quote: "Prices are the mechanism.", N: 1},
		},
	}
	second := Turn{
		Question: "And what about finance capital?",
		Summary:  "Finance capital is not the mechanism [2].",
		Sections: []Section{{Title: "Finance capital", Blocks: []Block{
			{Text: "It is a different claim [1][2].", Footnotes: []int{1, 2}},
		}}},
		OpenQuestions: []string{"Which edition?", "What would settle it?"},
		Sources: []Source{
			{ChunkID: 11, DocumentID: 7, Title: "River Notes", Quote: "Prices are the mechanism.", N: 1},
			{ChunkID: 12, DocumentID: 8, Title: "Other Notes", Quote: "It happened later.", N: 2},
		},
	}
	combined := Combine([]Turn{first, second})

	if len(combined.Sources) != 2 {
		t.Fatalf("sources = %d, want the two distinct passages: %+v", len(combined.Sources), combined.Sources)
	}
	md := combined.Markdown()
	for _, want := range []string{
		"Prices are the mechanism [1].",
		"It is a different claim [1][2].",
		"Where does the mechanism sit?",
		"And what about finance capital?",
		"This document collects 2 answers",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("compiled markdown is missing %q:\n%s", want, md)
		}
	}
	if got := strings.Count(md, "Which edition?"); got != 1 {
		t.Fatalf("a shared open question appears %d times:\n%s", got, md)
	}
	if !strings.Contains(md, "What would settle it?") {
		t.Fatal("a later turn's open question was dropped")
	}
}

// A compiled report's numbers are the thread's, and they can have gaps.
func TestCombineKeepsTheThreadsNumbering(t *testing.T) {
	combined := Combine([]Turn{
		turn("First", "", 4),
		turn("Second", "", 9, 11),
	})
	got := combined.Numbers()
	want := []int{4, 9, 11}
	if len(got) != len(want) {
		t.Fatalf("numbers = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("numbers = %v, want %v", got, want)
		}
	}
	md := combined.Markdown()
	if !strings.Contains(md, "**4.** «A Work»") || !strings.Contains(md, "**11.** «A Work»") {
		t.Fatalf("the source list was renumbered:\n%s", md)
	}
	if !strings.Contains(combined.PrintHTML(), `<li id="footnote-9">`) {
		t.Fatal("the print page lost the thread's number for a source")
	}
	if src, ok := combined.FootnoteOf(9); !ok || src.ChunkID != 9 {
		t.Fatalf("footnote 9 = %+v, %v", src, ok)
	}
	if _, ok := combined.FootnoteOf(5); ok {
		t.Fatal("a gap resolved to a source")
	}
}

func TestCombineOfOneTurnHasNoCompileSummary(t *testing.T) {
	combined := Combine([]Turn{turn("Only this", "", 1)})
	if combined.Summary != "" {
		t.Fatalf("a single-turn compile announced itself: %q", combined.Summary)
	}
	if combined.Question != "Compiled report" {
		t.Fatalf("question = %q", combined.Question)
	}
}

func TestCombineOfNothingIsEmpty(t *testing.T) {
	if got := Combine(nil); len(got.Sections) != 0 || len(got.Sources) != 0 {
		t.Fatalf("an empty thread compiled to %+v", got)
	}
}

func TestCombineKeepsAPartialTurnVisible(t *testing.T) {
	partial := turn("A cut-short turn", "", 1)
	partial.Partial = true
	partial.Unanswered = []string{"What did independence change?"}
	combined := Combine([]Turn{partial, turn("A complete turn", "", 2)})
	if !combined.Partial {
		t.Fatal("a partial turn was compiled as if it were complete")
	}
	if md := combined.Markdown(); !strings.Contains(md, "What did independence change?") {
		t.Fatalf("the unanswered question was dropped:\n%s", md)
	}
}

func TestCompileIdentifierIsStable(t *testing.T) {
	when := time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)
	combined := Combine([]Turn{turn("A", "", 1)})
	combined.GeneratedAt = when
	if got := combined.Identifier(); !strings.HasPrefix(got, "urn:uuid:") {
		t.Fatalf("identifier = %q", got)
	}
}

func TestCombineGivesEachTurnAChapter(t *testing.T) {
	turns := []Turn{
		{
			Question: "Where does the mechanism sit?",
			Summary:  "It sits in unequal exchange [1].",
			Sections: []Section{{Title: "Unequal exchange", Blocks: []Block{
				{Text: "Prices are the mechanism [1].", Footnotes: []int{1}},
			}}},
			Sources: []Source{{ChunkID: 11, DocumentID: 7, Title: "River Notes", Quote: "Prices.", N: 1}},
		},
		{
			Question: "And what about finance capital?",
			Summary:  "Finance capital is not the mechanism [1].",
			Sections: []Section{{Title: "Finance capital", Blocks: []Block{
				{Text: "It is a different claim [1].", Footnotes: []int{1}},
			}}},
			Sources: []Source{{ChunkID: 11, DocumentID: 7, Title: "River Notes", Quote: "Prices.", N: 1}},
		},
	}
	combined := Combine(turns)

	var chapters []Section
	for _, section := range combined.Sections {
		if section.Level == 1 {
			chapters = append(chapters, section)
		}
	}
	if len(chapters) != 2 {
		t.Fatalf("chapters = %d, want one per turn: %+v", len(chapters), combined.Sections)
	}
	if chapters[0].Title != "Where does the mechanism sit?" {
		t.Fatalf("first chapter = %q, want the question it answers", chapters[0].Title)
	}
	for _, section := range combined.Sections {
		if section.Level == 0 {
			t.Fatalf("section %q has no level, so it would print beside its chapter", section.Title)
		}
	}

	md := combined.Markdown()
	for _, want := range []string{
		"## Where does the mechanism sit?",
		"### Unequal exchange",
		"## And what about finance capital?",
		"### Finance capital",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("combined markdown is missing %q:\n%s", want, md)
		}
	}
	if strings.Contains(md, "Turn 1") || strings.Contains(md, "Turn 2") {
		t.Fatalf("the document still says \"turn\":\n%s", md)
	}

	page := combined.PrintHTML()
	for _, want := range []string{"<h2", "Where does the mechanism sit?", "<h3", "Unequal exchange"} {
		if !strings.Contains(page, want) {
			t.Fatalf("print page is missing %q", want)
		}
	}

	if len(combined.Sources) != 1 {
		t.Fatalf("sources = %d, want one shared entry for one passage", len(combined.Sources))
	}
}

func TestACombinedReportOpensWithATitleAndItsSummary(t *testing.T) {
	turns := []Turn{
		{Question: "Where does the mechanism sit?", Summary: "In unequal exchange [1].", Sources: []Source{
			{ChunkID: 11, DocumentID: 7, Title: "River Notes", Quote: "Prices.", N: 1},
		}},
		{Question: "And finance capital?", Summary: "It is not the mechanism [1].", Sources: []Source{
			{ChunkID: 11, DocumentID: 7, Title: "River Notes", Quote: "Prices.", N: 1},
		}},
	}
	combined := Combine(turns)
	md := combined.Markdown()

	titleAt := strings.Index(md, "# Compiled report")
	summaryAt := strings.Index(md, "This document collects 2 answers")
	firstChapter := strings.Index(md, "## Where does the mechanism sit?")
	if titleAt < 0 || summaryAt < 0 || firstChapter < 0 {
		t.Fatalf("combined markdown lacks a title, summary or chapter:\n%s", md)
	}
	if titleAt >= summaryAt || summaryAt >= firstChapter {
		t.Fatalf("order is title=%d summary=%d chapter=%d, want title then summary then chapters", titleAt, summaryAt, firstChapter)
	}
	if strings.Contains(md, "turn") {
		t.Fatalf("the document still says \"turn\":\n%s", md)
	}
}

func TestACombinedReportPrintsTheGlossaryBeforeSources(t *testing.T) {
	combined := Combine([]Turn{{
		Question: "How did the term change?",
		Glossary: []GlossaryEntry{{Term: "Swadeshi", Definition: "A boycott of foreign goods."}},
		Sources:  []Source{{ChunkID: 11, DocumentID: 7, Title: "River Notes", Quote: "Prices.", N: 1}},
	}})
	md := combined.Markdown()
	glossaryAt := strings.Index(md, "## Glossary")
	sourcesAt := strings.Index(md, "## Sources")
	summaryAt := strings.Index(md, "This document collects")
	if glossaryAt < 0 || sourcesAt < 0 {
		t.Fatalf("combined markdown lacks a glossary or a source list:\n%s", md)
	}
	if summaryAt >= glossaryAt || glossaryAt >= sourcesAt {
		t.Fatalf("order is summary=%d glossary=%d sources=%d, want summary, glossary, sources", summaryAt, glossaryAt, sourcesAt)
	}
}
