package research

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/report"
)

// TestAssemble_rewritesIdsInOpenQuestions is a regression for reports shipping raw evidence ids
// to readers.
//
// The prose was renumbered to footnote numbers and the open questions were copied verbatim, so a
// reader was shown "which chapter contains the passage in [3944]" — a chunk id that resolves to
// nothing they can see. A measurement caught it because the judge read those ids as citations
// pointing at no supplied passage and failed citation precision on every report with an open
// question.
func TestAssemble_rewritesIdsInOpenQuestions(t *testing.T) {
	draft := writeDraft{
		Summary: "A claim [500].",
		OpenQuestions: []string{
			"Which chapter contains the passage in [500], and what does [501] argue?",
			"A question with no marker at all.",
		},
	}
	draft.Sections = append(draft.Sections, struct {
		SubQuestionID string    `json:"sub_question_id"`
		Title         string    `json:"title"`
		Paragraphs    []string  `json:"paragraphs"`
		Evidence      [][]int64 `json:"evidence"`
	}{SubQuestionID: "sq1", Title: "A section", Paragraphs: []string{"Another claim [501]."}})

	rows := map[int64]report.Source{
		500: {ChunkID: 500, Title: "A Work"},
		501: {ChunkID: 501, Title: "Another Work"},
	}
	rep, err := assemble(store.ResearchJob{ID: uuid.New()}, Plan{}, draft, rows)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(rep.OpenQuestions) != 2 {
		t.Fatalf("got %d open questions, want 2: %+v", len(rep.OpenQuestions), rep.OpenQuestions)
	}
	for _, q := range rep.OpenQuestions {
		if strings.Contains(q, "[500]") || strings.Contains(q, "[501]") {
			t.Fatalf("a raw chunk id survived into an open question: %q", q)
		}
	}
	// The first question's markers must become the same dense numbers the prose uses.
	if !strings.Contains(rep.OpenQuestions[0], "[1]") {
		t.Fatalf("the marker was not rewritten to a footnote number: %q", rep.OpenQuestions[0])
	}
	// A question with no marker is kept as written.
	if !strings.Contains(rep.OpenQuestions[1], "no marker at all") {
		t.Fatalf("an unmarked question was dropped: %q", rep.OpenQuestions[1])
	}
}

// TestAssemble_dropsAQuestionWhoseOnlyContentWasAnUnknownId keeps a question that resolves to
// nothing from becoming an empty bullet.
func TestAssemble_dropsAQuestionWhoseOnlyContentWasAnUnknownId(t *testing.T) {
	draft := writeDraft{
		Summary:       "A claim [500].",
		OpenQuestions: []string{"[999]", "A real question."},
	}
	rows := map[int64]report.Source{500: {ChunkID: 500, Title: "A Work"}}
	rep, err := assemble(store.ResearchJob{ID: uuid.New()}, Plan{}, draft, rows)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(rep.OpenQuestions) != 1 || rep.OpenQuestions[0] != "A real question." {
		t.Fatalf("open questions are %+v, want only the real one", rep.OpenQuestions)
	}
}
