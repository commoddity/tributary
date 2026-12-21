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

// reviewStore serves one stored report and the evidence rows behind it.
type reviewStore struct {
	rep           report.Report
	rows          []store.EvidenceRow
	reviewVersion string
	reviewedRev   int
}

func (s *reviewStore) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return s.rows, nil
}

func (s *reviewStore) SaveReport(context.Context, uuid.UUID, int, report.Report, string, string) error {
	return nil
}

func (s *reviewStore) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	return s.rep, nil
}

func (s *reviewStore) SetReportReviewVersion(_ context.Context, _ uuid.UUID, rev int, version string) error {
	s.reviewedRev = rev
	s.reviewVersion = version
	return nil
}

// reviewModel answers with the review JSON it was configured to give.
type reviewModel struct{ reply string }

func (m *reviewModel) Generate(context.Context, model.GenerateRequest) (model.GenerateResponse, error) {
	return model.GenerateResponse{Text: m.reply}, nil
}

func (m *reviewModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

func TestService_reviewStep_actsOnAnUnsupportedClaim(t *testing.T) {
	m := &reviewModel{reply: `{"unsupported":["the report claims a 1975 coup that no passage states"],"gaps":[]}`}
	svc := &Service{
		Writer: WriteDeps{
			Model:  m,
			Loader: prompts.Loader{},
			Store:  &reviewStore{rep: report.Report{Question: "Q"}},
		},
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Writing {
		t.Fatalf("an unsupported claim did not send the job back to rewrite: next=%v reason=%q",
			step.Next, step.Reason)
	}
	if len(svc.nextDraftNotes) != 1 || !strings.Contains(svc.nextDraftNotes[0], "1975 coup") {
		t.Fatalf("the unsupported claim was not carried into the rewrite: %+v", svc.nextDraftNotes)
	}
	if len(svc.nextGaps) != 0 {
		t.Fatalf("drafting findings were queued as harvest gaps: %+v: a search cannot make a "+
			"citation support a sentence it does not support", svc.nextGaps)
	}
}

func TestService_reviewStep_stopsWhenTheBudgetIsSpent(t *testing.T) {
	m := &reviewModel{reply: `{"unsupported":[],"gaps":["something missing"]}`}
	svc := &Service{
		Writer: WriteDeps{
			Model: m, Loader: prompts.Loader{},
			Store: &reviewStore{rep: report.Report{Question: "Q"}},
		},
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 0.25, SpendUSD: 0.25}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Done {
		t.Fatalf("a spent budget still re-harvested: next=%v", step.Next)
	}
}

func TestService_reviewStep_spendsNothingAtBudget(t *testing.T) {
	calls := 0
	svc := &Service{
		Writer: WriteDeps{
			Model: modelFunc(func(context.Context, model.GenerateRequest) (model.GenerateResponse, error) {
				calls++
				return model.GenerateResponse{Text: `{"unsupported":["a claim"],"gaps":[]}`}, nil
			}),
			Loader: prompts.Loader{},
			Store:  &reviewStore{rep: report.Report{Question: "Q"}},
		},
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 0.25, SpendUSD: 0.25}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Done {
		t.Fatalf("next = %v, want done at budget", step.Next)
	}
	if calls != 0 {
		t.Fatalf("review model called %d times at budget, want 0 paid calls", calls)
	}
	if len(svc.nextDraftNotes) != 0 {
		t.Fatalf("notes = %v, want none at budget", svc.nextDraftNotes)
	}
}

func TestService_reviewStep_neverRewritesOverBudget(t *testing.T) {
	svc, _ := reviewStepService(t, `{"unsupported":["the report claims a 1975 coup"],"gaps":[]}`)
	svc.Writer.Store = &reviewStore{rep: report.Report{Question: "Q"}}
	m, ok := svc.Writer.Model.(*reviewModel)
	if !ok {
		t.Fatalf("writer model = %T", svc.Writer.Model)
	}
	m.reply = `{"unsupported":["the report claims a 1975 coup"],"gaps":[]}`
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 0.25, SpendUSD: 0.30, ReviewRounds: 0}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Done {
		t.Fatalf("next = %v, want done: a rewrite over budget must never be taken", step.Next)
	}
}

func TestService_writeStep_marksPartialFromSpend(t *testing.T) {
	m := &capturingModel{reply: `{"summary":"x","sections":[],"open_questions":[]}`}
	mem := &partialReportMem{}
	deps := WriteDeps{
		Model:  m,
		Loader: prompts.Loader{},
		Store:  mem,
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", State: string(Writing), BudgetUSD: 0.25, SpendUSD: 0.30}
	plan, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	job.Plan = plan
	svc := &Service{Writer: deps}
	if _, err := svc.writeStep(context.Background(), job); err != nil {
		t.Fatalf("writeStep: %v", err)
	}
	if !mem.last.Partial {
		t.Fatal("a write at spend >= budget was not marked partial")
	}
}

type partialReportMem struct{ reportMem }

func (partialReportMem) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return []store.EvidenceRow{{
		ChunkID: 11, DocumentID: 42, Title: "River Notes", SourceName: "Example",
		Quote: "The river rises in spring.", Kind: "article",
	}}, nil
}

type modelFunc func(context.Context, model.GenerateRequest) (model.GenerateResponse, error)

func (f modelFunc) Generate(ctx context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	return f(ctx, req)
}

func (f modelFunc) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

// TestService_reviewStep_finishesWhenNothingIsFlagged keeps a clean review from re-harvesting
// for no reason: a job that spends its budget again on an empty list is slower for nothing.
func TestService_reviewStep_finishesWhenNothingIsFlagged(t *testing.T) {
	m := &reviewModel{reply: `{"unsupported":[],"gaps":[]}`}
	rs := &reviewStore{rep: report.Report{Question: "Q"}}
	svc := &Service{
		Writer: WriteDeps{
			Model: m, Loader: prompts.Loader{},
			Store: rs,
		},
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", ReviewRounds: 1, BudgetUSD: 1.0}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Done {
		t.Fatalf("a clean review sent the job back to harvest: next=%v", step.Next)
	}
	if len(svc.nextGaps) != 0 {
		t.Fatalf("gaps were recorded for a clean review: %+v", svc.nextGaps)
	}
	wantVersion, _ := prompts.Loader{}.Version(reviewPromptFile)
	if rs.reviewVersion != wantVersion || rs.reviewVersion == "" {
		t.Fatalf("recorded review prompt version = %q, want %q", rs.reviewVersion, wantVersion)
	}
	if rs.reviewedRev != job.ReviewRounds+1 {
		t.Fatalf("recorded review revision = %d, want %d", rs.reviewedRev, job.ReviewRounds+1)
	}
}

// TestService_reviewStep_stillActsOnGaps is the behaviour that already worked, kept so the
// change cannot regress it.
func TestService_reviewStep_stillActsOnGaps(t *testing.T) {
	m := &reviewModel{reply: `{"unsupported":[],"gaps":["what the third sub-question asked"]}`}
	svc := &Service{
		Writer: WriteDeps{
			Model: m, Loader: prompts.Loader{},
			Store: &reviewStore{rep: report.Report{Question: "Q"}},
		},
		ReviewCaps: &ReviewCaps{GapRounds: 2, RewriteRounds: 3},
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Harvesting {
		t.Fatalf("a gap did not send the job back to harvest: next=%v", step.Next)
	}
}

func TestService_reviewStep_finishesAndSaysWhyWhenTheReviewIsUnreadable(t *testing.T) {
	m := &reviewModel{reply: "I would rather not review this."}
	sink, trace := newTraceSink()
	svc := &Service{
		Writer: WriteDeps{
			Model: m, Loader: prompts.Loader{},
			Store: &reviewStore{rep: report.Report{Question: "Q"}},
		},
		Trace: trace,
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0}

	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("an unreadable review failed the step: %v", err)
	}
	if step.Next != Done {
		t.Fatalf("next = %v, want done: the report is already written", step.Next)
	}
	if _, ok := sink.first("review_skipped"); !ok {
		t.Fatalf("trace = %v, want a review_skipped row: the state alone cannot tell a skipped review from a clean one", sink.kinds())
	}
}
