package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// validFloorYAML is a floor that must parse: every key dimension present, one floor
// on a validated dimension, one deliberately without.
func validFloorYAML() string {
	return `version: 1
recorded_at: "2026-12-10T01:24:00Z"
instrument:
  judge_provider: deepseek
  judge_model: deepseek-flash
  prompt_versions:
    eval_judge.prompt: v10
dimensions:
  - dimension: dialectical_structure
    label: baseline
    instrument:
      sensitivity: 0.87
      min_sensitivity: 0.80
      stability_kappa: 0.82
      off_target: 0.07
      status: validated
    target:
      sensitivity: 0.95
      note: "nine of eleven controls caught"
  - dimension: sense_accuracy
    label: baseline
    instrument:
      sensitivity: 0.80
      min_sensitivity: 0.75
      stability_kappa: 0.74
      off_target: 0.02
      status: validated
  - dimension: analytic_depth
    label: baseline
    instrument:
      sensitivity: 0.00
      min_sensitivity: null
      stability_kappa: 0.89
      off_target: 0.06
      status: "unvalidated: sensitivity 0.00 by construction, 0.00 confirmed"
    target:
      sensitivity: 0.80
      note: "blocked"
  - dimension: citation_mechanics
    label: baseline
    instrument:
      sensitivity: 1.00
      min_sensitivity: 1.00
      stability_kappa: 1.00
      off_target: 0.00
      status: validated
`
}

// TestKeyDimensions_coversTheFourTheProductRestsOn pins the set. A dimension lost
// from here would stop being watched without anyone deciding to stop.
func TestKeyDimensions_coversTheFourTheProductRestsOn(t *testing.T) {
	want := []evals.Dimension{
		evals.DimDialecticalStructure,
		evals.DimSenseAccuracy,
		evals.DimAnalyticDepth,
		evals.DimCitationMechanics,
	}
	if len(evals.KeyDimensions) != len(want) {
		t.Fatalf("KeyDimensions = %v, want %v", evals.KeyDimensions, want)
	}
	for i := range want {
		if evals.KeyDimensions[i] != want[i] {
			t.Fatalf("KeyDimensions = %v, want %v", evals.KeyDimensions, want)
		}
		if !evals.IsKeyDimension(want[i]) {
			t.Fatalf("%s is not reported as a key dimension", want[i])
		}
	}
	if evals.IsKeyDimension(evals.DimFaithfulness) {
		t.Fatal("faithfulness was reported as a key dimension")
	}
}

// TestParseFloor_acceptsAWellFormedRecord pins the shape.
func TestParseFloor_acceptsAWellFormedRecord(t *testing.T) {
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	if len(f.Dimensions) != 4 {
		t.Fatalf("dimensions = %d, want 4", len(f.Dimensions))
	}
	d, ok := f.Dimension(evals.DimDialecticalStructure)
	if !ok {
		t.Fatal("dialectical structure is missing")
	}
	if d.Instrument.MinSensitivity == nil || *d.Instrument.MinSensitivity != 0.80 {
		t.Fatalf("floor = %v, want 0.80", d.Instrument.MinSensitivity)
	}
	if d.Target == nil || d.Target.Sensitivity != 0.95 {
		t.Fatalf("target = %v, want 0.95", d.Target)
	}
	// Analytic depth states "no floor" rather than a floor of zero.
	depth, _ := f.Dimension(evals.DimAnalyticDepth)
	if depth.Instrument.MinSensitivity != nil {
		t.Fatalf("analytic depth has a floor of %v, want none", *depth.Instrument.MinSensitivity)
	}
}

