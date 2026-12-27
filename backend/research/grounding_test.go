package research

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

func TestGroundingFindingsFlagsUncitedAndUngroundedProse(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "A Work", SourceName: "A Source", Quote: "The Act of 1934 raised the rate to 12.5%."},
		{ChunkID: 12, DocumentID: 2, Title: "B Work", SourceName: "B Source", Quote: "A second passage."},
	}
	d := WriteDeps{PassageText: func(_ context.Context, id int64) (string, bool) {
		for _, row := range rows {
			if row.ChunkID == id {
				return row.Quote, true
			}
		}
		return "", false
	}}
	rep := report.Report{
		Summary: "The Act of 1945 raised the rate [1].",
		Sources: []report.Source{
			{ChunkID: 11, N: 1},
			{ChunkID: 12, N: 2},
		},
		Sections: []report.Section{{
			ID: "q1", Title: "Argument",
			Blocks: []report.Block{
				{Text: "The Act of 1934 raised the rate to 12.5% [1]."},
				{Text: "An uncited factual sentence sits here."},
				{Text: "It said the rule \"banned all imports across the colonies and every port\" [1]."},
			},
		}},
	}
	got := strings.Join(groundingFindings(context.Background(), rep, d, rows), "\n")
	if !strings.Contains(got, "1945") {
		t.Errorf("missing year was not flagged:\n%s", got)
	}
	if !strings.Contains(got, "uncited factual sentence") && !strings.Contains(got, "no citation marker") {
		t.Errorf("uncited sentence was not flagged:\n%s", got)
	}
	if !strings.Contains(got, "banned all imports") {
		t.Errorf("fabricated quote was not flagged:\n%s", got)
	}
}

func TestGroundingFindingsPassesGroundedExemptProse(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "A Work", SourceName: "A Source", Quote: "The Act of 1934 raised the rate to 12.5%."},
	}
	d := WriteDeps{PassageText: func(context.Context, int64) (string, bool) { return rows[0].Quote, true }}
	rep := report.Report{
		Summary: "Why did the rate rise?",
		Sources: []report.Source{{ChunkID: 11, N: 1}},
		Sections: []report.Section{{
			ID: "q1", Title: "Argument",
			Blocks: []report.Block{
				{Text: "The Act of 1934 raised the rate to 12.5% [1]. Read together, these suggest a shift."},
				{Text: "The sources do not settle whether the rate rose."},
			},
		}},
	}
	if got := groundingFindings(context.Background(), rep, d, rows); len(got) != 0 {
		t.Fatalf("grounded prose was flagged: %+v", got)
	}
}

func TestAssembleDropsContradictionWithVagueNoteOrSameEvidence(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "A Work", Quote: "It rose."},
		{ChunkID: 12, DocumentID: 2, Title: "B Work", Quote: "It fell."},
	}
	plan := samplePlan()
	draft := writeDraft{Summary: "It narrowed [11]."}
	type contradiction = struct {
		ClaimA    string  `json:"claim_a"`
		EvidenceA []int64 `json:"evidence_a"`
		ClaimB    string  `json:"claim_b"`
		EvidenceB []int64 `json:"evidence_b"`
		Note      string  `json:"note"`
	}
	draft.Contradictions = append(draft.Contradictions,
		contradiction{ClaimA: "It rose.", EvidenceA: []int64{11}, ClaimB: "It fell.", EvidenceB: []int64{12}, Note: "The passages disagree."},
		contradiction{ClaimA: "It rose.", EvidenceA: []int64{11}, ClaimB: "It fell.", EvidenceB: []int64{11}, Note: "Smith and Jones disagree."},
		contradiction{ClaimA: "It rose.", EvidenceA: []int64{11}, ClaimB: "It fell.", EvidenceB: []int64{12}, Note: "Smith and Jones disagree."},
	)
	rep, err := assemble(store.ResearchJob{Question: "q", Method: "literature-review"}, plan, draft, sourcesOf(rows))
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(rep.Contradictions) != 1 {
		t.Fatalf("contradictions = %+v, want only the genuine one", rep.Contradictions)
	}
	if rep.Contradictions[0].Note != "Smith and Jones disagree." {
		t.Fatalf("kept the wrong contradiction: %+v", rep.Contradictions[0])
	}
}

