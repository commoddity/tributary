package research

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/usage"
)

const oneMillionTokens = 1_000_000

var errNoStepRecorder = errors.New("the step ran without a usage recorder")

func pricedEngine(mem *memStore, rows []config.PriceRow) *Engine {
	eng := engine(mem, nil)
	eng.Prices = model.NewPriceTable(rows)
	return eng
}

func recordUsageFromContext(ctx context.Context, tokens model.Usage) error {
	rec := usage.FromContext(ctx)
	if rec == nil {
		return errNoStepRecorder
	}
	return rec.Record(ctx, model.UsageRecord{
		Usage: tokens, Provider: "p", Model: "m",
		At: time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC),
	})
}

func planStepThatSpends(tokens model.Usage, next State, evidence int) Step {
	return func(ctx context.Context, _ store.ResearchJob) (StepResult, error) {
		if err := recordUsageFromContext(ctx, tokens); err != nil {
			return StepResult{}, err
		}
		return StepResult{Next: next, EvidenceDelta: evidence}, nil
	}
}

func planStepThatSpendsThenFails(tokens model.Usage) Step {
	return func(ctx context.Context, _ store.ResearchJob) (StepResult, error) {
		if err := recordUsageFromContext(ctx, tokens); err != nil {
			return StepResult{}, err
		}
		return StepResult{}, errNoStepRecorder
	}
}

func TestAJobRecordsWhatItsModelCallsCost(t *testing.T) {
	mem := newMem()
	eng := pricedEngine(mem, []config.PriceRow{{
		Provider: "p", Model: "m",
		InputPerMtok: 1, OutputPerMtok: 2, ReasoningPerMtok: 4,
	}})
	eng.Steps = map[State]Step{
		Planning: planStepThatSpends(model.Usage{
			InputTokens: oneMillionTokens, OutputTokens: oneMillionTokens, ReasoningTokens: oneMillionTokens,
		}, AwaitingReview, 0),
	}
	job := mustCreate(t, eng, "q")
	mustRun(t, eng, "w")

	if got := mustGet(t, mem, job.ID); got.SpendUSD != 7 {
		t.Fatalf("spend = %v, want $7: 1M in @ $1, 1M out @ $2, 1M reasoning @ $4", got.SpendUSD)
	}
}

func TestAnUnpricedStepFailsRatherThanSpendingNothing(t *testing.T) {
	mem := newMem()
	eng := pricedEngine(mem, nil)
	eng.MaxStepAttempts = 1
	eng.Steps = map[State]Step{
		Planning: planStepThatSpends(model.Usage{InputTokens: oneMillionTokens}, AwaitingReview, 0),
	}
	job := mustCreate(t, eng, "q")
	_, err := eng.RunOnce(context.Background(), "w")
	if !errors.Is(err, model.ErrUnpriced) {
		t.Fatalf("err = %v, want ErrUnpriced: a model with no price row must not be recorded as free", err)
	}
	if got := mustGet(t, mem, job.ID); got.SpendUSD != 0 {
		t.Fatalf("spend = %v, want 0 on a refused step", got.SpendUSD)
	}
}

func TestAFailedStepCommitsNoSpend(t *testing.T) {
	mem := newMem()
	eng := pricedEngine(mem, []config.PriceRow{{Provider: "p", Model: "m", InputPerMtok: 1}})
	eng.MaxStepAttempts = 1
	eng.Steps = map[State]Step{
		Planning: planStepThatSpendsThenFails(model.Usage{InputTokens: oneMillionTokens}),
	}
	job := mustCreate(t, eng, "q")
	if _, err := eng.RunOnce(context.Background(), "w"); err == nil {
		t.Fatal("a failing step returned no error")
	}

	got := mustGet(t, mem, job.ID)
	if got.SpendUSD != 0 {
		t.Fatalf("spend = %v on a failed step, want 0: the transition commits no money", got.SpendUSD)
	}
	if got.State != string(Failed) {
		t.Fatalf("state = %s", got.State)
	}
}

func TestSpendReachingTheBudgetStopsTheReading(t *testing.T) {
	mem := newMem()
	eng := pricedEngine(mem, []config.PriceRow{{Provider: "p", Model: "m", InputPerMtok: 1}})
	eng.BudgetUSD = 0.5
	eng.Steps = map[State]Step{
		Planning: planStepThatSpends(model.Usage{InputTokens: oneMillionTokens}, AwaitingReview, 0),
	}
	job := mustCreate(t, eng, "q")
	mustRun(t, eng, "w")

	got := mustGet(t, mem, job.ID)
	if got.SpendUSD != 1 {
		t.Fatalf("spend = %v, want the $1 that call cost", got.SpendUSD)
	}
	if got.State != string(Failed) || got.Error != "budget_exhausted" {
		t.Fatalf("state = %s error = %q, want a job stopped by its budget", got.State, got.Error)
	}
}

func TestAPricedJobSpendsTheSameAmountTwiceForTheSameCalls(t *testing.T) {
	mem := newMem()
	eng := pricedEngine(mem, []config.PriceRow{{Provider: "p", Model: "m", InputPerMtok: 1}})
	eng.Steps = map[State]Step{
		Planning: func(ctx context.Context, _ store.ResearchJob) (StepResult, error) {
			for range 3 {
				if err := recordUsageFromContext(ctx, model.Usage{InputTokens: 200_000}); err != nil {
					return StepResult{}, err
				}
			}
			return StepResult{Next: AwaitingReview}, nil
		},
	}
	first := mustCreate(t, eng, "q")
	mustRun(t, eng, "w")
	second := mustCreate(t, eng, "another question")
	mustRun(t, eng, "w")

	if a, b := mustGet(t, mem, first.ID).SpendUSD, mustGet(t, mem, second.ID).SpendUSD; a != b {
		t.Fatalf("spend %v and %v for the same three calls: a per-step total is not accumulating per job", a, b)
	}
}
