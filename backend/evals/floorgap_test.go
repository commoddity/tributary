package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// gapSet is two by-construction controls aimed at dialectical structure, plus one
// aimed elsewhere, so the gap has something to include and something to ignore.
func gapSet() evals.ControlSet {
	return evals.ControlSet{
		Originals: []evals.Answer{{QuestionID: "q1"}},
		Items: []evals.Control{
			{ID: "a/stack_by_source", QuestionID: "q1", Transform: evals.TransformStackBySource,
				Kind: evals.ControlByConstruction, Targets: []evals.Dimension{evals.DimDialecticalStructure}},
			{ID: "b/decide_contradiction", QuestionID: "q1", Transform: evals.TransformDecideContradiction,
				Kind: evals.ControlByConstruction, Targets: []evals.Dimension{evals.DimDialecticalStructure}},
			{ID: "c/misattribute", QuestionID: "q1", Transform: evals.TransformMisattributeCitation,
				Kind: evals.ControlByConstruction, Targets: []evals.Dimension{evals.DimAttributionCorrectness}},
		},
	}
}

// gapResults is one label where the judge caught the stacking control and missed the
// contradiction control, recording DS-F2 as absent.
func gapResults() evals.ControlResults {
	check := func(id string, present bool) evals.CheckResult {
		return evals.CheckResult{ID: id, Present: present}
	}
	dialectical := func(pass bool, checks ...evals.CheckResult) evals.Verdict {
		return evals.Verdict{Dimension: evals.DimDialecticalStructure, Pass: pass, Note: "n", Checks: checks}
	}
	return evals.ControlResults{
		Label: "split",
		Judge: evals.JudgeRecord{
			Model: "deepseek-flash", PromptVersions: map[string]string{"eval_judge.prompt": "v10"},
		},
		Reps: 3,
		Results: []evals.ControlResult{
			// Caught on every repeat.
			{ItemID: "a/stack_by_source", Rep: 1, Judgement: evals.Judgement{Verdicts: []evals.Verdict{
				dialectical(false, check("DS-F1", true), check("DS-F2", false))}}},
			{ItemID: "a/stack_by_source", Rep: 2, Judgement: evals.Judgement{Verdicts: []evals.Verdict{
				dialectical(false, check("DS-F1", true), check("DS-F2", false))}}},
			{ItemID: "a/stack_by_source", Rep: 3, Judgement: evals.Judgement{Verdicts: []evals.Verdict{
				dialectical(false, check("DS-F1", true), check("DS-F2", false))}}},
			// Missed on every repeat, and DS-F2 recorded absent each time.
			{ItemID: "b/decide_contradiction", Rep: 1, Judgement: evals.Judgement{Verdicts: []evals.Verdict{
				dialectical(true, check("DS-F1", false), check("DS-F2", false))}}},
			{ItemID: "b/decide_contradiction", Rep: 2, Judgement: evals.Judgement{Verdicts: []evals.Verdict{
				dialectical(true, check("DS-F1", false), check("DS-F2", false))}}},
			{ItemID: "b/decide_contradiction", Rep: 3, Judgement: evals.Judgement{Verdicts: []evals.Verdict{
				dialectical(true, check("DS-F1", false), check("DS-F2", false))}}},
		},
		Validation: []evals.DimensionValidation{{
			Dimension: evals.DimDialecticalStructure, Status: "validated",
			Sensitivity: []evals.Sensitivity{{
				Kind: evals.ValidationByConstruction, Controls: 2, Detected: 1, Rate: 0.5,
			}},
		}},
	}
}

// TestGap_listsOnlyTheControlsThatSlipped pins the core of the tool: it names the
// transformation that was missed, not the ones the judge caught and not the controls
// aimed at another dimension.
func TestGap_listsOnlyTheControlsThatSlipped(t *testing.T) {
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	got := f.Gap(gapSet(), gapResults(), nil, evals.DimDialecticalStructure)
	if got.Controls != 2 {
		t.Fatalf("controls = %d, want the two aimed at dialectical structure", got.Controls)
	}
	if got.Detected != 1 {
		t.Fatalf("detected = %d, want 1", got.Detected)
	}
	if len(got.Items) != 1 {
		t.Fatalf("items = %d, want the one missed control", len(got.Items))
	}
	item := got.Items[0]
	if item.Transform != evals.TransformDecideContradiction {
		t.Fatalf("transform = %q, want %q", item.Transform, evals.TransformDecideContradiction)
	}
	if item.ExpectedCheck != "DS-F2" {
		t.Fatalf("expected check = %q, want DS-F2", item.ExpectedCheck)
	}
	// DS-F1 was also recorded absent, because this report is honestly not stacked.
	// Both are kept, so a reader can see the judge was right about the other check.
	if len(item.MissedChecks) != 2 {
		t.Fatalf("missed checks = %v, want DS-F1 and DS-F2 recorded", item.MissedChecks)
	}
	if got.Measured != 0.5 {
		t.Fatalf("measured = %v, want 0.5", got.Measured)
	}
	if got.Target == nil || *got.Target != 0.95 {
		t.Fatalf("target = %v, want 0.95", got.Target)
	}
}

// TestGap_excludesControlsAimedElsewhere is the off-target guard: a citation defect
// must not appear as a dialectical miss.
func TestGap_excludesControlsAimedElsewhere(t *testing.T) {
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	got := f.Gap(gapSet(), gapResults(), nil, evals.DimDialecticalStructure)
	for _, item := range got.Items {
		if item.Transform == evals.TransformMisattributeCitation {
			t.Fatal("a citation control appeared in the dialectical gap")
		}
	}
}

