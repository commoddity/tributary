package research

import (
	"testing"
	"unicode/utf8"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/reading"
)

func TestAssembleSplitsClaimScopedSpans(t *testing.T) {
	text := "The river rises in spring. The river falls in autumn."
	start, end := 1000, 1000+utf8.RuneCountInString(text)
	rows := []store.EvidenceRow{{
		ChunkID: 11, DocumentID: 2, Title: "River Notes", SourceName: "Example Gazette",
		Quote: text, Locator: reading.Locator{DocumentID: 2, SectionPath: []string{"Chapter 1"}, StartChar: &start, EndChar: &end},
	}}
	sources := sourcesOf(rows)
	draft := writeDraft{Summary: `The river rises in spring [11:"The river rises in spring."]. The river falls in autumn [11:"The river falls in autumn."].`}
	draft.Sections = append(draft.Sections, draftSection{
		SubQuestionID: "q1", Title: "River",
		Paragraphs: []string{
			"Spring again [11:\"The river rises in spring.\"]. A whole passage claim [11]. An unmatched quote [11:\"not in the text\"].",
		},
	})
	draft.Synthesis.Paragraphs = []string{"The river rises in spring [11:\"The river rises in spring.\"]."}

	rep, err := assemble(store.ResearchJob{Question: "q", Method: "literature-review"}, samplePlan(), draft, sources)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(rep.Sources) != 3 {
		t.Fatalf("sources = %d, want 3: %+v", len(rep.Sources), rep.Sources)
	}
	firstRise := utf8.RuneCountInString("The river rises in spring.")
	secondStart := utf8.RuneCountInString("The river rises in spring. ")

	span1 := rep.Sources[0]
	if span1.Quote != "The river rises in spring." {
		t.Fatalf("span1 quote = %q", span1.Quote)
	}
	if span1.Locator.StartChar == nil || *span1.Locator.StartChar != start || *span1.Locator.EndChar != start+firstRise {
		t.Fatalf("span1 locator = %v..%v", span1.Locator.StartChar, span1.Locator.EndChar)
	}
	if span1.Claim != "The river rises in spring" {
		t.Fatalf("span1 claim = %q", span1.Claim)
	}

	span2 := rep.Sources[1]
	if span2.Quote != "The river falls in autumn." {
		t.Fatalf("span2 quote = %q", span2.Quote)
	}
	secondEnd := secondStart + utf8.RuneCountInString(span2.Quote)
	if span2.Locator.StartChar == nil || *span2.Locator.StartChar != start+secondStart || *span2.Locator.EndChar != start+secondEnd {
		t.Fatalf("span2 locator = %v..%v want %d..%d", span2.Locator.StartChar, span2.Locator.EndChar, start+secondStart, start+secondEnd)
	}

	plain := rep.Sources[2]
	if plain.Quote != text {
		t.Fatalf("plain quote = %q, want whole chunk", plain.Quote)
	}
	if plain.Locator.StartChar == nil || *plain.Locator.StartChar != start || *plain.Locator.EndChar != end {
		t.Fatalf("plain locator = %v..%v", plain.Locator.StartChar, plain.Locator.EndChar)
	}

	blockText := rep.Sections[0].Blocks[0].Text
	if blockText != "Spring again [1]. A whole passage claim [3]. An unmatched quote." {
		t.Fatalf("block text = %q", blockText)
	}
	if got := rep.Synthesis[0].Text; got != "The river rises in spring [1]." {
		t.Fatalf("synthesis = %q, want the duplicate span to reuse [1]", got)
	}
}

func TestParseCitationMarkerReadsEscapedQuote(t *testing.T) {
	ref, ok := parseCitationMarker(`[12:"the \"quoted\" phrase"]`)
	if !ok {
		t.Fatal("escaped marker did not parse")
	}
	if ref.id != 12 || ref.quote != `the "quoted" phrase` {
		t.Fatalf("ref = %+v", ref)
	}
}

func TestAssemblePlainChunkAndSpanStayDistinct(t *testing.T) {
	rows := []store.EvidenceRow{{ChunkID: 7, Title: "A Work", Quote: "One sentence. Two sentence."}}
	draft := writeDraft{Summary: `Plain [7] and quoted [7:"One sentence."].`}
	rep, err := assemble(store.ResearchJob{Question: "q", Method: "literature-review"}, samplePlan(), draft, sourcesOf(rows))
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(rep.Sources) != 2 {
		t.Fatalf("sources = %d, want plain and span separate", len(rep.Sources))
	}
	if rep.Sources[0].Quote != "One sentence. Two sentence." || rep.Sources[1].Quote != "One sentence." {
		t.Fatalf("sources = %+v", rep.Sources)
	}
}
