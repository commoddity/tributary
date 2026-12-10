package evals_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// labeledResults is a stored label with one validated dimension and one that is not,
// which is the shape the baseline actually had.
func labeledResults() evals.ControlResults {
	return evals.ControlResults{
		Label: "baseline",
		Judge: evals.JudgeRecord{
			Provider:       "deepseek",
			Model:          "deepseek-flash",
			PromptVersions: map[string]string{"eval_judge.prompt": "v7"},
		},
		Reps: 3,
		Validation: []evals.DimensionValidation{
			{
				Dimension: evals.DimDialecticalStructure, Originals: 14, Passed: 14,
				Status: "validated",
				Sensitivity: []evals.Sensitivity{{
					// The real figure: 20 of 23 controls. Stored unrounded so the
					// rounding rule has something to do.
					Kind: evals.ValidationByConstruction, Controls: 23, Detected: 20,
					Rate: 0.8695652173913043,
				}},
				Stability: evals.Kappa{Value: 0.8214285714285714, Defined: true},
				OffTarget: 0.07462686567164178,
			},
			{
				Dimension: evals.DimSenseAccuracy, Originals: 14, Passed: 14,
				Status: "validated",
				Sensitivity: []evals.Sensitivity{{
					Kind: evals.ValidationConfirmed, Controls: 5, Detected: 4, Rate: 0.80,
				}},
				Stability: evals.Kappa{Value: 0.74, Defined: true},
				OffTarget: 0.02,
			},
			{
				Dimension: evals.DimAnalyticDepth, Originals: 14, Passed: 14,
				Status: "unvalidated: sensitivity 0.00 by construction, 0.00 confirmed",
				Sensitivity: []evals.Sensitivity{{
					Kind: evals.ValidationConfirmed, Controls: 6, Detected: 0, Rate: 0,
				}},
				Stability: evals.Kappa{Value: 0.89, Defined: true},
				OffTarget: 0.06,
			},
			{
				Dimension: evals.DimCitationMechanics, Originals: 14, Passed: 14,
				Status:    "unvalidated: 0 by-construction and 0 confirmed control(s), need 5",
				Stability: evals.Kappa{Defined: false},
			},
		},
	}
}

// TestFloorFromLabel_derivesTheRecordFromTheStoredValidation is the property that
// stops the file becoming a memory: every figure comes from the label.
func TestFloorFromLabel_derivesTheRecordFromTheStoredValidation(t *testing.T) {
	f, err := evals.FloorFromLabel("baseline", labeledResults())
	if err != nil {
		t.Fatalf("FloorFromLabel: %v", err)
	}
	if err := f.Validate(); err != nil {
		t.Fatalf("the derived floor does not validate: %v", err)
	}
	if f.Instrument.JudgeModel != "deepseek-flash" {
		t.Fatalf("judge model = %q", f.Instrument.JudgeModel)
	}
	if f.Instrument.PromptVersions["eval_judge.prompt"] != "v7" {
		t.Fatalf("prompt versions = %v", f.Instrument.PromptVersions)
	}

	dialectical, ok := f.Dimension(evals.DimDialecticalStructure)
	if !ok {
		t.Fatal("dialectical structure is missing")
	}
	if dialectical.Instrument.Sensitivity != 0.87 {
		t.Fatalf("sensitivity = %v, want 0.87", dialectical.Instrument.Sensitivity)
	}
	if dialectical.Instrument.MinSensitivity == nil || *dialectical.Instrument.MinSensitivity != 0.87 {
		t.Fatalf("floor = %v, want the measured 0.87", dialectical.Instrument.MinSensitivity)
	}
	if dialectical.Label != "baseline" {
		t.Fatalf("label = %q", dialectical.Label)
	}
	// The product figure is the share of originals that passed.
	if dialectical.Product == nil || dialectical.Product.PassRate != 1.0 || dialectical.Product.Answers != 14 {
		t.Fatalf("product = %+v, want 1.00 of 14", dialectical.Product)
	}
}

// TestFloorFromLabel_neverSetsAFloorOnAnUnvalidatedDimension is the analytic-depth
// rule: recording 0.00 as a floor would say "falling below zero is a regression",
// which is a decorative number.
func TestFloorFromLabel_neverSetsAFloorOnAnUnvalidatedDimension(t *testing.T) {
	f, err := evals.FloorFromLabel("baseline", labeledResults())
	if err != nil {
		t.Fatalf("FloorFromLabel: %v", err)
	}
	for _, d := range []evals.Dimension{evals.DimAnalyticDepth, evals.DimCitationMechanics} {
		got, ok := f.Dimension(d)
		if !ok {
			t.Fatalf("%s is missing", d)
		}
		if got.Instrument.MinSensitivity != nil {
			t.Fatalf("%s has a floor of %v, want none", d, *got.Instrument.MinSensitivity)
		}
		if got.Instrument.Sensitivity != 0 {
			t.Fatalf("%s sensitivity = %v, want the recorded 0", d, got.Instrument.Sensitivity)
		}
	}
}