// TestFloorValidate_refusesEveryWayTheFileCouldLie is the heart of the file: each row
// is a mistake that would turn the record into a wish.
func TestFloorValidate_refusesEveryWayTheFileCouldLie(t *testing.T) {
	tests := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "an unsupported version",
			yaml: strings.Replace(validFloorYAML(), "version: 1", "version: 2", 1),
			want: "version 2 is not supported",
		},
		{
			name: "no recorded_at",
			yaml: strings.Replace(validFloorYAML(), `recorded_at: "2026-12-10T01:24:00Z"`, `recorded_at: ""`, 1),
			want: "no recorded_at",
		},
		{
			name: "a floor on an unvalidated instrument",
			yaml: strings.Replace(validFloorYAML(),
				"      min_sensitivity: null\n      stability_kappa: 0.89",
				"      min_sensitivity: 0.50\n      stability_kappa: 0.89", 1),
			want: "unvalidated instrument",
		},
		{
			name: "a floor above the figure it came from",
			yaml: strings.Replace(validFloorYAML(), "min_sensitivity: 0.80", "min_sensitivity: 0.95", 1),
			want: "above its recorded sensitivity",
		},
		{
			name: "a target below its floor",
			yaml: strings.Replace(validFloorYAML(),
				"    target:\n      sensitivity: 0.95",
				"    target:\n      sensitivity: 0.70", 1),
			want: "below its floor",
		},
		{
			name: "a key dimension missing",
			yaml: `version: 1
recorded_at: "2026-12-10T01:24:00Z"
instrument:
  judge_provider: deepseek
  judge_model: deepseek-flash
dimensions:
  - dimension: dialectical_structure
    label: baseline
    instrument:
      sensitivity: 0.87
      min_sensitivity: 0.80
      stability_kappa: 0.82
      off_target: 0.07
      status: validated
`,
			want: "missing from the floor",
		},
		{
			name: "a dimension recorded twice",
			yaml: strings.Replace(validFloorYAML(), "dimension: sense_accuracy", "dimension: dialectical_structure", 1),
			want: "records",
		},
		{
			name: "no label to re-derive from",
			yaml: strings.Replace(validFloorYAML(), "    label: baseline\n    instrument:\n      sensitivity: 0.87",
				`    label: ""`+"\n    instrument:\n      sensitivity: 0.87", 1),
			want: "names no label",
		},
		{
			name: "an unknown dimension",
			yaml: strings.Replace(validFloorYAML(), "dimension: sense_accuracy", "dimension: vibes", 1),
			want: "unknown dimension",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := evals.ParseFloor([]byte(tt.yaml))
			if err == nil {
				t.Fatal("a lying floor was accepted")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to name %q", err, tt.want)
			}
		})
	}
}

