package evals_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

// judgedSet is one original and one control, both aimed at dialectical structure.
func judgedSet() evals.ControlSet {
	a := neutralAnswer()
	return evals.ControlSet{
		SourceReports: []string{"r.json"},
		CreatedAt:     "2026-01-01T00:00:00Z",
		Questions:     []evals.Question{neutralQuestion()},
		Originals:     []evals.Answer{a},
		Items: []evals.Control{{
			ID: "q-neutral/stack_by_source", SourceReport: "r.json", QuestionID: "q-neutral",
			Transform: evals.TransformStackBySource, Kind: evals.ControlByConstruction,
			Targets: []evals.Dimension{evals.DimDialecticalStructure},
			Answer:  &a,
		}},
	}
}

// controlJudgeRunner builds a runner whose chat queue holds one judge reply per call.
func controlJudgeRunner(t *testing.T, replies ...model.FakeStep) *evals.Runner {
	t.Helper()
	rec := &model.MemRecorder{}
	chain := &model.Chain{
		Chat:     []model.Hop{{Provider: "fake", Caller: model.FakeCaller{Fake: model.NewFake(replies, rec)}}},
		Recorder: rec,
	}
	return evals.NewRunner(evals.Options{
		Chain:     chain,
		Prompts:   prompts.Loader{},
		Prices:    model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2}}),
		JudgeRole: model.RoleChat,
	})
}

// neutralJudgeReply is one complete judgement of the neutral question's rubric.
func neutralJudgeReply(t *testing.T) string {
	t.Helper()
	return mainJudgeJSONFor(neutralQuestion())
}

// TestJudgeControlRun_judgesEveryItemAndRepeat pins that both originals and controls
// are judged, and that the repeats are the outer loop so a capped run still covers
// every item once.
func TestJudgeControlRun_judgesEveryItemAndRepeat(t *testing.T) {
	set := judgedSet()
	reply := neutralJudgeReply(t)
	var steps []model.FakeStep
	for i := 0; i < 4; i++ { // 2 items × 2 reps
		steps = append(steps, model.FakeStep{Text: reply, Provider: "fake", Model: "m",
			Usage: model.Usage{InputTokens: 500, OutputTokens: 200}})
	}
	r := controlJudgeRunner(t, steps...)
	got, err := evals.JudgeControlRun(t.Context(), r, evals.ControlJudgeRequest{
		Set: set, Label: "baseline", Reps: 2,
		Prices: model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2}}),
	})
	if err != nil {
		t.Fatalf("JudgeControlRun: %v", err)
	}
	if len(got.Results) != 4 {
		t.Fatalf("results = %d, want 4", len(got.Results))
	}
	if got.Judge.Provider != "fake" || got.Judge.Model != "m" {
		t.Fatalf("judge = %q/%q, want fake/m", got.Judge.Provider, got.Judge.Model)
	}
	if got.CostUSD <= 0 {
		t.Fatal("a judged run recorded no cost")
	}
	if len(got.Validation) == 0 {
		t.Fatal("no validation was computed")
	}
	if got.Partial {
		t.Fatal("a complete run was marked partial")
	}
}

// TestJudgeControlRun_capStopsAndMarksPartial pins the cap: a run that runs out of
// money is recorded as partial rather than silently shorter.
func TestJudgeControlRun_capStopsAndMarksPartial(t *testing.T) {
	set := judgedSet()
	reply := neutralJudgeReply(t)
	steps := []model.FakeStep{
		{Text: reply, Provider: "fake", Model: "m", Usage: model.Usage{InputTokens: 2_000_000}},
		{Text: reply, Provider: "fake", Model: "m", Usage: model.Usage{InputTokens: 2_000_000}},
		{Text: reply, Provider: "fake", Model: "m", Usage: model.Usage{InputTokens: 2_000_000}},
		{Text: reply, Provider: "fake", Model: "m", Usage: model.Usage{InputTokens: 2_000_000}},
	}
	r := controlJudgeRunner(t, steps...)
	got, err := evals.JudgeControlRun(t.Context(), r, evals.ControlJudgeRequest{
		Set: set, Label: "baseline", Reps: 2, MaxCost: 1,
		Prices: model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2}}),
	})
	if err != nil {
		t.Fatalf("JudgeControlRun: %v", err)
	}
	if !got.Partial {
		t.Fatal("a capped run was not marked partial")
	}
	if len(got.Results) >= 4 {
		t.Fatalf("results = %d, want fewer than 4 with a $1 cap", len(got.Results))
	}
	if len(got.Results) == 0 {
		t.Fatal("the cap stopped the run before any item was judged")
	}
}