// TestFloorFromLabel_refusesALabelMissingAKeyDimension stops a partial record.
func TestFloorFromLabel_refusesALabelMissingAKeyDimension(t *testing.T) {
	results := labeledResults()
	results.Validation = results.Validation[:2]
	if _, err := evals.FloorFromLabel("baseline", results); err == nil {
		t.Fatal("a label missing two key dimensions was recorded")
	}
}

// TestWithTarget_setsOneTargetAndReplacesAnExistingOne keeps the record from arguing
// with itself.
func TestWithTarget_setsOneTargetAndReplacesAnExistingOne(t *testing.T) {
	f, err := evals.FloorFromLabel("baseline", labeledResults())
	if err != nil {
		t.Fatalf("FloorFromLabel: %v", err)
	}
	got := evals.WithTarget(f, evals.DimDialecticalStructure, 0.95)
	d, _ := got.Dimension(evals.DimDialecticalStructure)
	if d.Target == nil || d.Target.Sensitivity != 0.95 {
		t.Fatalf("target = %+v, want 0.95", d.Target)
	}
	// A second call replaces rather than appends.
	got = evals.WithTarget(got, evals.DimDialecticalStructure, 0.97)
	d, _ = got.Dimension(evals.DimDialecticalStructure)
	if d.Target.Sensitivity != 0.97 {
		t.Fatalf("target = %v, want the replacement 0.97", d.Target.Sensitivity)
	}
	// Other dimensions are untouched.
	other, _ := got.Dimension(evals.DimSenseAccuracy)
	if other.Target != nil {
		t.Fatalf("sense accuracy gained a target: %+v", other.Target)
	}
}

// TestCarryForward_keepsTheGoalsARecordWouldOtherwiseDelete is the guard on a routine
// re-record: the figures come from the label, but the target and its note are a
// person's judgement and must survive.
func TestCarryForward_keepsTheGoalsARecordWouldOtherwiseDelete(t *testing.T) {
	previous, err := evals.FloorFromLabel("baseline", labeledResults())
	if err != nil {
		t.Fatalf("FloorFromLabel: %v", err)
	}
	previous = evals.WithTarget(previous, evals.DimDialecticalStructure, 0.95)
	previous = evals.WithTarget(previous, evals.DimAnalyticDepth, 0.80)
	for i := range previous.Dimensions {
		if previous.Dimensions[i].Dimension == evals.DimDialecticalStructure {
			previous.Dimensions[i].Target.Note = "tighten DS-F2"
		}
		if previous.Dimensions[i].Product != nil {
			previous.Dimensions[i].Product.Note = "saturated under v7"
		}
	}

	// A fresh label re-derives the figures and knows nothing about the goals.
	fresh, err := evals.FloorFromLabel("split", labeledResults())
	if err != nil {
		t.Fatalf("FloorFromLabel: %v", err)
	}
	merged := evals.CarryForward(previous, fresh)

	dialectical, _ := merged.Dimension(evals.DimDialecticalStructure)
	if dialectical.Target == nil || dialectical.Target.Sensitivity != 0.95 {
		t.Fatalf("target was lost: %+v", dialectical.Target)
	}
	if dialectical.Target.Note != "tighten DS-F2" {
		t.Fatalf("target note was lost: %q", dialectical.Target.Note)
	}
	if dialectical.Product == nil || dialectical.Product.Note != "saturated under v7" {
		t.Fatalf("product note was lost: %+v", dialectical.Product)
	}
	// The figures themselves must come from the new label, not the old one.
	if dialectical.Label != "split" {
		t.Fatalf("label = %q, want the new one", dialectical.Label)
	}
	// An explicit target on the new record wins, so CarryForward cannot overwrite a
	// deliberate change.
	fresh = evals.WithTarget(fresh, evals.DimDialecticalStructure, 0.99)
	merged = evals.CarryForward(previous, fresh)
	dialectical, _ = merged.Dimension(evals.DimDialecticalStructure)
	if dialectical.Target.Sensitivity != 0.99 {
		t.Fatalf("an explicit target was overwritten: %v", dialectical.Target.Sensitivity)
	}
}

// TestFloorFromLabel_roundsToThePrecisionTheFileSpeaksIn keeps a re-record from writing
// twenty decimal places for a ratio of small integers.
func TestFloorFromLabel_roundsToThePrecisionTheFileSpeaksIn(t *testing.T) {
	f, err := evals.FloorFromLabel("baseline", labeledResults())
	if err != nil {
		t.Fatalf("FloorFromLabel: %v", err)
	}
	d, _ := f.Dimension(evals.DimDialecticalStructure)
	// 20 of 23 controls is 0.8695652... and the file records 0.87.
	if d.Instrument.Sensitivity != 0.87 {
		t.Fatalf("sensitivity = %v, want 0.87", d.Instrument.Sensitivity)
	}
	if d.Instrument.MinSensitivity == nil || *d.Instrument.MinSensitivity != 0.87 {
		t.Fatalf("floor = %v, want 0.87", d.Instrument.MinSensitivity)
	}
	if d.Instrument.OffTarget != 0.07 {
		t.Fatalf("off-target = %v, want 0.07", d.Instrument.OffTarget)
	}
}

