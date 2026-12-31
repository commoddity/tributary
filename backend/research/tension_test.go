package research

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

func TestAFixableTensionBecomesARewriteNote(t *testing.T) {
	reply := `{"unsupported":[],"gaps":[],"tensions":["Two passages disagree about the cause of the split and the draft reports only one side."]}`
	svc, _ := reviewStepService(t, reply)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Writing {
		t.Fatalf("next = %v, want writing: a fixable tension is a drafting defect", step.Next)
	}
	if len(svc.nextDraftNotes) == 0 || !strings.Contains(strings.Join(svc.nextDraftNotes, " "), "disagree about the cause") {
		t.Fatalf("notes = %v, want the tension carried to the writer", svc.nextDraftNotes)
	}
	if len(svc.nextGaps) != 0 {
		t.Fatalf("gaps = %v, want none: a fixable tension is not a search question", svc.nextGaps)
	}
}

func TestATensionNeedingNewEvidenceBecomesAGapWhenGapRoundsAllow(t *testing.T) {
	reply := `{"unsupported":[],"gaps":[],"tensions":[{"claim":"later stage supplants the mechanism","needs_evidence":true,"chunk_ids":[7,9]}]}`
	svc, _ := reviewStepService(t, reply)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0, ReviewRounds: 0}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Harvesting {
		t.Fatalf("next = %v, want harvesting: a tension needing new evidence is a search question when rounds allow", step.Next)
	}
	if len(svc.nextGaps) != 1 || !strings.Contains(strings.Join(svc.nextGaps, " "), "later stage supplants") {
		t.Fatalf("gaps = %v, want the tension queued for harvest", svc.nextGaps)
	}
}

func TestEmptyTensionsChangesNothing(t *testing.T) {
	reply := `{"unsupported":[],"gaps":[],"tensions":[]}`
	svc, _ := reviewStepService(t, reply)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Done {
		t.Fatalf("next = %v, want done: empty tensions must not change routing", step.Next)
	}
}

func TestTheReviewVerdictRecordsTensions(t *testing.T) {
	sink, trace := newTraceSink()
	svc, _ := reviewStepService(t, `{"unsupported":[],"gaps":[],"tensions":["A tension the draft missed."]}`)
	svc.Trace = trace
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0}

	if _, err := svc.reviewStep(context.Background(), job); err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	record, ok := sink.first("review_verdict")
	if !ok {
		t.Fatalf("trace = %v, want review_verdict", sink.kinds())
	}
	payload := tracePayloadOf(t, record)
	tensions, _ := payload["tensions"].([]any)
	if len(tensions) != 1 {
		t.Fatalf("payload tensions = %v, want the reviewer's tension", payload["tensions"])
	}
}

func TestAReportedSpeechPairNamedUnsupportedCausesARewriteThatDropsIt(t *testing.T) {
	reply := `{"unsupported":["the stored contradiction pairs a commentary that only reports another author's view; drop it"],"gaps":[]}`
	svc, _ := reviewStepService(t, reply)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Writing {
		t.Fatalf("next = %v, want writing: a reported-speech pair is a drafting defect", step.Next)
	}
	if !strings.Contains(strings.Join(svc.nextDraftNotes, " "), "only reports another author's view") {
		t.Fatalf("notes = %v, want the reject reason carried to the writer", svc.nextDraftNotes)
	}
}

func TestASameWorkIntraPassageTensionNeverBecomesAContradiction(t *testing.T) {
	c := newCiter(map[int64]report.Source{
		1: {ChunkID: 1, Title: "A Work", Authors: []string{"An Author"}, Quote: "The view holds X, though others object that Y."},
		2: {ChunkID: 2, Title: "A Work", Authors: []string{"An Author"}, Quote: "Elsewhere the same work says X."},
	})
	_, ok := buildContradiction(c, draftContradiction{
		ClaimA: "X", ClaimB: "Y", EvidenceA: []int64{1}, EvidenceB: []int64{2}, Note: "Same work.",
	})
	if ok {
		t.Fatal("a same-work intra-passage tension became a stored contradiction")
	}
}

func TestReviewerPromptRequestsTheTensionPass(t *testing.T) {
	text, err := prompts.Loader{}.Text(reviewPromptFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"tensions", "only reports another author's view", "can both be true", "date mismatch"} {
		if !strings.Contains(text, want) {
			t.Fatalf("review prompt missing %q", want)
		}
	}
}

func TestTheWriterIsToldHowToHandleATensionNote(t *testing.T) {
	text, err := prompts.Loader{}.Text(writePromptFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"tension", "must not invent a contradiction"} {
		if !strings.Contains(text, want) {
			t.Fatalf("write prompt missing %q", want)
		}
	}
}
