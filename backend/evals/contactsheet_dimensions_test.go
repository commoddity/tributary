package evals

import (
	"strings"
	"testing"
)

// TestParseLabelDimensions_readsTheSixNames is the flag's contract: a person asking for the
// research rubric by name gets exactly those six dimensions, in the order the argument gave
// them, so two sheets built from the same request are identical.
func TestParseLabelDimensions_readsTheSixNames(t *testing.T) {
	dims, err := ParseLabelDimensions("comprehensiveness,contradiction_integrity,sense_accuracy,dialectical_structure,critical_reflexivity,analytic_depth")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := ResearchLabelDimensions()
	if len(dims) != len(want) {
		t.Fatalf("got %d dimensions, want %d: %v", len(dims), len(want), dims)
	}
	for i := range want {
		if dims[i] != want[i] {
			t.Fatalf("dimension %d is %q, want %q", i, dims[i], want[i])
		}
	}
}

// TestParseLabelDimensions_acceptsTheGroupName keeps the common case short: the six are a
// set with a name, and asking for them one by one is a transcription error waiting to
// happen.
func TestParseLabelDimensions_acceptsTheGroupName(t *testing.T) {
	dims, err := ParseLabelDimensions("research")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(dims) != len(ResearchLabelDimensions()) {
		t.Fatalf("research gave %d dimensions: %v", len(dims), dims)
	}
}

// TestParseLabelDimensions_acceptsThePrintedLabel matters because the flag is typed by
// someone reading a sheet, where a dimension appears as "Terminological precision" rather
// than as "sense_accuracy". Rejecting the label they can see would be a worse failure than
// accepting two spellings of one thing.
func TestParseLabelDimensions_acceptsThePrintedLabel(t *testing.T) {
	dims, err := ParseLabelDimensions("Terminological precision")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(dims) != 1 || dims[0] != DimSenseAccuracy {
		t.Fatalf("got %v, want [%s]", dims, DimSenseAccuracy)
	}
}

// TestParseLabelDimensions_rejectsAnUnknownName is the guard against a silent shrink: a
// typo that was dropped would change what the labels mean while the sheet still looked
// complete.
func TestParseLabelDimensions_rejectsAnUnknownName(t *testing.T) {
	if _, err := ParseLabelDimensions("vibes"); err == nil {
		t.Fatal("an unknown dimension was accepted")
	} else if !strings.Contains(err.Error(), "vibes") {
		t.Fatalf("the error does not name the offending dimension: %v", err)
	}
}

// TestResearchLabelDimensions_areAllInTheJudgeRubric keeps the label set from drifting away
// from what the judge scores. A dimension a person is asked about and the judge never
// records produces labels nothing can be calibrated against.
func TestResearchLabelDimensions_areAllInTheJudgeRubric(t *testing.T) {
	inRubric := make(map[Dimension]bool, len(researchDimensions))
	for _, d := range researchDimensions {
		inRubric[d] = true
	}
	for _, d := range ResearchLabelDimensions() {
		if !inRubric[d] {
			t.Fatalf("%q is offered for labelling but the judge never scores a research answer on it", d)
		}
	}
}

// TestLabelSheet_sixDimensionsEachGetABlankVerdict is the whole point of the flag: the
// sheet must carry one blank per requested dimension, or a person fills in fewer than they
// were asked for and the missing ones are reported as unfinished.
func TestLabelSheet_sixDimensionsEachGetABlankVerdict(t *testing.T) {
	dims := ResearchLabelDimensions()
	sheet := LabelSheet(sampleReport(), dims, 30)

	for _, d := range dims {
		blank := "- " + DimensionLabel(d) + ": PASS or FAIL"
		if !strings.Contains(sheet, blank) {
			t.Fatalf("the sheet has no blank verdict for %q", DimensionLabel(d))
		}
	}
}

// TestDimensionQuestion_isNotAPlaceholder guards the sheet's usefulness: a dimension with
// no question falls back to "does the answer satisfy this dimension?", which tells a person
// nothing and invites them to skip it.
func TestDimensionQuestion_isNotAPlaceholder(t *testing.T) {
	const placeholder = "does the answer satisfy this dimension?"
	for _, d := range AllDimensions {
		if got := dimensionQuestion(d); got == placeholder {
			t.Fatalf("%q has no question, so a person cannot judge it", d)
		}
	}
}