// TestGap_excludesUnreviewedRewrites stops a generated control nobody confirmed from
// being listed as a defect the judge should have caught.
func TestGap_excludesUnreviewedRewrites(t *testing.T) {
	set := gapSet()
	set.Items = append(set.Items, evals.Control{
		ID: "d/label_only", QuestionID: "q1", Transform: evals.TransformLabelOnly,
		Kind:    evals.ControlNeedsConfirmation,
		Targets: []evals.Dimension{evals.DimDialecticalStructure},
	})
	results := gapResults()
	results.Results = append(results.Results, evals.ControlResult{
		ItemID: "d/label_only", Rep: 1,
		Judgement: evals.Judgement{Verdicts: []evals.Verdict{
			{Dimension: evals.DimDialecticalStructure, Pass: true, Note: "n"},
		}},
	})
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	// No confirmations: the rewrite is unreviewed, so it is not evidence.
	got := f.Gap(set, results, nil, evals.DimDialecticalStructure)
	for _, item := range got.Items {
		if item.Transform == evals.TransformLabelOnly {
			t.Fatal("an unreviewed rewrite was listed as a miss")
		}
	}
	// Confirmed, it becomes evidence and is listed.
	confirmed := f.Gap(set, results, map[string]string{"d/label_only": "yes"}, evals.DimDialecticalStructure)
	var found bool
	for _, item := range confirmed.Items {
		if item.Transform == evals.TransformLabelOnly {
			found = true
			if item.Kind != evals.ValidationConfirmed {
				t.Fatalf("kind = %q, want confirmed", item.Kind)
			}
		}
	}
	if !found {
		t.Fatal("a confirmed rewrite that was missed was not listed")
	}
}

// TestGap_marksAnUnvalidatedDimensionBlocked is the analytic-depth case: its misses
// are diagnostic, not a to-do list, and the render must say so.
func TestGap_marksAnUnvalidatedDimensionBlocked(t *testing.T) {
	set := evals.ControlSet{
		Originals: []evals.Answer{{QuestionID: "q1"}},
		Items: []evals.Control{{
			ID: "a/label_only", QuestionID: "q1", Transform: evals.TransformLabelOnly,
			Kind: evals.ControlByConstruction, Targets: []evals.Dimension{evals.DimAnalyticDepth},
		}},
	}
	results := evals.ControlResults{
		Reps: 1,
		Results: []evals.ControlResult{{
			ItemID: "a/label_only", Rep: 1,
			Judgement: evals.Judgement{Verdicts: []evals.Verdict{
				{Dimension: evals.DimAnalyticDepth, Pass: true, Note: "n",
					Checks: []evals.CheckResult{{ID: "AD-F1", Present: false}}},
			}},
		}},
		Validation: []evals.DimensionValidation{{
			Dimension: evals.DimAnalyticDepth,
			Status:    "unvalidated: sensitivity 0.00 by construction, 0.00 confirmed",
			Sensitivity: []evals.Sensitivity{{
				Kind: evals.ValidationByConstruction, Controls: 1, Detected: 0, Rate: 0,
			}},
		}},
	}
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	got := f.Gap(set, results, nil, evals.DimAnalyticDepth)
	if !got.Blocked {
		t.Fatal("an unvalidated dimension was not marked blocked")
	}
	doc := evals.RenderGap(got)
	if !strings.Contains(doc, "BLOCKED") {
		t.Fatalf("render does not say the dimension is blocked:\n%s", doc)
	}
	if !strings.Contains(doc, "diagnostic") {
		t.Fatalf("render does not say the misses are diagnostic:\n%s", doc)
	}
}

// TestRenderGap_namesTheChecksToEdit is the whole point of the tool: the output has
// to name a check id, or it is just a complaint.
func TestRenderGap_namesTheChecksToEdit(t *testing.T) {
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	got := f.Gap(gapSet(), gapResults(), nil, evals.DimDialecticalStructure)
	doc := evals.RenderGap(got)
	for _, want := range []string{
		"dialectical_structure",
		"0.50 measured",
		"0.95 target",
		"decide_contradiction",
		"reps: pass, pass, pass",
		"DS-F2",
		"shortest path to the target",
	} {
		if !strings.Contains(doc, want) {
			t.Fatalf("gap does not contain %q:\n%s", want, doc)
		}
	}
}

// TestRenderGap_saysWhenNoLabelCarriesCheckEvidence keeps the output honest for the
// baseline: v7 had no checks, so the tool must not imply it has a per-check target.
func TestRenderGap_saysWhenNoLabelCarriesCheckEvidence(t *testing.T) {
	set := evals.ControlSet{
		Originals: []evals.Answer{{QuestionID: "q1"}},
		Items: []evals.Control{{
			ID: "a/stack_by_source", QuestionID: "q1", Transform: evals.TransformStackBySource,
			Kind: evals.ControlByConstruction, Targets: []evals.Dimension{evals.DimDialecticalStructure},
		}},
	}
	results := evals.ControlResults{
		Reps: 1,
		Results: []evals.ControlResult{{
			ItemID: "a/stack_by_source", Rep: 1,
			Judgement: evals.Judgement{Verdicts: []evals.Verdict{
				// A v7 verdict: pass/fail with no checks.
				{Dimension: evals.DimDialecticalStructure, Pass: true, Note: "n"},
			}},
		}},
		Validation: []evals.DimensionValidation{{
			Dimension: evals.DimDialecticalStructure, Status: "validated",
			Sensitivity: []evals.Sensitivity{{
				Kind: evals.ValidationByConstruction, Controls: 1, Detected: 0, Rate: 0,
			}},
		}},
	}
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	doc := evals.RenderGap(f.Gap(set, results, nil, evals.DimDialecticalStructure))
	if !strings.Contains(doc, "no per-check evidence") {
		t.Fatalf("render pretends to have check evidence:\n%s", doc)
	}
}
