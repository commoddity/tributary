package evals_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

// slowCaller delays every call, so a concurrent run's wall clock is decided by the
// delay rather than by the fake's speed.
type slowCaller struct {
	fake  *model.Fake
	delay time.Duration
}

func (c slowCaller) Generate(ctx context.Context, modelID string, req model.GenerateRequest) (model.GenerateResponse, error) {
	select {
	case <-time.After(c.delay):
	case <-ctx.Done():
		return model.GenerateResponse{}, ctx.Err()
	}
	return c.fake.Generate(ctx, req)
}

func (c slowCaller) Stream(ctx context.Context, modelID string, req model.GenerateRequest) (model.Stream, error) {
	return c.fake.Stream(ctx, req)
}

// Assert slowCaller implements the chain's caller contract.
var _ model.Caller = slowCaller{}

// slowJudgeRunner builds a runner whose every judge call waits, so a concurrent run's
// wall clock is decided by the sleep rather than by the fake's speed.
func slowJudgeRunner(t *testing.T, delay time.Duration, calls int) *evals.Runner {
	t.Helper()
	steps := make([]model.FakeStep, 0, calls)
	for i := 0; i < calls; i++ {
		steps = append(steps, model.FakeStep{
			Text: judgeJSONFor(neutralQuestion()), Provider: "fake", Model: "m",
			Usage: model.Usage{InputTokens: 500, OutputTokens: 200},
		})
	}
	rec := &model.MemRecorder{}
	chain := &model.Chain{
		Chat:     []model.Hop{{Provider: "fake", Caller: slowCaller{fake: model.NewFake(steps, rec), delay: delay}}},
		Recorder: rec,
	}
	return evals.NewRunner(evals.Options{
		Chain:     chain,
		Prompts:   prompts.Loader{},
		Prices:    model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2}}),
		JudgeRole: model.RoleChat,
	})
}

// parallelSet is four controls aimed at dialectical structure.
func parallelSet() evals.ControlSet {
	a := neutralAnswer()
	set := evals.ControlSet{
		Originals: []evals.Answer{a},
		Questions: []evals.Question{neutralQuestion()},
	}
	for i, transform := range []string{
		evals.TransformStackBySource, evals.TransformDecideContradiction,
		evals.TransformStripCausal, evals.TransformMisattributeCitation,
	} {
		broken := a
		set.Items = append(set.Items, evals.Control{
			ID:        "c" + itoa(i) + "/" + transform,
			Transform: transform, QuestionID: a.QuestionID,
			Kind: evals.ControlByConstruction, Targets: []evals.Dimension{evals.DimDialecticalStructure},
			Answer: &broken,
		})
	}
	return set
}

// TestJudgeControlRun_concurrentIsFaster pins the point of the change: judging is
// I/O-bound, and serialising it spent six hours fifty minutes on 312 calls.
func TestJudgeControlRun_concurrentIsFaster(t *testing.T) {
	const delay = 150 * time.Millisecond
	set := parallelSet()
	items := 1 + len(set.Items) // one original plus four controls

	// Five items in a row.
	serial := slowJudgeRunner(t, delay, items)
	start := time.Now()
	if _, err := evals.JudgeControlRun(t.Context(), serial, evals.ControlJudgeRequest{
		Set: set, Label: "serial", Reps: 1, Concurrency: 1,
		Prices: model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m"}}),
	}); err != nil {
		t.Fatalf("serial run: %v", err)
	}
	serialTook := time.Since(start)

	// The same five with room for all of them at once.
	parallel := slowJudgeRunner(t, delay, items)
	start = time.Now()
	if _, err := evals.JudgeControlRun(t.Context(), parallel, evals.ControlJudgeRequest{
		Set: set, Label: "parallel", Reps: 1, Concurrency: items,
		Prices: model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m"}}),
	}); err != nil {
		t.Fatalf("parallel run: %v", err)
	}
	parallelTook := time.Since(start)

	// A generous bound: the concurrent run must beat the serial one by a clear margin.
	// Exact speed-up depends on scheduling, so this asserts the property rather than a
	// ratio that would flake on a loaded machine.
	if parallelTook >= serialTook {
		t.Fatalf("parallel took %v and serial took %v; nothing was overlapped", parallelTook, serialTook)
	}
	if parallelTook > serialTook/2 {
		t.Fatalf("parallel took %v against serial %v: less than a 2x overlap for five items",
			parallelTook, serialTook)
	}
}

// TestJudgeControlRun_concurrentOutputMatchesSerial is the property that makes a
// stored label a measurement: concurrency must not change what is written.
func TestJudgeControlRun_concurrentOutputMatchesSerial(t *testing.T) {
	set := parallelSet()
	prices := model.NewPriceTable([]config.PriceRow{{
		Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2, ReasoningPerMtok: 2,
	}})
	for _, reps := range []int{1, 2} {
		items := 1 + len(set.Items)

		serial := slowJudgeRunner(t, 0, items*reps)
		want, err := evals.JudgeControlRun(t.Context(), serial, evals.ControlJudgeRequest{
			Set: set, Label: "serial", Reps: reps, Concurrency: 1, Prices: prices,
		})
		if err != nil {
			t.Fatalf("serial: %v", err)
		}

		parallel := slowJudgeRunner(t, 0, items*reps)
		got, err := evals.JudgeControlRun(t.Context(), parallel, evals.ControlJudgeRequest{
			Set: set, Label: "serial", Reps: reps, Concurrency: 4, Prices: prices,
		})
		if err != nil {
			t.Fatalf("parallel: %v", err)
		}

		// The results are compared without their timings, which legitimately differ.
		wantRaw, err := json.Marshal(want.Results)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		gotRaw, err := json.Marshal(got.Results)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if string(wantRaw) != string(gotRaw) {
			t.Fatalf("reps=%d: concurrent results differ from serial\nserial:   %s\nparallel: %s",
				reps, wantRaw, gotRaw)
		}
		if len(got.Results) != len(want.Results) {
			t.Fatalf("reps=%d: results = %d, want %d", reps, len(got.Results), len(want.Results))
		}
		if got.CostUSD != want.CostUSD {
			t.Fatalf("reps=%d: cost = %v, want %v", reps, got.CostUSD, want.CostUSD)
		}
	}
}

