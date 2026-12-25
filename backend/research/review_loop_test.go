package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

func reviewStepService(t *testing.T, reply string) (*Service, *fakeTurns) {
	t.Helper()
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{
		Conversations: writer,
		ReviewCaps:    &ReviewCaps{GapRounds: 2, RewriteRounds: 3},
		Writer: WriteDeps{
			Model:  &reviewModel{reply: reply},
			Loader: prompts.Loader{},
			Store:  &reviewStore{rep: report.Report{Question: "Q"}},
		},
	}
	return svc, writer
}

func TestOnlyAnEvidenceGapSendsTheJobBackToSearch(t *testing.T) {
	svc, _ := reviewStepService(t, `{"unsupported":[],"gaps":["no evidence covers the 1975 coup"]}`)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Harvesting {
		t.Fatalf("next = %v, want harvesting: the reviewer named something a search could find", step.Next)
	}
	if len(svc.nextGaps) != 1 || len(svc.nextDraftNotes) != 0 {
		t.Fatalf("gaps = %v notes = %v, want the gap queued for search only", svc.nextGaps, svc.nextDraftNotes)
	}
}

func TestAGapRoundStillCarriesUnsupportedClaimsToTheNextWriter(t *testing.T) {
	svc, _ := reviewStepService(t,
		`{"unsupported":["the report pairs a 2014 report with claims about conduct after the 2014 agreement"],"gaps":["no evidence covers the 1975 coup"]}`)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Harvesting {
		t.Fatalf("next = %v, want harvesting: the reviewer named a gap", step.Next)
	}
	if len(svc.nextDraftNotes) != 1 || !strings.Contains(svc.nextDraftNotes[0], "conduct after the 2014 agreement") {
		t.Fatalf("notes = %v, want the unsupported claim carried into the next write after the gap round", svc.nextDraftNotes)
	}
}

func TestADraftingFindingRewritesWithoutSearching(t *testing.T) {
	svc, writer := reviewStepService(t,
		`{"unsupported":["the report claims a 1975 coup no passage states"],"gaps":[]}`)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Writing {
		t.Fatalf("next = %v, want writing: a search cannot make a citation support a sentence it does not support", step.Next)
	}
	if step.Reason != reasonReviewRewrite {
		t.Fatalf("reason = %q, want %q", step.Reason, reasonReviewRewrite)
	}
	if len(svc.nextGaps) != 0 {
		t.Fatalf("gaps = %v, want none: nothing here is findable by searching", svc.nextGaps)
	}
	if len(svc.nextDraftNotes) != 1 || !strings.Contains(svc.nextDraftNotes[0], "1975 coup") {
		t.Fatalf("notes = %v, want the claim carried to the writer", svc.nextDraftNotes)
	}
	if len(writer.turns) != 0 {
		t.Fatalf("turns = %+v, want no persisted rewrite writeup", writer.turns)
	}
}

func TestAnUnsupportedClaimGetsTheLastReviewRound(t *testing.T) {
	svc, writer := reviewStepService(t,
		`{"unsupported":["the report claims a 1962 date no passage states"],"gaps":["no evidence covers the 1975 coup"]}`)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0, SpendUSD: 0.1, ReviewRounds: 2}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Writing {
		t.Fatalf("next = %v, want writing: the final round corrects the unsupported claim instead of shipping it", step.Next)
	}
	if step.Reason != reasonReviewRewrite {
		t.Fatalf("reason = %q, want %q", step.Reason, reasonReviewRewrite)
	}
	if len(svc.nextDraftNotes) != 1 || !strings.Contains(svc.nextDraftNotes[0], "1962 date") {
		t.Fatalf("notes = %v, want the unsupported claim carried to the writer", svc.nextDraftNotes)
	}
	if len(writer.turns) != 0 {
		t.Fatalf("turns = %+v, want no persisted rewrite writeup", writer.turns)
	}
}

