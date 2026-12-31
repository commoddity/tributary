package research

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
)

func TestWriterPrompt_evidenceBlockShape(t *testing.T) {
	published := time.Date(1887, 1, 1, 0, 0, 0, 0, time.UTC)
	short := "The passage's own argument, in full."
	long := strings.Repeat("a long argument. ", 300)

	m := &requestModel{text: `{"summary":"s","sections":[],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	if _, err := Write(context.Background(), store.ResearchJob{
		ID: uuidMust(t), Question: "q", Method: "literature-review",
	}, samplePlan(), 1, WriteDeps{
		Model: m, Loader: prompts.Loader{}, Store: &reportMem{rows: []store.EvidenceRow{
			{ChunkID: 11, Title: "A Work", SourceName: "A Source", Kind: "book",
				Authors: []string{"An Author"}, PublishedAt: &published,
				SectionPath: []string{"Chapter 2"}, Quote: short},
			{ChunkID: 12, Title: "A Commentary", SourceName: "Another Source", Kind: "article",
				Authors: []string{"A Commentator"}, Quote: long},
		}},
		PassageText: func(_ context.Context, chunkID int64) (string, bool) {
			if chunkID == 11 {
				return short, true
			}
			return long, true
		},
	}); err != nil {
		t.Fatal(err)
	}

	prompt := m.req.Messages[0].Content
	for _, want := range []string{
		"[11] A Source · A Work",
		"An Author · book · 1887-01-01 · Chapter 2",
		short,
		"[12] Another Source · A Commentary",
		"A Commentator · article",
		long,
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the writer's prompt does not contain %q", want)
		}
	}
	if strings.Contains(prompt, "(clipped)") {
		t.Error("the writer's prompt still carries the old clip marker")
	}
	if strings.Contains(prompt, "……") {
		t.Error("the ellipsis is doubled: clip already appends one")
	}

	t.Logf("evidence block:\n%s", clip(evidenceSectionOf(prompt), 700))
}

func TestWriterPrompt_marksSameDocumentNeighbours(t *testing.T) {
	m := &requestModel{text: `{"summary":"s","sections":[],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	if _, err := Write(context.Background(), store.ResearchJob{
		ID: uuidMust(t), Question: "q", Method: "literature-review",
	}, samplePlan(), 1, WriteDeps{
		Model: m, Loader: prompts.Loader{}, Store: &reportMem{rows: []store.EvidenceRow{
			{ChunkID: 11, DocumentID: 7, Title: "A Work", SourceName: "A Source", Quote: "First passage."},
			{ChunkID: 12, DocumentID: 7, Title: "A Work", SourceName: "A Source", Quote: "Second passage."},
			{ChunkID: 13, DocumentID: 8, Title: "Other", SourceName: "A Source", Quote: "Elsewhere."},
			{ChunkID: 14, DocumentID: 7, Title: "A Work", SourceName: "A Source", Quote: "Third passage."},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	prompt := m.req.Messages[0].Content
	if !strings.Contains(prompt, "Same document as [11], a different passage: cite this id only for what this passage says.\nSecond passage.") {
		t.Errorf("the writer is not told that [12] is a sibling passage of [11]:\n%s", evidenceSectionOf(prompt))
	}
	if !strings.Contains(prompt, "Same document as [11], a different passage: cite this id only for what this passage says.\nThird passage.") {
		t.Errorf("every later passage of the same document is not marked as a sibling:\n%s", evidenceSectionOf(prompt))
	}
	if strings.Contains(prompt, "Same document as [13]") || strings.Contains(prompt, "Same document as [11], a different passage: cite this id only for what this passage says.\nElsewhere.") {
		t.Errorf("the label leaked onto another document:\n%s", evidenceSectionOf(prompt))
	}
	if got := strings.Count(evidenceSectionOf(prompt), "Same document as"); got != 2 {
		t.Errorf("sibling hints = %d, want 2 (one for [12], one for [14]):\n%s", got, evidenceSectionOf(prompt))
	}
}

// evidenceSectionOf returns everything from the evidence heading, so a failing test prints
// the part that matters rather than the whole instruction preamble.
func evidenceSectionOf(prompt string) string {
	const marker = "Evidence (cite the id):"
	if i := strings.Index(prompt, marker); i >= 0 {
		return prompt[i:]
	}
	return prompt
}
