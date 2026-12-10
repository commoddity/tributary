package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// verdict builds one judged result for an item at one repeat.
func verdict(itemID string, rep int, verdicts ...evals.Verdict) evals.ControlResult {
	return evals.ControlResult{
		ItemID:    itemID,
		Rep:       rep,
		Judgement: evals.Judgement{Verdicts: verdicts},
	}
}

// passOn and failOn build the single verdict these tests care about.
func passOn(d evals.Dimension) evals.Verdict {
	return evals.Verdict{Dimension: d, Pass: true, Note: "n"}
}

func failOn(d evals.Dimension) evals.Verdict {
	return evals.Verdict{Dimension: d, Pass: false, Note: "n"}
}

// validationOf finds one dimension's validation.
func validationOf(t *testing.T, vs []evals.DimensionValidation, d evals.Dimension) evals.DimensionValidation {
	t.Helper()
	for _, v := range vs {
		if v.Dimension == d {
			return v
		}
	}
	t.Fatalf("no validation for %s", d)
	return evals.DimensionValidation{}
}

func sensitivityOn(v evals.DimensionValidation, kind evals.ValidationKind) evals.Sensitivity {
	for _, s := range v.Sensitivity {
		if s.Kind == kind {
			return s
		}
	}
	return evals.Sensitivity{Kind: kind}
}

// TestModalVerdict_tieCountsAsFail pins the reduction on the side that matters: a
// split original does not count as a pass. Reading a tie as a pass is the direction
// that lets a flaky instrument validate itself, because a dimension only has to fail
// controls, and an original scored either way would never stand in its way.
func TestModalVerdict_tieCountsAsFail(t *testing.T) {
	set := evals.ControlSet{
		Originals: []evals.Answer{{QuestionID: "q1"}},
		Items: []evals.Control{{
			ID: "q1/stack_by_source", QuestionID: "q1",
			Kind: evals.ControlByConstruction, Targets: []evals.Dimension{evals.DimDialecticalStructure},
		}},
	}
	results := []evals.ControlResult{
		// The original splits 1-1, so its modal verdict is fail.
		verdict("q1", 1, passOn(evals.DimDialecticalStructure)),
		verdict("q1", 2, failOn(evals.DimDialecticalStructure)),
		// The control splits too, and a split control is a detection.
		verdict("q1/stack_by_source", 1, failOn(evals.DimDialecticalStructure)),
		verdict("q1/stack_by_source", 2, passOn(evals.DimDialecticalStructure)),
	}
	got := validationOf(t, evals.SummariseControls(set, results, nil), evals.DimDialecticalStructure)
	if got.Originals != 1 {
		t.Fatalf("originals = %d, want 1", got.Originals)
	}
	if got.Passed != 0 {
		t.Fatalf("a 1-1 split original counted as %d pass(es), want 0", got.Passed)
	}
	if s := sensitivityOn(got, evals.ValidationByConstruction); s.Detected != 1 {
		t.Fatalf("a split control counted as %d detection(s), want 1", s.Detected)
	}
	// One vote the other way is all it takes; a 1-1 split on both items gives a
	// stability kappa of -1, which is below the floor and refuses the dimension.
	if !got.Stability.Defined {
		t.Fatal("two items with differing votes should give a defined kappa")
	}
	if got.Stability.Value >= 0 {
		t.Fatalf("kappa = %.2f, want a negative figure for opposite splits", got.Stability.Value)
	}
	if got.Validated() {
		t.Fatal("a dimension whose every item split validated itself")
	}
}

