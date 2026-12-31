package research

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
)

func TestEvidenceProvenance_namesWhatThePassageIs(t *testing.T) {
	published := time.Date(1887, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		row  store.EvidenceRow
		want []string
		deny []string
	}{{
		name: "a book names author, kind, year and chapter",
		row: store.EvidenceRow{
			Authors: []string{"Karl Marx"}, Kind: "book", PublishedAt: &published,
			SectionPath: []string{"Chapter 10: The Working Day"},
		},
		want: []string{"Karl Marx", "book", "1887-01-01", "Chapter 10: The Working Day"},
	}, {
		name: "a curriculum quoting a primary text still reads as curriculum",
		row: store.EvidenceRow{
			Authors: []string{"A. Writer"}, Kind: "article",
			SectionPath: []string{"Section 2"},
		},
		want: []string{"A. Writer", "article", "Section 2"},
	}, {
		name: "a row with no section still names what it is",
		row:  store.EvidenceRow{Authors: []string{"Rosa Luxemburg"}, Kind: "book"},
		want: []string{"Rosa Luxemburg", "book"},
	}, {
		name: "no fields at all produces no line, not a blank separator",
		row:  store.EvidenceRow{},
		want: nil,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evidenceProvenance(tt.row)
			if len(tt.want) == 0 {
				if got != "" {
					t.Fatalf("got %q, want an empty line", got)
				}
				return
			}
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("provenance %q does not name %q", got, w)
				}
			}
			if strings.HasPrefix(got, " · ") || strings.HasSuffix(got, " · ") {
				t.Errorf("provenance %q has a dangling separator", got)
			}
		})
	}
}

func TestWriterPrompt_namesTheReproducedWork(t *testing.T) {
	long := "The reproduced passage text."
	m := &requestModel{text: `{"summary":"s","sections":[],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	if _, err := Write(context.Background(), store.ResearchJob{
		ID: uuidMust(t), Question: "q", Method: "literature-review",
	}, samplePlan(), 1, WriteDeps{
		Model: m, Loader: prompts.Loader{}, Store: &reportMem{rows: []store.EvidenceRow{{
			ChunkID: 12, Title: "Curriculum", SourceName: "A Source", Kind: "book",
			Authors: []string{"An Editor"}, Quote: long,
			SectionPath: []string{"Stage 2"}, ReproducedWork: "The State and Revolution",
			ReproducedAuthors: []string{"V. I. Lenin"},
		}}},
		PassageText: func(context.Context, int64) (string, bool) { return long, true },
	}); err != nil {
		t.Fatal(err)
	}
	content := m.req.Messages[0].Content
	if !strings.Contains(content, "The State and Revolution") || !strings.Contains(content, "V. I. Lenin") {
		t.Fatalf("the writer prompt does not name the reproduced work:\n%s", content)
	}
}

func TestWrite_keepsAnExpandedPassageWholeForTheWriter(t *testing.T) {
	long := strings.Repeat("a passage of real argument. ", 400)
	m := &requestModel{text: `{"summary":"s","sections":[],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	if _, err := Write(context.Background(), store.ResearchJob{
		ID: uuidMust(t), Question: "q", Method: "literature-review",
	}, samplePlan(), 1, WriteDeps{
		Model: m, Loader: prompts.Loader{}, Store: &reportMem{rows: []store.EvidenceRow{{
			ChunkID: 11, Title: "A Work", SourceName: "A Source", Kind: "book",
			Authors: []string{"An Author"}, Quote: long,
		}}},
		PassageText: func(context.Context, int64) (string, bool) { return long, true },
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m.req.Messages[0].Content, long) {
		t.Fatalf("the writer did not receive the full expanded passage")
	}
	if strings.Contains(m.req.Messages[0].Content, "(clipped)") {
		t.Fatalf("the writer's passage is still marked clipped")
	}
}

func TestSourcesOf_buildsClaimFromEvidenceNote(t *testing.T) {
	got := sourcesOf([]store.EvidenceRow{{ChunkID: 4, DocumentID: 2, Title: "Work", Quote: "q", Note: "The claim it supports"}})
	if got[4].Claim != "The claim it supports" {
		t.Fatalf("claim %q", got[4].Claim)
	}
}
