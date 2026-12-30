package research

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
)

func TestAssembleDoesNotRepeatAMarkerOnConsecutiveSentences(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "The river rises."},
		{ChunkID: 12, Title: "Other Notes", SourceName: "Example Gazette", Quote: "The river falls."},
	}
	sources := sourcesOf(rows)
	plan := samplePlan()
	draft := writeDraft{Summary: "It narrowed [11]."}
	draft.Sections = append(draft.Sections, draftSection{
		SubQuestionID: "q1", Title: "Early use",
		Paragraphs: []string{
			"The river rises in spring [11]. The river falls in autumn [11]. A second passage says so too [12].",
			"Then it rises again [11].",
		},
		Evidence: [][]int64{{11, 11, 12}, {11}},
	})
	rep, err := assemble(store.ResearchJob{Question: "q", Method: "literature-review"}, plan, draft, sources)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(rep.Sections) != 1 || len(rep.Sections[0].Blocks) != 2 {
		t.Fatalf("blocks %+v", rep.Sections)
	}
	first := rep.Sections[0].Blocks[0].Text
	if strings.Contains(first, "autumn [1]") {
		t.Fatalf("the repeated marker survived on the next sentence: %q", first)
	}
	if !strings.Contains(first, "spring [1]") || !strings.Contains(first, "too [2]") {
		t.Fatalf("distinct markers were lost: %q", first)
	}
	if !strings.Contains(rep.Sections[0].Blocks[1].Text, "again [1]") {
		t.Fatalf("a new paragraph must start a fresh marker run: %q", rep.Sections[0].Blocks[1].Text)
	}
}