// TestSensitivity_countsEachKindSeparately pins that code-broken controls and
// person-confirmed ones are not pooled: they are different evidence.
func TestSensitivity_countsEachKindSeparately(t *testing.T) {
	set := evals.ControlSet{
		Originals: []evals.Answer{{QuestionID: "q1"}},
		Items: []evals.Control{
			{ID: "a", QuestionID: "q1", Kind: evals.ControlByConstruction,
				Targets: []evals.Dimension{evals.DimAnalyticDepth}},
			{ID: "b", QuestionID: "q1", Kind: evals.ControlByConstruction,
				Targets: []evals.Dimension{evals.DimAnalyticDepth}},
			{ID: "c", QuestionID: "q1", Kind: evals.ControlNeedsConfirmation,
				Targets: []evals.Dimension{evals.DimAnalyticDepth}},
			{ID: "d", QuestionID: "q1", Kind: evals.ControlNeedsConfirmation,
				Targets: []evals.Dimension{evals.DimAnalyticDepth}},
		},
	}
	results := []evals.ControlResult{
		verdict("a", 1, failOn(evals.DimAnalyticDepth)),
		verdict("b", 1, failOn(evals.DimAnalyticDepth)),
		verdict("c", 1, failOn(evals.DimAnalyticDepth)),
		verdict("d", 1, passOn(evals.DimAnalyticDepth)),
		verdict("q1", 1, passOn(evals.DimAnalyticDepth)),
	}
	confirmations := map[string]string{"c": "yes", "d": "yes"}
	got := validationOf(t, evals.SummariseControls(set, results, confirmations), evals.DimAnalyticDepth)

	byConstruction := sensitivityOn(got, evals.ValidationByConstruction)
	if byConstruction.Controls != 2 || byConstruction.Detected != 2 {
		t.Fatalf("by construction = %d/%d, want 2/2", byConstruction.Detected, byConstruction.Controls)
	}
	confirmed := sensitivityOn(got, evals.ValidationConfirmed)
	if confirmed.Controls != 2 || confirmed.Detected != 1 {
		t.Fatalf("confirmed = %d/%d, want 1/2", confirmed.Detected, confirmed.Controls)
	}
	unreviewed := sensitivityOn(got, evals.ValidationUnreviewed)
	if unreviewed.Controls != 0 {
		t.Fatalf("unreviewed = %d, want 0 when both were confirmed", unreviewed.Controls)
	}
}

// TestSensitivity_rejectedControlsAreExcluded pins that a person saying "no" removes
// the control rather than counting it as a miss.
func TestSensitivity_rejectedControlsAreExcluded(t *testing.T) {
	set := evals.ControlSet{
		Originals: []evals.Answer{{QuestionID: "q1"}},
		Items: []evals.Control{{
			ID: "x", QuestionID: "q1", Kind: evals.ControlNeedsConfirmation,
			Targets: []evals.Dimension{evals.DimSenseAccuracy},
		}},
	}
	results := []evals.ControlResult{
		verdict("x", 1, passOn(evals.DimSenseAccuracy)),
		verdict("q1", 1, passOn(evals.DimSenseAccuracy)),
	}
	got := validationOf(t, evals.SummariseControls(set, results, map[string]string{"x": "no"}),
		evals.DimSenseAccuracy)
	for _, s := range got.Sensitivity {
		if s.Controls != 0 {
			t.Fatalf("%s counted %d control(s) after a rejection", s.Kind, s.Controls)
		}
	}
}

// TestSensitivity_unreviewedIsReportedButNotCounted is the rule that stops an
// unconfirmed rewrite being read as evidence.
func TestSensitivity_unreviewedIsReportedButNotCounted(t *testing.T) {
	set := evals.ControlSet{
		Originals: []evals.Answer{{QuestionID: "q1"}},
		Items: []evals.Control{{
			ID: "x", QuestionID: "q1", Kind: evals.ControlNeedsConfirmation,
			Targets: []evals.Dimension{evals.DimSenseAccuracy},
		}},
	}
	results := []evals.ControlResult{
		verdict("x", 1, failOn(evals.DimSenseAccuracy)),
		verdict("q1", 1, passOn(evals.DimSenseAccuracy)),
	}
	got := validationOf(t, evals.SummariseControls(set, results, nil), evals.DimSenseAccuracy)
	if s := sensitivityOn(got, evals.ValidationUnreviewed); s.Controls != 1 || s.Detected != 1 {
		t.Fatalf("unreviewed = %d/%d, want 1/1", s.Detected, s.Controls)
	}
	if got.Validated() {
		t.Fatal("an unreviewed control validated the dimension")
	}
	if !strings.Contains(got.Status, "need") {
		t.Fatalf("status = %q, want a control-count reason", got.Status)
	}
}

