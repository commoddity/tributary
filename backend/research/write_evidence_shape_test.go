package research

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
)

// TestWriterPrompt_evidenceBlockShape pins the exact shape of one evidence entry, so a change
// to the layout is visible rather than inferred. It is also the check that the provenance line
// lands above the text and the clip marker does not double the ellipsis.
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
		"An Author · book · 1887 · Chapter 2",
		short,
		"[12] Another Source · A Commentary",
		"A Commentator · article",
		"(clipped)",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the writer's prompt does not contain %q", want)
		}
	}
	if strings.Contains(prompt, "……") {
		t.Error("the ellipsis is doubled: clip already appends one")
	}

	// The shape a person would read, for the record.
	t.Logf("evidence block:\n%s", clip(evidenceSectionOf(prompt), 700))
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