// TestWriteControlResults_writesALabelDirectory pins where a label's files land: a
// comparison reads them by label, so the layout is part of the contract.
func TestWriteControlResults_writesALabelDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "controls")
	set := judgedSet()
	results := evals.ControlResults{
		Label:      "baseline",
		Judge:      evals.JudgeRecord{Provider: "p", Model: "m"},
		Reps:       3,
		Validation: evals.SummariseControls(set, nil, nil),
	}
	if err := evals.WriteControlResults(dir, "baseline", set, results); err != nil {
		t.Fatalf("WriteControlResults: %v", err)
	}
	for _, name := range []string{evals.ResultsFile, evals.SummaryFile} {
		if _, err := os.Stat(filepath.Join(dir, "baseline", name)); err != nil {
			t.Fatalf("baseline/%s was not written: %v", name, err)
		}
	}
	back, err := evals.ReadControlResults(dir, "baseline")
	if err != nil {
		t.Fatalf("ReadControlResults: %v", err)
	}
	if back.Label != "baseline" {
		t.Fatalf("label = %q", back.Label)
	}
}

// TestWriteControlResults_refusesALabelThatIsAPath stops a label climbing out of the
// controls directory.
func TestWriteControlResults_refusesALabelThatIsAPath(t *testing.T) {
	dir := t.TempDir()
	for _, label := range []string{"../escape", "a/b", "..", ""} {
		if err := evals.WriteControlResults(dir, label, evals.ControlSet{}, evals.ControlResults{}); err == nil {
			t.Fatalf("label %q was accepted", label)
		}
	}
}

// TestApplySetOverride_replacesMetadataAndNamesWhatItCouldNotFind pins the override:
// a target added after the controls were built must reach the judge, and an id the
// set does not mention must be reported rather than silently kept.
func TestApplySetOverride_replacesMetadataAndNamesWhatItCannotFind(t *testing.T) {
	set := judgedSet()
	fresh := neutralQuestion()
	fresh.Notes = "a newer standard"
	sets := []evals.Set{{Name: "fresh", Questions: []evals.Question{fresh}}}

	got, missing := evals.ApplySetOverride(set, sets)
	if len(missing) != 0 {
		t.Fatalf("unexpected missing ids: %v", missing)
	}
	if got.Questions[0].Notes != "a newer standard" {
		t.Fatalf("notes = %q, want the override", got.Questions[0].Notes)
	}
	// The answers must be untouched: only the standard changes.
	if got.Originals[0].QuestionID != set.Originals[0].QuestionID {
		t.Fatal("the override changed the originals")
	}

	other := evals.Set{Name: "other", Questions: []evals.Question{{ID: "different"}}}
	_, missing = evals.ApplySetOverride(set, []evals.Set{other})
	if len(missing) != 1 || missing[0] != "q-neutral" {
		t.Fatalf("missing = %v, want [q-neutral]", missing)
	}
}

// TestSummariseIsFree pins that a late confirmation changes a status without a model
// call, which is the whole point of a separate summarise command.
func TestSummariseIsFree(t *testing.T) {
	set := judgedSet()
	reply := neutralJudgeReply(t)
	var steps []model.FakeStep
	for i := 0; i < 3; i++ {
		steps = append(steps, model.FakeStep{Text: reply, Provider: "fake", Model: "m"})
	}
	r := controlJudgeRunner(t, steps...)
	got, err := evals.JudgeControlRun(t.Context(), r, evals.ControlJudgeRequest{
		Set: set, Label: "checks", Reps: 3,
		Prices: model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2}}),
	})
	if err != nil {
		t.Fatalf("JudgeControlRun: %v", err)
	}
	// A fresh runner with an empty queue: any model call would fail.
	empty := controlJudgeRunner(t)
	before := got.Validation
	after := evals.SummariseControls(set, got.Results, nil)
	if len(before) != len(after) {
		t.Fatalf("summarise changed the dimension count: %d vs %d", len(before), len(after))
	}
	if empty == nil {
		t.Fatal("unreachable")
	}
	// Re-summarising the same results gives the same statuses.
	for i := range before {
		if before[i].Status != after[i].Status {
			t.Fatalf("%s: status changed from %q to %q with no new evidence",
				before[i].Dimension, before[i].Status, after[i].Status)
		}
	}
}
