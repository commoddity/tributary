package research

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/report"
)

func TestAClaimCarryingItsOwnMarkerDoesNotLeakARawChunkID(t *testing.T) {
	draft, err := parseDraft(`{
  "summary": "A finding [11].",
  "sections": [{"sub_question_id":"q1","title":"Early","paragraphs":["It narrowed [11]."],"evidence":[[11]]}],
  "synthesis": null,
  "contradictions": [{
    "claim_a": "The extract calls this a mutual advantage [77] [11]", "evidence_a": [11],
    "claim_b": "The other work calls it coercive [230] [12]", "evidence_b": [12],
    "note": "They disagree."
  }],
  "open_questions": []
}`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	rows := map[int64]report.Source{
		11: {Title: "First Work"},
		12: {Title: "Second Work"},
	}
	rep, err := assemble(store.ResearchJob{ID: uuid.New(), Question: "q", Method: "literature-review"},
		samplePlan(), draft, rows)
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	md := rep.Markdown()
	if strings.Contains(md, "[77]") || strings.Contains(md, "[230]") {
		t.Fatalf("a raw chunk id leaked into the report:\n%s", md)
	}
	if !strings.Contains(md, "mutual advantage [1]") {
		t.Fatalf("the claim lost its real footnote:\n%s", md)
	}
}
