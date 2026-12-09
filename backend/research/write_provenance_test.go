package research

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
)

// TestEvidenceProvenance_namesWhatThePassageIs checks the line the writer reads above each
// passage. The judge is told "a passage whose kind is book is primary text; an article
// discussing that theorist is commentary" and is given those fields. The writer was given
// only source and title, so it could not answer the question the judge scores it on.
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
		want: []string{"Karl Marx", "book", "1887", "Chapter 10: The Working Day"},
	}, {
		name: "a curriculum quoting a primary text still reads as curriculum",
		row: store.EvidenceRow{
			Authors: []string{"A. Writer"}, Kind: "article",
			SectionPath: []string{"Section 2"},
		},
		// The failure this exists for: the body quotes Marx, the title says curriculum, and
		// without the kind the writer cannot tell which voice it is writing in.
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

// TestWrite_marksAPassageClippedByTheWriter checks the writer is told when the text it reads
// is a window, not the whole passage. The judge can see that a passed truncated=true; a
// writer that does not know will treat a partial argument as the author's complete position.
func TestWrite_marksAPassageClippedByTheWriter(t *testing.T) {
	long := strings.Repeat("a passage of real argument. ", 400) // well over evidenceContextChars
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
	if !strings.Contains(m.req.Messages[0].Content, "clipped") {
		t.Fatalf("the writer was not told the passage is clipped:\n%s",
			m.req.Messages[0].Content)
	}
}
