package research

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/skills"
	"github.com/commoddity/tributary/backend/usage"
)

type spendingCheckpoint struct {
	recordingCheckpoint
	subject string
	spent   []store.UsageRecord
}

func (s *spendingCheckpoint) RecordPlanSpend(_ context.Context, subject string, _ uuid.UUID, recs []store.UsageRecord) error {
	s.subject = subject
	s.spent = append(s.spent, recs...)
	return nil
}

var _ planSpendStore = (*store.Store)(nil)

type payingModel struct {
	scriptModel
	tokens model.Usage
}

func (p *payingModel) Generate(ctx context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	resp, err := p.scriptModel.Generate(ctx, req)
	if rec := usage.FromContext(ctx); rec != nil {
		_ = rec.Record(ctx, model.UsageRecord{
			Usage: p.tokens, Provider: "p", Model: "m",
			At: time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC),
		})
	}
	return resp, err
}

func spendingService(t *testing.T, stored Plan, checkpoint *spendingCheckpoint, m *payingModel) (*Service, uuid.UUID) {
	t.Helper()
	mem := newMem()
	job, err := mem.Create(context.Background(), "owner", "How did it change?", "build-a-timeline",
		uuid.Nil, nil, 1, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	mem.jobs[job.ID].Plan = raw
	mem.jobs[job.ID].PlanRevision = 1
	cat, err := skills.Load(nil)
	if err != nil {
		t.Fatal(err)
	}
	eng := engine(mem, nil)
	eng.Prices = model.NewPriceTable([]config.PriceRow{{
		Provider: "p", Model: "m", InputPerMtok: 1, OutputPerMtok: 2,
	}})
	return &Service{
		Engine:      eng,
		Model:       m,
		Loader:      prompts.Loader{},
		Store:       checkpoint,
		Methods:     &cat,
		MethodNames: []string{"compare-sources", "build-a-timeline", "literature-review"},
	}, job.ID
}

func TestAPlanEditWritesWhatItsModelCallsCost(t *testing.T) {
	checkpoint := &spendingCheckpoint{}
	m := &payingModel{
		scriptModel: scriptModel{texts: []string{`{"relations":[]}`}},
		tokens:      model.Usage{InputTokens: oneMillionTokens, OutputTokens: oneMillionTokens},
	}
	svc, jobID := spendingService(t, twoPeriodPlan(), checkpoint, m)

	incoming := twoPeriodPlan()
	incoming.Concepts[0].Sense = "the first formulation, as the reader now reads it"
	if _, err := svc.UpdatePlan(context.Background(), "owner", jobID, 1, incoming); err != nil {
		t.Fatalf("update: %v", err)
	}

	if len(checkpoint.spent) == 0 {
		t.Fatal("a plan edit redrew its arrows and wrote no usage row, so the spend is invisible")
	}
	if checkpoint.subject != "owner" {
		t.Fatalf("subject = %q, want the job's owner", checkpoint.subject)
	}
	total := 0.0
	for _, rec := range checkpoint.spent {
		total += rec.CostUSD
	}
	if total != 3 {
		t.Fatalf("cost = %v, want $3: 1M in @ $1 and 1M out @ $2", total)
	}
}

func TestAPlanEditThatCallsNoModelWritesNoUsage(t *testing.T) {
	checkpoint := &spendingCheckpoint{}
	m := &payingModel{scriptModel: scriptModel{}}
	svc, jobID := spendingService(t, twoPeriodPlan(), checkpoint, m)

	if _, err := svc.UpdatePlan(context.Background(), "owner", jobID, 1, twoPeriodPlan()); err != nil {
		t.Fatalf("update: %v", err)
	}
	if len(checkpoint.spent) != 0 {
		t.Fatalf("a save that changed nothing wrote %d usage rows", len(checkpoint.spent))
	}
}