// TestOffTarget_countsOnlyControlsAimedElsewhere is the specificity check: a defect
// in dialectical structure must not fail sense accuracy on the same report.
func TestOffTarget_countsOnlyControlsAimedElsewhere(t *testing.T) {
	set := evals.ControlSet{
		Originals: []evals.Answer{{QuestionID: "q1"}},
		Items: []evals.Control{
			{ID: "stack", QuestionID: "q1", Kind: evals.ControlByConstruction,
				Targets: []evals.Dimension{evals.DimDialecticalStructure}},
			{ID: "label", QuestionID: "q1", Kind: evals.ControlByConstruction,
				Targets: []evals.Dimension{evals.DimAnalyticDepth}},
		},
	}
	results := []evals.ControlResult{
		// The stacking defect also breaks sense accuracy, which it should not.
		verdict("stack", 1, failOn(evals.DimDialecticalStructure), failOn(evals.DimSenseAccuracy)),
		verdict("label", 1, failOn(evals.DimAnalyticDepth), passOn(evals.DimSenseAccuracy)),
		verdict("q1", 1, passOn(evals.DimDialecticalStructure), passOn(evals.DimSenseAccuracy),
			passOn(evals.DimAnalyticDepth)),
	}
	got := validationOf(t, evals.SummariseControls(set, results, nil), evals.DimSenseAccuracy)
	if got.OffTargetControls != 2 {
		t.Fatalf("off-target controls = %d, want the two aimed elsewhere", got.OffTargetControls)
	}
	if got.OffTarget != 0.5 {
		t.Fatalf("off-target rate = %v, want 0.5", got.OffTarget)
	}
	if got.Validated() {
		t.Fatalf("a 0.5 off-target rate validated the dimension: %s", got.Status)
	}
}

// TestOffTarget_excludesExpectedCoFail keeps a legitimate knock-on effect out of the
// specificity figure: stacking legitimately breaks comprehensiveness.
func TestOffTarget_excludesExpectedCoFail(t *testing.T) {
	set := evals.ControlSet{
		Originals: []evals.Answer{{QuestionID: "q1"}},
		Items: []evals.Control{{
			ID: "stack", QuestionID: "q1", Kind: evals.ControlByConstruction,
			Targets:        []evals.Dimension{evals.DimDialecticalStructure},
			ExpectedCoFail: []evals.Dimension{evals.DimComprehensiveness},
		}},
	}
	results := []evals.ControlResult{
		verdict("stack", 1, failOn(evals.DimDialecticalStructure), failOn(evals.DimComprehensiveness)),
		verdict("q1", 1, passOn(evals.DimDialecticalStructure), passOn(evals.DimComprehensiveness)),
	}
	got := validationOf(t, evals.SummariseControls(set, results, nil), evals.DimComprehensiveness)
	if got.OffTargetControls != 0 {
		t.Fatalf("an expected co-failure counted %d off-target control(s)", got.OffTargetControls)
	}
}

// TestValidationStatus_refusesADimensionWithNoVariation is the saturated-metric case
// this whole slice exists for: every control passes, so the dimension cannot fail.
func TestValidationStatus_refusesADimensionWithNoVariation(t *testing.T) {
	set := evals.ControlSet{Originals: []evals.Answer{{QuestionID: "q1"}}}
	var results []evals.ControlResult
	results = append(results, verdict("q1", 1, passOn(evals.DimAnalyticDepth)))
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		set.Items = append(set.Items, evals.Control{
			ID: id, QuestionID: "q1", Kind: evals.ControlByConstruction,
			Targets: []evals.Dimension{evals.DimAnalyticDepth},
		})
		results = append(results, verdict(id, 1, passOn(evals.DimAnalyticDepth)))
	}
	got := validationOf(t, evals.SummariseControls(set, results, nil), evals.DimAnalyticDepth)
	if got.Validated() {
		t.Fatalf("five undetected controls validated the dimension: %s", got.Status)
	}
	if !strings.Contains(got.Status, "sensitivity") {
		t.Fatalf("status = %q, want a sensitivity reason", got.Status)
	}
}

