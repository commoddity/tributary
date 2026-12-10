package evals_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// trackedFloorPath returns the tracked floor file as a test can reach it.
//
// `go test` runs with the package directory as its working directory, so the
// repo-relative FloorFile would resolve inside backend/evals/. The file sits beside
// these tests, which is the one path that works from a test and from the CLI.
func trackedFloorPath() string { return "floor.yaml" }

// It asserts the tracked file is a record rather than a wish: it parses, every key
// dimension is present, and no floor rests on an instrument the file itself calls
// unvalidated.
func TestFloor_consistent(t *testing.T) {
	floor, err := evals.LoadFloor(trackedFloorPath())
	if err != nil {
		t.Fatalf("the tracked floor does not parse: %v", err)
	}
	// Validate runs inside ParseFloor, so this is belt and braces: a future refactor
	// that stopped calling it would still be caught here.
	if err := floor.Validate(); err != nil {
		t.Fatalf("the tracked floor does not validate: %v", err)
	}
	for _, d := range evals.KeyDimensions {
		record, ok := floor.Dimension(d)
		if !ok {
			t.Fatalf("key dimension %q is missing from the floor", d)
		}
		if record.Label == "" {
			t.Fatalf("%q names no label, so its figures cannot be re-derived", d)
		}
		// The two figures must agree about whether this dimension is validated.
		if record.Instrument.MinSensitivity != nil && !record.Instrument.Validated() {
			t.Fatalf("%q has a floor but its status says it is unvalidated", d)
		}
		if record.Instrument.MinSensitivity == nil && record.Instrument.Validated() {
			t.Fatalf("%q is validated but records no floor, so a regression would go unnoticed", d)
		}
	}
}

// TestFloor_matchesItsRecordedAt keeps the timestamp honest, because it is what tells
// a reader how old the figures are.
func TestFloor_matchesItsRecordedAt(t *testing.T) {
	floor, err := evals.LoadFloor(trackedFloorPath())
	if err != nil {
		t.Fatalf("LoadFloor: %v", err)
	}
	if !strings.HasPrefix(floor.RecordedAt, "20") || len(floor.RecordedAt) < 10 {
		t.Fatalf("recorded_at = %q, want an RFC3339 timestamp", floor.RecordedAt)
	}
	if floor.Instrument.JudgeModel == "" {
		t.Fatal("the floor does not name the judge model it was measured with")
	}
}

// TestFloor_matchesStoredResults checks the file against the label it names, when that
// label is present. A fresh clone has no backend/evals/out, so the absence is a skip
// rather than a failure: CI cannot re-run a paid judgement, and pretending to would be
// the same mistake as a synthetic labels file.
func TestFloor_matchesStoredResults(t *testing.T) {
	floor, err := evals.LoadFloor(trackedFloorPath())
	if err != nil {
		t.Fatalf("LoadFloor: %v", err)
	}
	controlsDir := filepath.Join("out", "controls", "baseline-set")
	if _, err := os.Stat(controlsDir); err != nil {
		t.Skip("no stored controls in this tree; the figures cannot be re-checked here")
	}

	checked := 0
	for _, d := range evals.KeyDimensions {
		record, ok := floor.Dimension(d)
		if !ok {
			continue
		}
		results, err := evals.ReadControlResults(controlsDir, record.Label)
		if err != nil {
			t.Skipf("label %q is not stored in this tree: %v", record.Label, err)
		}
		if results.Judge.Model != "" && floor.Instrument.JudgeModel != "" &&
			results.Judge.Model != floor.Instrument.JudgeModel {
			t.Fatalf("%q was recorded from a label judged by %q, but the floor names %q",
				d, results.Judge.Model, floor.Instrument.JudgeModel)
		}
		for _, v := range results.Validation {
			if v.Dimension != d {
				continue
			}
			got := evals.BestSensitivity(v)
			if diff := got - record.Instrument.Sensitivity; diff > 0.005 || diff < -0.005 {
				t.Fatalf("%q records %.4f but the stored label measured %.4f", d,
					record.Instrument.Sensitivity, got)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no dimension could be checked against the stored label")
	}
}

// TestFloor_hasNoPrivateVocabulary is the private-material guard on a tracked file: it
// may say "the private research set" and give aggregate numbers, never a question id.
func TestFloor_hasNoPrivateVocabulary(t *testing.T) {
	raw, err := os.ReadFile(trackedFloorPath())
	if err != nil {
		t.Fatalf("read floor: %v", err)
	}
	body := string(raw)
	// Every stored control id is "<question id>/<transform>". A question id in a
	// tracked file would name the private corpus.
	for _, transform := range evals.GeneratedTransforms() {
		if strings.Contains(body, "/"+transform) {
			t.Fatalf("the floor names a control id: it contains %q", "/"+transform)
		}
	}
	for _, transform := range []string{
		evals.TransformStackBySource, evals.TransformDecideContradiction,
		evals.TransformStripCausal, evals.TransformMisattributeCitation,
	} {
		if strings.Contains(body, "/"+transform) {
			t.Fatalf("the floor names a control id: it contains %q", "/"+transform)
		}
	}
}