func TestPriorDraftNotesReachEveryLaterWrite(t *testing.T) {
	svc, _ := reviewStepService(t, `{"unsupported":["the report claims a 1962 date no passage states"],"gaps":[]}`)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0, ReviewRounds: 0}
	if _, err := svc.reviewStep(context.Background(), job); err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if len(svc.nextDraftNotes) != 1 {
		t.Fatalf("notes = %v, want the first round's note", svc.nextDraftNotes)
	}
	mdl := &capturingModel{reply: `{"summary":"s","sections":[],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	svc.Writer.Model = mdl
	svc.Writer.Store = &oneRowStore{reviewStore{rep: report.Report{Question: "Q"}}}
	plan, err := json.Marshal(Plan{SubQuestions: []SubQuestion{{ID: "sq1", Text: "q"}}})
	if err != nil {
		t.Fatal(err)
	}
	job.Plan = plan
	if _, err := svc.writeStep(context.Background(), job); err != nil {
		t.Fatalf("writeStep: %v", err)
	}
	if !strings.Contains(mdl.prompt, "1962 date") {
		t.Fatal("the earlier review note was not carried into the later write")
	}
}

func TestAnUnsupportedClaimAfterAGapRoundRewrites(t *testing.T) {
	svc, writer := reviewStepService(t,
		`{"unsupported":["the report claims a 1962 date no passage states"],"gaps":[]}`)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0, SpendUSD: 0.1, ReviewRounds: 1}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Writing {
		t.Fatalf("next = %v, want writing: a gap round already used the harvest edge, so the unsupported claim gets the writer", step.Next)
	}
	if step.Reason != reasonReviewRewrite {
		t.Fatalf("reason = %q, want %q", step.Reason, reasonReviewRewrite)
	}
	if len(svc.nextDraftNotes) != 1 || !strings.Contains(svc.nextDraftNotes[0], "1962 date") {
		t.Fatalf("notes = %v, want the unsupported claim carried to the writer", svc.nextDraftNotes)
	}
	if len(writer.turns) != 0 {
		t.Fatalf("turns = %+v, want no persisted rewrite writeup", writer.turns)
	}
}

func TestAnUnsupportedClaimStillWrittenAtTheRoundCap(t *testing.T) {
	svc, _ := reviewStepService(t,
		`{"unsupported":["the report still claims a 1962 date"],"gaps":[]}`)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0, SpendUSD: 0.1, ReviewRounds: 3}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Done {
		t.Fatalf("next = %v, want done: no review round remains for another rewrite", step.Next)
	}
	if step.Reason != reasonReviewGapsUnresolved {
		t.Fatalf("reason = %q, want the unresolved marker", step.Reason)
	}
}

func TestADraftingFindingRewritesUntilTheRewriteCap(t *testing.T) {
	svc, _ := reviewStepService(t,
		`{"unsupported":["the report still claims a 1975 coup"],"gaps":[]}`)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0, ReviewRounds: 1}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Writing {
		t.Fatalf("next = %v, want writing: a drafting finding rewrites until the rewrite round cap", step.Next)
	}
	if step.Reason != reasonReviewRewrite {
		t.Fatalf("reason = %q, want %q", step.Reason, reasonReviewRewrite)
	}
}

func TestARevisionPastTheRewriteCapFinishesWithoutAnotherReview(t *testing.T) {
	caps := ReviewCaps{GapRounds: 0, RewriteRounds: 1}
	if err := AllowedWithCaps("literature-review", Writing, Done, 1, false, caps); err != nil {
		t.Fatalf("writing a capped revision into done was refused: %v", err)
	}
	if err := AllowedWithCaps("literature-review", Writing, Done, 0, false, caps); err == nil {
		t.Fatal("a first draft skipped review")
	}
	svc, _ := reviewStepService(t, `{"unsupported":["the report still claims a 1975 coup"],"gaps":[]}`)
	svc.ReviewCaps = &caps
	svc.Writer.Store = &oneRowStore{reviewStore{rep: report.Report{Question: "Q"}}}
	svc.Writer.Model = modelFunc(func(context.Context, model.GenerateRequest) (model.GenerateResponse, error) {
		return model.GenerateResponse{Text: `{"summary":"s","sections":[],"synthesis":null,"contradictions":[],"open_questions":[]}`}, nil
	})
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0, ReviewRounds: 1}
	plan, err := json.Marshal(Plan{SubQuestions: []SubQuestion{{ID: "sq1", Text: "q"}}})
	if err != nil {
		t.Fatal(err)
	}
	job.Plan = plan
	step, err := svc.writeStep(context.Background(), job)
	if err != nil {
		t.Fatalf("writeStep: %v", err)
	}
	if step.Next != Done {
		t.Fatalf("next = %v, want done: the rewrite cap leaves no review round", step.Next)
	}
}

func TestTheRewriteEdgeCannotBeTakenTwice(t *testing.T) {
	caps := ReviewCaps{GapRounds: 2, RewriteRounds: 3}
	if err := AllowedWithCaps("literature-review", Reviewing, Writing, 0, false, caps); err != nil {
		t.Fatalf("the first rewrite was refused: %v", err)
	}
	if err := AllowedWithCaps("literature-review", Reviewing, Writing, 2, false, caps); err != nil {
		t.Fatalf("the final-round rewrite was refused: %v", err)
	}
	if err := AllowedWithCaps("literature-review", Reviewing, Writing, 3, false, caps); err == nil {
		t.Fatal("a rewrite was allowed past the review cap")
	}
	if err := AllowedWithCaps("literature-review", Reviewing, Harvesting, 2, false, caps); err == nil {
		t.Fatal("a harvest was allowed past the review cap")
	}
}

type capturingModel struct {
	reply  string
	prompt string
}

func (m *capturingModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	if len(req.Messages) > 0 {
		m.prompt = req.Messages[0].Content
	}
	return model.GenerateResponse{Text: m.reply}, nil
}

func (m *capturingModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

type oneRowStore struct{ reviewStore }

func (oneRowStore) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return []store.EvidenceRow{{
		ChunkID: 11, DocumentID: 42, Title: "River Notes", SourceName: "Example",
		Quote: "The river rises in spring.", Kind: "article",
	}}, nil
}

func TestTheWriterIsToldWhatTheReviewRejected(t *testing.T) {
	fake := &capturingModel{reply: `{"summary":"x","sections":[],"open_questions":[]}`}
	deps := WriteDeps{
		Model:  fake,
		Loader: prompts.Loader{},
		Store:  &oneRowStore{},
		DraftNotes: []string{
			"The evidence does not support this claim; drop it: a 1975 coup",
		},
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q"}
	_, _ = Write(context.Background(), job, samplePlan(), 2, deps)
	if !strings.Contains(fake.prompt, "a 1975 coup") {
		t.Fatalf("the writer was not told what the review rejected:\n%s", fake.prompt)
	}
}