func TestAssembleDropsAContradictionSideThatOnlyReportsAnotherView(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "A Work", Authors: []string{"A. Writer"}, Quote: "The river rose."},
		{ChunkID: 12, DocumentID: 2, Title: "B Work", Authors: []string{"B. Commentator"}, Quote: "B. Commentator reports C. Author's view that the river fell."},
	}
	draft := writeDraft{Summary: "It narrowed [11]."}
	draft.Contradictions = append(draft.Contradictions,
		draftContradiction{
			ClaimA: "The river rose.", EvidenceA: []int64{11},
			ClaimB: "B. Commentator reports C. Author's view that the river fell.", EvidenceB: []int64{12},
			Note: "A. Writer and B. Commentator disagree.",
		},
		draftContradiction{
			ClaimA: "The river rose.", EvidenceA: []int64{11},
			ClaimB: "The river fell.", EvidenceB: []int64{12},
			Note: "A. Writer and B. Commentator disagree.",
		},
	)
	rep, err := assemble(store.ResearchJob{Question: "q", Method: "literature-review"}, samplePlan(), draft, sourcesOf(rows))
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(rep.Contradictions) != 1 {
		t.Fatalf("contradictions = %+v, want only the asserted pair", rep.Contradictions)
	}
	if rep.Contradictions[0].ClaimB != "The river fell." {
		t.Fatalf("kept the reported-speech side: %+v", rep.Contradictions[0])
	}
}

func TestWriteRepairsUngroundedSpecific(t *testing.T) {
	bad := `{"summary":"s","sections":[{"sub_question_id":"q1","title":"Argument","paragraphs":["The Act of 1945 raised the rate [11]."],"evidence":[[11]]}],"synthesis":{"paragraphs":[],"evidence":[]},"contradictions":[],"open_questions":[]}`
	good := `{"summary":"s","sections":[{"sub_question_id":"q1","title":"Argument","paragraphs":["The Act of 1934 raised the rate [11]."],"evidence":[[11]]}],"synthesis":{"paragraphs":[],"evidence":[]},"contradictions":[],"open_questions":[]}`
	model := &scriptModel{texts: []string{bad, good}}
	mem := &reportMem{rows: []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "A Work", SourceName: "A Source", Quote: "The Act of 1934 raised the rate."},
	}}
	rep, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"}, samplePlan(), 1, WriteDeps{
		Model: model, Loader: prompts.Loader{}, Store: mem,
		PassageText: func(context.Context, int64) (string, bool) { return "The Act of 1934 raised the rate.", true },
	})
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if model.calls < 2 {
		t.Fatalf("calls = %d, want a repair retry for the ungrounded year", model.calls)
	}
	if !strings.Contains(model.last, "1945") {
		t.Errorf("the repair prompt did not name the ungrounded figure:\n%s", model.last)
	}
	if got := rep.Sections[0].Blocks[0].Text; got != "The Act of 1934 raised the rate [1]." {
		t.Errorf("repaired block = %q", got)
	}
}

func TestWriteDoesNotDropTheReportWhenGroundingRepairFails(t *testing.T) {
	bad := `{"summary":"s","sections":[{"sub_question_id":"q1","title":"Argument","paragraphs":["The Act of 1945 raised the rate [11]."],"evidence":[[11]]}],"synthesis":{"paragraphs":[],"evidence":[]},"contradictions":[],"open_questions":[]}`
	model := &scriptModel{repeat: bad}
	mem := &reportMem{rows: []store.EvidenceRow{
		{ChunkID: 11, DocumentID: 1, Title: "A Work", SourceName: "A Source", Quote: "The Act of 1934 raised the rate."},
	}}
	rep, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"}, samplePlan(), 1, WriteDeps{
		Model: model, Loader: prompts.Loader{}, Store: mem,
		PassageText: func(context.Context, int64) (string, bool) { return "The Act of 1934 raised the rate.", true },
	})
	if err != nil {
		t.Fatalf("Write failed because a grounding repair could not fix the draft: %v", err)
	}
	if len(rep.Sections) != 1 {
		t.Fatalf("the report was dropped: %+v", rep)
	}
}