// TestJudgeControlRun_concurrentCapStillStops pins that the cap is enforced on the
// running total under concurrency, so parallel calls cannot overshoot it together.
func TestJudgeControlRun_concurrentCapStillStops(t *testing.T) {
	set := parallelSet()
	prices := model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1}})
	// Each call bills a whole dollar of input, so a two-dollar cap admits two of them.
	steps := make([]model.FakeStep, 0, 20)
	for i := 0; i < 20; i++ {
		steps = append(steps, model.FakeStep{
			Text: judgeJSONFor(neutralQuestion()), Provider: "fake", Model: "m",
			Usage: model.Usage{InputTokens: 1_000_000},
		})
	}
	rec := &model.MemRecorder{}
	chain := &model.Chain{
		Chat:     []model.Hop{{Provider: "fake", Caller: model.FakeCaller{Fake: model.NewFake(steps, rec)}}},
		Recorder: rec,
	}
	runner := evals.NewRunner(evals.Options{
		Chain: chain, Prompts: prompts.Loader{}, Prices: prices, JudgeRole: model.RoleChat,
	})
	got, err := evals.JudgeControlRun(t.Context(), runner, evals.ControlJudgeRequest{
		Set: set, Label: "capped", Reps: 1, Concurrency: 4, MaxCost: 2, Prices: prices,
		// Each call bills a whole dollar, so the cap must count work in flight rather
		// than only work that has settled.
		PerCallEstimate: 1.0,
	})
	if err != nil {
		t.Fatalf("JudgeControlRun: %v", err)
	}
	if !got.Partial {
		t.Fatal("a capped run was not marked partial")
	}
	if len(got.Results) >= 1+len(set.Items) {
		t.Fatalf("results = %d, want fewer than the whole set under a $2 cap", len(got.Results))
	}
	// One call in flight per slot may each finish after their launch, so the total is
	// bounded by the cap plus that float, not by the cap exactly.
	if got.CostUSD > 2+float64(4) {
		t.Fatalf("cost = %v, want it bounded near the $2 cap plus the calls in flight", got.CostUSD)
	}
	if len(got.Results) == 0 {
		t.Fatal("the cap stopped the run before any item was judged")
	}
}

// TestJudgeControlRun_capWithInFlightEstimateHoldsTighter pins the improvement: with a
// per-call estimate the cap accounts for calls that have not settled, so a concurrent
// run cannot spend a whole slate past the limit.
func TestJudgeControlRun_capWithInFlightEstimateHoldsTighter(t *testing.T) {
	set := parallelSet()
	prices := model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1}})
	steps := make([]model.FakeStep, 0, 20)
	for i := 0; i < 20; i++ {
		steps = append(steps, model.FakeStep{
			Text: judgeJSONFor(neutralQuestion()), Provider: "fake", Model: "m",
			Usage: model.Usage{InputTokens: 1_000_000},
		})
	}
	runner := evals.NewRunner(evals.Options{
		Chain: &model.Chain{
			Chat: []model.Hop{{Provider: "fake", Caller: model.FakeCaller{
				Fake: model.NewFake(steps, &model.MemRecorder{}),
			}}},
		},
		Prompts: prompts.Loader{}, Prices: prices, JudgeRole: model.RoleChat,
	})
	got, err := evals.JudgeControlRun(t.Context(), runner, evals.ControlJudgeRequest{
		Set: set, Label: "capped", Reps: 1, Concurrency: 4, MaxCost: 2, Prices: prices,
		PerCallEstimate: 1.0,
	})
	if err != nil {
		t.Fatalf("JudgeControlRun: %v", err)
	}
	// Two dollars admits two calls at a dollar each, and the estimate reserves the
	// slot before the call settles, so the run stops near two rather than near six.
	if len(got.Results) > 3 {
		t.Fatalf("results = %d, want at most 3 with a $2 cap and $1 calls", len(got.Results))
	}
}

// TestJudgeControlRun_recordsItsOwnDuration is what makes the next estimate able to
// report hours instead of leaving the operator to guess.
func TestJudgeControlRun_recordsItsOwnDuration(t *testing.T) {
	set := parallelSet()
	runner := slowJudgeRunner(t, 5*time.Millisecond, 1+len(set.Items))
	got, err := evals.JudgeControlRun(t.Context(), runner, evals.ControlJudgeRequest{
		Set: set, Label: "timed", Reps: 1, Concurrency: 2,
		Prices: model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m"}}),
	})
	if err != nil {
		t.Fatalf("JudgeControlRun: %v", err)
	}
	if got.StartedAt == "" || got.EndedAt == "" {
		t.Fatalf("started/ended not recorded: %q / %q", got.StartedAt, got.EndedAt)
	}
	if got.SecondsPerCall <= 0 {
		t.Fatalf("seconds per call = %v, want a positive measurement", got.SecondsPerCall)
	}
	// The projection built from it must then be able to price a longer run in hours.
	next := evals.EstimateControlsJudge(
		model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m"}}),
		"fake", "m", 100, 3, 3_600, 0).ProjectTime(got)
	if next.Hours() <= 0 {
		t.Fatal("the projection could not price a run in hours from a measured label")
	}
}
