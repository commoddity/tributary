package evals_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

// promptCaller answers each call from its prompt, so a reply does not depend on the
// order concurrent calls happen to run in.
//
// A strictly ordered fake queue cannot do this: with four calls in flight, whichever
// one reaches the queue first takes the next reply, so a serial and a concurrent run
// would assign different replies to the same item and the comparison would be noise
// rather than a test of concurrency.
type promptCaller struct {
	delay time.Duration
	// reply is built from the prompt, so the caller can tell a main judge call from a
	// reading call without counting calls.
	reply func(prompt string) string
	rec   *model.MemRecorder
}

func (c promptCaller) Generate(ctx context.Context, modelID string, req model.GenerateRequest) (model.GenerateResponse, error) {
	select {
	case <-time.After(c.delay):
	case <-ctx.Done():
		return model.GenerateResponse{}, ctx.Err()
	}
	prompt := ""
	if len(req.Messages) > 0 {
		prompt = req.Messages[0].Content
	}
	text := c.reply(prompt)
	if c.rec != nil {
		_ = c.rec.Record(ctx, model.UsageRecord{
			Usage:    model.Usage{InputTokens: 500, OutputTokens: 200},
			Provider: "fake", Model: "m", Role: req.Role,
		})
	}
	return model.GenerateResponse{
		Text: text, Provider: "fake", Model: "m",
		Usage: model.Usage{InputTokens: 500, OutputTokens: 200},
	}, nil
}

func (c promptCaller) Stream(ctx context.Context, modelID string, req model.GenerateRequest) (model.Stream, error) {
	return nil, ctx.Err()
}

// Assert promptCaller implements the chain's caller contract.
var _ model.Caller = promptCaller{}

// dispatcher answers a main judge call and each reading call from the prompt itself.
//
// The reading prompt names the dimension it asks about, so the reply can be built for
// that dimension every time, whatever order the calls complete in.
func dispatcher(q evals.Question) func(prompt string) string {
	return func(prompt string) string {
		if !strings.Contains(prompt, "scoring ONE dimension") {
			return mainJudgeJSONFor(q)
		}
		for _, d := range evals.ReadingDimensionsFor(q) {
			if strings.Contains(prompt, string(d)) {
				return readingVerdictForTest(q, d)
			}
		}
		return readingVerdictForTest(q, evals.DimAnalyticDepth)
	}
}

// dispatchRunner builds a runner whose replies depend on the prompt, not on call order.
func dispatchRunner(t *testing.T, delay time.Duration, q evals.Question) *evals.Runner {
	t.Helper()
	rec := &model.MemRecorder{}
	chain := &model.Chain{
		Chat:     []model.Hop{{Provider: "fake", Caller: promptCaller{delay: delay, reply: dispatcher(q), rec: rec}}},
		Recorder: rec,
	}
	return evals.NewRunner(evals.Options{
		Chain:     chain,
		Prompts:   prompts.Loader{},
		Prices:    model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2}}),
		JudgeRole: model.RoleChat,
	})
}

