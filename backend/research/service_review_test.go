package research

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

// reviewStore serves one stored report and records nothing.
type reviewStore struct{ rep report.Report }

func (s *reviewStore) EvidenceRows(context.Context, uuid.UUID) ([]store.EvidenceRow, error) {
	return nil, nil
}

func (s *reviewStore) SaveReport(context.Context, uuid.UUID, int, report.Report, string, string) error {
	return nil
}

func (s *reviewStore) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	return s.rep, nil
}

// reviewModel answers with the review JSON it was configured to give.
type reviewModel struct{ reply string }

func (m *reviewModel) Generate(context.Context, model.GenerateRequest) (model.GenerateResponse, error) {
	return model.GenerateResponse{Text: m.reply}, nil
}

func (m *reviewModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

// TestService_reviewStep_actsOnAnUnsupportedClaim is the regression for a finding the reviewer
// computed and the service threw away.
//
// `research_review.prompt` returns two lists: `gaps`, for what is missing, and `unsupported`,
// for claims the evidence does not back. Only the first was read, so a report could ship a
// claim its own reviewer had already flagged and the flag was discarded. Both now go back to the
// harvest: an unsupported claim needs evidence it does not have, and if none is found the writer
// drops it instead of asserting it again.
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
	// One unsupported claim is a reason to go back to harvesting.
	if step.Next != Harvesting {
		t.Fatalf("an unsupported claim did not send the job back to harvest: next=%v reason=%q",
			step.Next, step.Reason)
	}
	if len(svc.nextGaps) != 1 || !strings.Contains(svc.nextGaps[0], "1975 coup") {
		t.Fatalf("the unsupported claim was not carried into the next harvest: %+v", svc.nextGaps)
	}
}

// TestService_reviewStep_stopsWhenTheBudgetIsSpent keeps a review from re-harvesting past the
// job's budget. The check is `SpendUSD >= BudgetUSD`, which is also true when the budget is
// zero, so a test that leaves the budget unset proves nothing.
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

// TestService_reviewStep_finishesWhenNothingIsFlagged keeps a clean review from re-harvesting
// for no reason: a job that spends its budget again on an empty list is slower for nothing.
func TestService_reviewStep_finishesWhenNothingIsFlagged(t *testing.T) {
	m := &reviewModel{reply: `{"unsupported":[],"gaps":[]}`}
	svc := &Service{
		Writer: WriteDeps{
			Model: m, Loader: prompts.Loader{},
			Store: &reviewStore{rep: report.Report{Question: "Q"}},
		},
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q"}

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
