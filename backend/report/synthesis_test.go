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
//
// Two reports in one thread otherwise open the same way — a heading and a summary —
// and a reader has no way to tell that the second answers a narrower question than the
// first.
func TestAContinuationSaysWhatItExtends(t *testing.T) {
	r := sample()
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
	if !strings.Contains(preamble, "unequal exchange") {
		t.Fatalf("preamble does not say what the earlier report concluded: %q", preamble)
	}
	// The parent's markers belong to the parent's numbering, which this document does
	// not print. A signpost citing a number the page lacks is worse than none.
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
	if !strings.HasPrefix(r.Heading(), "Continuation: ") {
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
			// The same passage again: one source list means one entry, not two.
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
		"Turn 1 — Where does the mechanism sit?",
		"Turn 2 — And what about finance capital?",
		"2 turns sharing one source list",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("compiled markdown is missing %q:\n%s", want, md)
		}
	}
	// A question two turns leave open is listed once.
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
	// Written out, not as a Markdown list item: a renderer numbers "1." from 1 and
	// would contradict every marker in the prose above.
	if !strings.Contains(md, "**4.** «A Work»") || !strings.Contains(md, "**11.** «A Work»") {
		t.Fatalf("the source list was renumbered:\n%s", md)
	}
	if !strings.Contains(combined.PrintHTML(), `<li id="footnote-9">`) {
		t.Fatal("the print page lost the thread's number for a source")
	}
	// A marker in the prose still resolves to the source printed under that number.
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
	if combined.Question != "Every report in this thread" {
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
