package research

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
)

func TestWriteExpandsParentPassageAndQuote(t *testing.T) {
	passage := "The river rises in spring. A parent-only sentence says the flood follows the thaw."
	fake := &scriptModel{repeat: `{"summary":"The river changes [11].","sections":[{"sub_question_id":"q1","title":"Early","paragraphs":["The flood follows the thaw [11]."],"evidence":[[11]]}],"synthesis":null,"contradictions":[],"open_questions":[]}`, keepAllPrompts: true}
	mem := &reportMem{rows: []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "River Notes", SourceName: "Example Gazette", Quote: "The river rises in spring."},
	}}
	rep, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"}, samplePlan(), 1, WriteDeps{
		Model: fake, Loader: prompts.Loader{}, Store: mem,
		PassageText: func(context.Context, int64) (string, bool) { return passage, true },
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if !promptContains(fake.allPrompts, "A parent-only sentence says the flood follows the thaw.") {
		t.Fatalf("the writer prompt never showed the parent sentence:\n%s", strings.Join(fake.allPrompts, "\n---\n"))
	}
	if len(rep.Sources) != 1 || rep.Sources[0].Quote != passage {
		t.Fatalf("sources %+v, want the citation quote equal to the parent passage the writer read", rep.Sources)
	}
}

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
			"And then it keeps rising [11].",
		},
		Evidence: [][]int64{{11, 11, 12}, {11}, {11}},
	})
	rep, err := assemble(store.ResearchJob{Question: "q", Method: "literature-review"}, plan, draft, sources)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(rep.Sections) != 1 || len(rep.Sections[0].Blocks) != 3 {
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
		t.Fatalf("a distinct marker after a paragraph break was lost: %q", rep.Sections[0].Blocks[1].Text)
	}
	if strings.Contains(rep.Sections[0].Blocks[2].Text, "[1]") {
		t.Fatalf("the repeated marker across a paragraph break survived: %q", rep.Sections[0].Blocks[2].Text)
	}
}