// parallelSet is one original and three controls, all on the neutral question.
func parallelSet() evals.ControlSet {
	a := neutralAnswer()
	set := evals.ControlSet{
		Originals: []evals.Answer{a},
		Questions: []evals.Question{neutralQuestion()},
	}
	for i, transform := range []string{
		evals.TransformStackBySource, evals.TransformDecideContradiction, evals.TransformStripCausal,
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
	q := neutralQuestion()
	items := 1 + len(set.Items)

	start := time.Now()
	if _, err := evals.JudgeControlRun(t.Context(), dispatchRunner(t, delay, q),
		evals.ControlJudgeRequest{
			Set: set, Label: "serial", Reps: 1, Concurrency: 1,
			Prices: model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m"}}),
		}); err != nil {
		t.Fatalf("serial run: %v", err)
	}
	serialTook := time.Since(start)

	start = time.Now()
	if _, err := evals.JudgeControlRun(t.Context(), dispatchRunner(t, delay, q),
		evals.ControlJudgeRequest{
			Set: set, Label: "parallel", Reps: 1, Concurrency: items,
			Prices: model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m"}}),
		}); err != nil {
		t.Fatalf("parallel run: %v", err)
	}
	parallelTook := time.Since(start)

	if parallelTook >= serialTook {
		t.Fatalf("parallel took %v and serial took %v; nothing was overlapped", parallelTook, serialTook)
	}
	// A generous bound: exact speed-up depends on scheduling, so this asserts the
	// property rather than a ratio that would flake on a loaded machine.
	if parallelTook > serialTook/2 {
		t.Fatalf("parallel took %v against serial %v: less than a 2x overlap for four items",
			parallelTook, serialTook)
	}
}

// TestJudgeControlRun_concurrentOutputMatchesSerial is the property that makes a
// stored label a measurement: concurrency must not change what is written.
//
// The replies are chosen from the prompt rather than from a queue, so an overlapping
// call receives the reply for its own dimension and the comparison isolates
// concurrency as the only difference.
func TestJudgeControlRun_concurrentOutputMatchesSerial(t *testing.T) {
	set := parallelSet()
	q := neutralQuestion()
	prices := model.NewPriceTable([]config.PriceRow{{
		Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2, ReasoningPerMtok: 2,
	}})
	for _, reps := range []int{1, 2} {
		serial, err := evals.JudgeControlRun(t.Context(), dispatchRunner(t, 0, q),
			evals.ControlJudgeRequest{
				Set: set, Label: "serial", Reps: reps, Concurrency: 1, Prices: prices,
			})
		if err != nil {
			t.Fatalf("serial: %v", err)
		}
		parallel, err := evals.JudgeControlRun(t.Context(), dispatchRunner(t, 0, q),
			evals.ControlJudgeRequest{
				Set: set, Label: "serial", Reps: reps, Concurrency: 4, Prices: prices,
			})
		if err != nil {
			t.Fatalf("parallel: %v", err)
		}

		wantRaw, err := json.Marshal(serial.Results)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		gotRaw, err := json.Marshal(parallel.Results)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if string(wantRaw) != string(gotRaw) {
			t.Fatalf("reps=%d: concurrent results differ from serial\nserial:   %s\nparallel: %s",
				reps, wantRaw, gotRaw)
		}
		if len(parallel.Results) != len(serial.Results) {
			t.Fatalf("reps=%d: results = %d, want %d", reps, len(parallel.Results), len(serial.Results))
		}
		if parallel.CostUSD != serial.CostUSD {
			t.Fatalf("reps=%d: cost = %v, want %v", reps, parallel.CostUSD, serial.CostUSD)
		}
	}
}

// TestJudgeControlRun_concurrentCapStillStops pins that the cap holds while calls are
// in flight, so a concurrent run cannot spend a whole slate past the limit.
func TestJudgeControlRun_concurrentCapStillStops(t *testing.T) {
	set := parallelSet()
	q := neutralQuestion()
	// Each call bills a whole dollar of input, so a two-dollar cap admits two of them.
	rec := &model.MemRecorder{}
	chain := &model.Chain{
		Chat: []model.Hop{{Provider: "fake", Caller: promptCaller{
			reply: dispatcher(q), rec: rec,
		}}},
	}
	// Override the usage so every call is a whole dollar.
	chain.Chat[0].Caller = expensiveCaller{inner: promptCaller{reply: dispatcher(q), rec: rec}}
	prices := model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1}})
	runner := evals.NewRunner(evals.Options{
		Chain: chain, Prompts: prompts.Loader{}, Prices: prices, JudgeRole: model.RoleChat,
	})
	got, err := evals.JudgeControlRun(t.Context(), runner, evals.ControlJudgeRequest{
		Set: set, Label: "capped", Reps: 1, Concurrency: 4, MaxCost: 2, Prices: prices,
		// Each call bills a dollar, so the cap must count work in flight rather than
		// only work that has settled.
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
	// Two dollars admits two calls at a dollar each, and the estimate reserves the
	// slot before the call settles, so the run stops near two rather than near six.
	if len(got.Results) > 3 {
		t.Fatalf("results = %d, want at most 3 with a $2 cap and $1 calls", len(got.Results))
	}
	if len(got.Results) == 0 {
		t.Fatal("the cap stopped the run before any item was judged")
	}
}

// expensiveCaller bills a whole dollar per call, so a small cap is easy to reason
// about.
type expensiveCaller struct{ inner promptCaller }

func (c expensiveCaller) Generate(ctx context.Context, modelID string, req model.GenerateRequest) (model.GenerateResponse, error) {
	resp, err := c.inner.Generate(ctx, modelID, req)
	if err != nil {
		return resp, err
	}
	resp.Usage = model.Usage{InputTokens: 1_000_000}
	return resp, nil
}

func (c expensiveCaller) Stream(ctx context.Context, modelID string, req model.GenerateRequest) (model.Stream, error) {
	return c.inner.Stream(ctx, modelID, req)
}

// Assert expensiveCaller implements the chain's caller contract.
var _ model.Caller = expensiveCaller{}

// TestJudgeControlRun_recordsItsOwnDuration is what makes the next estimate able to
// report hours instead of leaving the operator to guess.
// TestJudgeControlRun_recordsEveryPromptItReads is the drift guard's input.
//
// eval_reading.prompt is where the depth verdict now comes from, but it is not read by
// the main judge call, so it was easy to leave out of the recorded set. A comparison
// that could not see it would call a v1-reading label and a v2-reading label the same
// instrument.
func TestJudgeControlRun_recordsEveryPromptItReads(t *testing.T) {
	set := parallelSet()
	runner := dispatchRunner(t, 0, neutralQuestion())
	got, err := evals.JudgeControlRun(t.Context(), runner, evals.ControlJudgeRequest{
		Set: set, Label: "instrument", Reps: 1, Concurrency: 1,
		Prices: model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m"}}),
	})
	if err != nil {
		t.Fatalf("JudgeControlRun: %v", err)
	}
	// One of these is what each kind of call reads, including the reading call.
	for _, name := range []string{"eval_judge.prompt", "eval_reading.prompt", "eval_claim.prompt"} {
		if _, ok := got.Judge.PromptVersions[name]; !ok {
			t.Fatalf("%s is not recorded; recorded: %v", name, got.Judge.PromptVersions)
		}
	}
}

func TestJudgeControlRun_recordsItsOwnDuration(t *testing.T) {
	set := parallelSet()
	q := neutralQuestion()
	runner := dispatchRunner(t, 5*time.Millisecond, q)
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
	next := evals.EstimateControlsJudge(
		model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m"}}),
		"fake", "m", 100, 3, 3_600, 0).ProjectTime(got)
	if next.Hours() <= 0 {
		t.Fatal("the projection could not price a run in hours from a measured label")
	}
}