// TestFloorCheck_states pins the five states and what each means.
func TestFloorCheck_states(t *testing.T) {
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	matching := evals.JudgeRecord{
		Provider:       "deepseek",
		Model:          "deepseek-flash",
		PromptVersions: map[string]string{"eval_judge.prompt": "v10"},
	}
	// validation builds one dimension's measured figures.
	validation := func(d evals.Dimension, byConstruction, detected float64) evals.DimensionValidation {
		v := evals.DimensionValidation{
			Dimension: d, Status: "validated",
			Stability: evals.Kappa{Value: 0.8, Defined: true},
			Sensitivity: []evals.Sensitivity{{
				Kind: evals.ValidationByConstruction, Controls: 10, Detected: int(detected * 10), Rate: byConstruction,
			}},
		}
		return v
	}

	tests := []struct {
		name     string
		judge    evals.JudgeRecord
		measured []evals.DimensionValidation
		want     map[evals.Dimension]evals.FloorState
	}{
		{
			name:  "every figure at or above its floor",
			judge: matching,
			measured: []evals.DimensionValidation{
				validation(evals.DimDialecticalStructure, 0.87, 0.87),
				validation(evals.DimSenseAccuracy, 0.85, 0.85),
				validation(evals.DimAnalyticDepth, 0.00, 0.00),
				validation(evals.DimCitationMechanics, 1.00, 1.00),
			},
			want: map[evals.Dimension]evals.FloorState{
				evals.DimDialecticalStructure: evals.FloorMet,
				evals.DimSenseAccuracy:        evals.FloorMet,
				evals.DimAnalyticDepth:        evals.FloorNone,
				evals.DimCitationMechanics:    evals.FloorMet,
			},
		},
		{
			name:  "a figure below its floor regresses",
			judge: matching,
			measured: []evals.DimensionValidation{
				validation(evals.DimDialecticalStructure, 0.50, 0.50),
				validation(evals.DimSenseAccuracy, 0.85, 0.85),
				validation(evals.DimAnalyticDepth, 0.00, 0.00),
				validation(evals.DimCitationMechanics, 1.00, 1.00),
			},
			want: map[evals.Dimension]evals.FloorState{
				evals.DimDialecticalStructure: evals.FloorRegressed,
				evals.DimSenseAccuracy:        evals.FloorMet,
				evals.DimAnalyticDepth:        evals.FloorNone,
				evals.DimCitationMechanics:    evals.FloorMet,
			},
		},
		{
			name:  "a different judge model is drift, not a regression",
			judge: evals.JudgeRecord{Model: "another-model", PromptVersions: map[string]string{"eval_judge.prompt": "v10"}},
			measured: []evals.DimensionValidation{
				validation(evals.DimDialecticalStructure, 0.50, 0.50),
			},
			want: map[evals.Dimension]evals.FloorState{
				evals.DimDialecticalStructure: evals.FloorInstrumentDrift,
				evals.DimSenseAccuracy:        evals.FloorInstrumentDrift,
				evals.DimAnalyticDepth:        evals.FloorNone,
				evals.DimCitationMechanics:    evals.FloorInstrumentDrift,
			},
		},
		{
			name:  "a different prompt version is drift",
			judge: evals.JudgeRecord{Model: "deepseek-flash", PromptVersions: map[string]string{"eval_judge.prompt": "v11"}},
			measured: []evals.DimensionValidation{
				validation(evals.DimDialecticalStructure, 0.87, 0.87),
			},
			want: map[evals.Dimension]evals.FloorState{
				evals.DimDialecticalStructure: evals.FloorInstrumentDrift,
				evals.DimSenseAccuracy:        evals.FloorInstrumentDrift,
				evals.DimAnalyticDepth:        evals.FloorNone,
				evals.DimCitationMechanics:    evals.FloorInstrumentDrift,
			},
		},
		{
			name:     "a dimension with no figure is unmeasured, never a pass",
			judge:    matching,
			measured: nil,
			want: map[evals.Dimension]evals.FloorState{
				evals.DimDialecticalStructure: evals.FloorUnmeasured,
				evals.DimSenseAccuracy:        evals.FloorUnmeasured,
				evals.DimAnalyticDepth:        evals.FloorNone,
				evals.DimCitationMechanics:    evals.FloorUnmeasured,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := f.Check(evals.FloorCheckRequest{Label: "split", Judge: tt.judge, Validation: tt.measured})
			if len(report.Verdicts) != len(evals.KeyDimensions) {
				t.Fatalf("verdicts = %d, want one per key dimension", len(report.Verdicts))
			}
			for _, v := range report.Verdicts {
				want, ok := tt.want[v.Dimension]
				if !ok {
					t.Fatalf("no expectation for %s", v.Dimension)
				}
				if v.State != want {
					t.Fatalf("%s: state = %q, want %q (%s)", v.Dimension, v.State, want, v.Detail)
				}
			}
		})
	}
}

// TestFloorCheck_onlyRegressionAndDriftFail pins the exit-code rule: an unvalidated
// dimension should not fail every check, but it must be visible.
func TestFloorCheck_onlyRegressionAndDriftFail(t *testing.T) {
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	matching := evals.JudgeRecord{Model: "deepseek-flash", PromptVersions: map[string]string{"eval_judge.prompt": "v10"}}

	passing := f.Check(evals.FloorCheckRequest{Label: "split", Judge: matching, Validation: nil})
	if passing.Fails() {
		t.Fatalf("an unmeasured label failed the check: %+v", passing.Verdicts)
	}
	if len(passing.Blockers()) != 1 || passing.Blockers()[0] != evals.DimAnalyticDepth {
		t.Fatalf("blockers = %v, want analytic depth", passing.Blockers())
	}

	regressed := f.Check(evals.FloorCheckRequest{
		Label: "split", Judge: matching,
		Validation: []evals.DimensionValidation{{
			Dimension: evals.DimDialecticalStructure, Status: "validated",
			Sensitivity: []evals.Sensitivity{{
				Kind: evals.ValidationByConstruction, Controls: 10, Detected: 3, Rate: 0.30,
			}},
		}},
	})
	if !regressed.Fails() {
		t.Fatal("a regression did not fail the check")
	}
	if got := regressed.Regressed(); len(got) != 1 || got[0] != evals.DimDialecticalStructure {
		t.Fatalf("regressed = %v, want dialectical structure", got)
	}
}