// TestValidationStatus_validatesWhenTheEvidenceHolds runs the whole rule end to end
// with five detected controls, three repeats and no off-target failures.
func TestValidationStatus_validatesWhenTheEvidenceHolds(t *testing.T) {
	set := evals.ControlSet{Originals: []evals.Answer{{QuestionID: "q1"}}}
	var results []evals.ControlResult
	for rep := 1; rep <= 3; rep++ {
		results = append(results, verdict("q1", rep, passOn(evals.DimDialecticalStructure)))
	}
	for i, id := range []string{"a", "b", "c", "d", "e"} {
		set.Items = append(set.Items, evals.Control{
			ID: id, QuestionID: "q1", Kind: evals.ControlByConstruction,
			Targets: []evals.Dimension{evals.DimDialecticalStructure},
		})
		for rep := 1; rep <= 3; rep++ {
			v := failOn(evals.DimDialecticalStructure)
			if i == 4 && rep == 3 {
				// One split in fifteen: still detected by the modal verdict, and the
				// kappa stays high enough.
				v = passOn(evals.DimDialecticalStructure)
			}
			results = append(results, verdict(id, rep, v))
		}
	}
	got := validationOf(t, evals.SummariseControls(set, results, nil), evals.DimDialecticalStructure)
	if !got.Validated() {
		t.Fatalf("expected validation, got %q", got.Status)
	}
	if !got.Stability.Defined {
		t.Fatal("stability kappa is undefined with varying verdicts")
	}
}

// TestRenderControls_isDeterministicAndPrintsTheThresholds pins both the ordering and
// the requirement that a reader can see what the status was judged against.
func TestRenderControls_isDeterministicAndPrintsTheThresholds(t *testing.T) {
	set := evals.ControlSet{
		Originals: []evals.Answer{{QuestionID: "q1"}},
		Items: []evals.Control{{
			ID: "a", QuestionID: "q1", Kind: evals.ControlByConstruction,
			Targets: []evals.Dimension{evals.DimDialecticalStructure},
		}},
	}
	results := []evals.ControlResult{
		verdict("a", 1, failOn(evals.DimDialecticalStructure)),
		verdict("q1", 1, passOn(evals.DimDialecticalStructure)),
	}
	validation := evals.SummariseControls(set, results, nil)
	doc := evals.RenderControls("checks", set, evals.ControlResults{
		Label:      "checks",
		Judge:      evals.JudgeRecord{Provider: "p", Model: "m"},
		Reps:       1,
		Results:    results,
		Validation: validation,
	})
	for _, want := range []string{"provisional", "Dialectical structure", "validated", "unvalidated"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("document does not contain %q:\n%s", want, doc)
		}
	}
	again := evals.RenderControls("checks", set, evals.ControlResults{
		Label: "checks", Judge: evals.JudgeRecord{Provider: "p", Model: "m"}, Reps: 1,
		Results: results, Validation: validation,
	})
	if doc != again {
		t.Fatal("two renders of the same results differ")
	}
}

// TestRenderControlComparison_showsBothSides pins the before-and-after table, which
// is what the keep-or-revert rule reads.
func TestRenderControlComparison_showsBothSides(t *testing.T) {
	sameJudge := evals.JudgeRecord{
		Model: "deepseek-flash", PromptVersions: map[string]string{"eval_judge.prompt": "v9"},
	}
	before := evals.ControlResults{
		Label: "baseline", Judge: sameJudge,
		Validation: []evals.DimensionValidation{{
			Dimension: evals.DimAnalyticDepth, Originals: 1, Passed: 1,
			Sensitivity: []evals.Sensitivity{{
				Kind: evals.ValidationByConstruction, Controls: 5, Detected: 1, Rate: 0.2,
			}},
			Status: "unvalidated: sensitivity 0.20 by construction, 0.00 confirmed",
		}},
	}
	after := evals.ControlResults{
		Label: "checks", Judge: sameJudge,
		Validation: []evals.DimensionValidation{{
			Dimension: evals.DimAnalyticDepth, Originals: 1, Passed: 1,
			Sensitivity: []evals.Sensitivity{{
				Kind: evals.ValidationByConstruction, Controls: 5, Detected: 4, Rate: 0.8,
			}},
			Stability: evals.Kappa{Value: 0.7, Defined: true},
			Status:    "validated",
		}},
	}
	doc := evals.RenderControlComparison("baseline", before, "checks", after)
	for _, want := range []string{"baseline", "checks", "0.20 → 0.80", "validated"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("comparison does not contain %q:\n%s", want, doc)
		}
	}
	if !strings.Contains(doc, "not a reason to revert") {
		t.Fatal("comparison does not warn that a newly failing original is a candidate fault")
	}
	if strings.Contains(doc, "Instrument differs") {
		t.Fatalf("two labels from one instrument were called incomparable:\n%s", doc)
	}
}