// TestRefuseLoweredFloors_catchesASmallerClaim pins the guard on the one command that
// can quietly make the record easier to satisfy.
func TestRefuseLoweredFloors_catchesASmallerClaim(t *testing.T) {
	before, err := evals.FloorFromLabel("baseline", labeledResults())
	if err != nil {
		t.Fatalf("FloorFromLabel: %v", err)
	}

	lowered := before
	lowered.Dimensions = append([]evals.FloorDimension(nil), before.Dimensions...)
	smaller := 0.50
	for i := range lowered.Dimensions {
		if lowered.Dimensions[i].Dimension == evals.DimDialecticalStructure {
			lowered.Dimensions[i].Instrument.MinSensitivity = &smaller
		}
	}
	if err := evals.RefuseLoweredFloors(before, lowered); err == nil {
		t.Fatal("a lowered floor was accepted")
	} else if !strings.Contains(err.Error(), "dialectical_structure") {
		t.Fatalf("error does not name the dimension: %v", err)
	}

	// Removing the floor entirely is also a smaller claim.
	removed := before
	removed.Dimensions = append([]evals.FloorDimension(nil), before.Dimensions...)
	for i := range removed.Dimensions {
		if removed.Dimensions[i].Dimension == evals.DimDialecticalStructure {
			removed.Dimensions[i].Instrument.MinSensitivity = nil
		}
	}
	if err := evals.RefuseLoweredFloors(before, removed); err == nil {
		t.Fatal("removing a floor was accepted")
	}

	// Raising it is the point, and must pass.
	raised := before
	raised.Dimensions = append([]evals.FloorDimension(nil), before.Dimensions...)
	higher := 0.95
	for i := range raised.Dimensions {
		if raised.Dimensions[i].Dimension == evals.DimDialecticalStructure {
			raised.Dimensions[i].Instrument.MinSensitivity = &higher
		}
	}
	if err := evals.RefuseLoweredFloors(before, raised); err != nil {
		t.Fatalf("raising a floor was refused: %v", err)
	}
}

// TestReadReportDimensionRates_readsTheProductTrack pins that the product figure comes
// from the answers, so a stored comparison's person-agreement column is not mistaken
// for a pass rate.
func TestReadReportDimensionRates_readsTheProductTrack(t *testing.T) {
	rep := evals.Report{
		Set: "neutral",
		Questions: []evals.Answer{
			{QuestionID: "q1", Judgement: evals.Judgement{Verdicts: []evals.Verdict{
				{Dimension: evals.DimDialecticalStructure, Pass: true, Note: "n"},
				{Dimension: evals.DimAnalyticDepth, Pass: false, Note: "n"},
			}}},
			{QuestionID: "q2", Judgement: evals.Judgement{Verdicts: []evals.Verdict{
				{Dimension: evals.DimDialecticalStructure, Pass: false, Note: "n"},
				{Dimension: evals.DimAnalyticDepth, Pass: false, Note: "n"},
			}}},
			// A failed judge call contributes nothing, so it cannot inflate a rate.
			{QuestionID: "q3", Err: "judge failed"},
		},
	}
	rep.Finish()
	dir := t.TempDir()
	path := filepath.Join(dir, "report.json")
	if err := rep.Write(dir); err != nil {
		t.Fatalf("write report: %v", err)
	}
	_ = path
	rates, err := evals.ReadReportDimensionRates(filepath.Join(dir, "report.json"))
	if err != nil {
		t.Fatalf("ReadReportDimensionRates: %v", err)
	}
	dialectical := rates[evals.DimDialecticalStructure]
	if dialectical.Rate != 0.5 || dialectical.Rated != 2 {
		t.Fatalf("dialectical = %+v, want 0.50 of 2", dialectical)
	}
	if rates[evals.DimAnalyticDepth].Rate != 0 {
		t.Fatalf("analytic depth = %+v, want 0", rates[evals.DimAnalyticDepth])
	}
}

// TestReadReportDimensionRates_refusesAReportWithNoJudgedAnswers keeps a missing
// measurement from reading as a perfect one.
func TestReadReportDimensionRates_refusesAReportWithNoJudgedAnswers(t *testing.T) {
	dir := t.TempDir()
	rep := evals.Report{Set: "neutral", Questions: []evals.Answer{{QuestionID: "q1", Err: "judge failed"}}}
	if err := rep.Write(dir); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := evals.ReadReportDimensionRates(filepath.Join(dir, "report.json")); err == nil {
		t.Fatal("a report with no judged answers produced a rate")
	}
}

// TestFloorFromLabel_ignoresAMissingReportFile keeps the CLI path honest about a file
// it cannot read.
func TestFloorFromLabel_ignoresAMissingReportFile(t *testing.T) {
	if _, err := evals.ReadReportDimensionRates(filepath.Join(t.TempDir(), "absent.json")); err == nil {
		t.Fatal("a missing report produced a rate")
	}
	if _, err := os.Stat(filepath.Join(t.TempDir(), "absent.json")); !os.IsNotExist(err) {
		t.Fatal("unreachable")
	}
}