// TestRenderFloor_productColumnShowsACount pins the unit in the product column.
//
// The record stores a rate, so printing it beside a denominator produced "0.79 of 14",
// which reads as a fraction of fourteen rather than eleven of them. Measured on the
// recorded floor, where every row showed a decimal where a count belongs.
func TestRenderFloor_productColumnShowsACount(t *testing.T) {
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	answers, passed := 14, 11
	for i := range f.Dimensions {
		if f.Dimensions[i].Dimension != evals.DimDialecticalStructure {
			continue
		}
		f.Dimensions[i].Product = &evals.FloorProduct{
			PassRate: float64(passed) / float64(answers),
			Answers:  answers,
		}
	}
	doc := evals.RenderFloor(f)
	if !strings.Contains(doc, "11 of 14") {
		t.Fatalf("the product column does not show a count:\n%s", doc)
	}
	if strings.Contains(doc, "0.79 of 14") {
		t.Fatalf("the product column printed a rate beside a denominator:\n%s", doc)
	}
}

// TestRenderFloorReport_neverPrintsAFabricatedZero pins the rendering: an absent
// measurement shows as a dash, because "0.00" for a dimension nobody measured reads
// as a catastrophe rather than as an absence.
func TestRenderFloorReport_neverPrintsAFabricatedZero(t *testing.T) {
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	report := f.Check(evals.FloorCheckRequest{
		Label: "split",
		Judge: evals.JudgeRecord{Model: "deepseek-flash", PromptVersions: map[string]string{"eval_judge.prompt": "v10"}},
	})
	doc := evals.RenderFloorReport(report)
	if strings.Contains(doc, "| 0.00 |") {
		t.Fatalf("an unmeasured dimension rendered a figure:\n%s", doc)
	}
	for _, want := range []string{"unmeasured", "No floor", "analytic depth", "Dialectical structure"} {
		if !strings.Contains(strings.ToLower(doc), strings.ToLower(want)) {
			t.Fatalf("report does not contain %q:\n%s", want, doc)
		}
	}
}

// TestRenderFloorReport_namesDriftBeforeAnyFigure pins that a mismatched instrument is
// called out at the top, because a reader who misses it reads a fabricated regression.
func TestRenderFloorReport_namesDriftBeforeAnyFigure(t *testing.T) {
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	report := f.Check(evals.FloorCheckRequest{
		Label: "split",
		Judge: evals.JudgeRecord{Model: "some-other-model", PromptVersions: map[string]string{"eval_judge.prompt": "v10"}},
	})
	doc := evals.RenderFloorReport(report)
	if !strings.Contains(doc, "Instrument drift") {
		t.Fatalf("drift was not named:\n%s", doc)
	}
	if !strings.Contains(doc, "neither a pass nor a regression") {
		t.Fatalf("drift was not explained:\n%s", doc)
	}
}

// TestRenderFloor_printsTheGoals keeps the tracked file readable as a statement of
// intent: a floor, a target and the note that says what closes the gap.
func TestRenderFloor_printsTheGoals(t *testing.T) {
	f, err := evals.ParseFloor([]byte(validFloorYAML()))
	if err != nil {
		t.Fatalf("ParseFloor: %v", err)
	}
	doc := evals.RenderFloor(f)
	for _, want := range []string{
		"Floors: the four key dimensions",
		"moves only through",
		"0.87",
		"0.95",
		"nine of eleven controls caught",
	} {
		if !strings.Contains(doc, want) {
			t.Fatalf("floor does not contain %q:\n%s", want, doc)
		}
	}
}