// TestRenderControlComparison_refusesTwoDifferentInstruments is the guard on the
// mistake that cost a whole baseline: a comparison across a rubric change presents two
// different measurements as a before-and-after.
func TestRenderControlComparison_refusesTwoDifferentInstruments(t *testing.T) {
	before := evals.ControlResults{
		Label: "baseline",
		Judge: evals.JudgeRecord{Model: "deepseek-flash",
			PromptVersions: map[string]string{"eval_judge.prompt": "v7"}},
		Validation: []evals.DimensionValidation{{
			Dimension: evals.DimDialecticalStructure, Status: "validated",
			Sensitivity: []evals.Sensitivity{{
				Kind: evals.ValidationByConstruction, Controls: 23, Detected: 20, Rate: 0.87,
			}},
			Stability: evals.Kappa{Value: 0.82, Defined: true},
		}},
	}
	after := evals.ControlResults{
		Label: "checks",
		Judge: evals.JudgeRecord{Model: "deepseek-flash",
			PromptVersions: map[string]string{"eval_judge.prompt": "v9"}},
		Validation: []evals.DimensionValidation{{
			Dimension: evals.DimDialecticalStructure, Status: "validated",
			Sensitivity: []evals.Sensitivity{{
				Kind: evals.ValidationByConstruction, Controls: 23, Detected: 15, Rate: 0.65,
			}},
			Stability: evals.Kappa{Value: 0.80, Defined: true},
		}},
	}
	doc := evals.RenderControlComparison("baseline", before, "checks", after)
	if !strings.Contains(doc, "Instrument differs") {
		t.Fatalf("a v7-versus-v9 comparison was presented as comparable:\n%s", doc)
	}
	if !strings.Contains(doc, "eval_judge.prompt is v7 on one label and v9 on the other") {
		t.Fatalf("the comparison does not name the differing prompt:\n%s", doc)
	}
	if !strings.Contains(doc, "not a before-and-after") {
		t.Fatalf("the comparison does not say what the difference means:\n%s", doc)
	}
}

// TestJudgeRecordIncomparable_namesEachKindOfDrift pins the guard's own table, because
// every row there is a way two labels could look comparable and not be.
func TestJudgeRecordIncomparable_namesEachKindOfDrift(t *testing.T) {
	base := evals.JudgeRecord{Model: "m", PromptVersions: map[string]string{"a.prompt": "v1"}}
	tests := []struct {
		name  string
		other evals.JudgeRecord
		want  string
	}{
		{
			name:  "the same instrument",
			other: evals.JudgeRecord{Model: "m", PromptVersions: map[string]string{"a.prompt": "v1"}},
		},
		{
			name:  "a different judge model",
			other: evals.JudgeRecord{Model: "n", PromptVersions: map[string]string{"a.prompt": "v1"}},
			want:  "different models",
		},
		{
			name:  "a different prompt version",
			other: evals.JudgeRecord{Model: "m", PromptVersions: map[string]string{"a.prompt": "v2"}},
			want:  "a.prompt is v1 on one label and v2 on the other",
		},
		{
			name:  "a prompt only one label records",
			other: evals.JudgeRecord{Model: "m", PromptVersions: map[string]string{"b.prompt": "v1"}},
			want:  "only one label records",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := base.Incomparable(tt.other)
			if tt.want == "" {
				if got != "" {
					t.Fatalf("reported %q for two identical instruments", got)
				}
				return
			}
			if !strings.Contains(got, tt.want) {
				t.Fatalf("got %q, want it to name %q", got, tt.want)
			}
		})
	}
}
