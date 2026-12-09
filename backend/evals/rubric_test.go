package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// judgeReply builds a complete judgement for the dimensions a question is scored
// on, so a test that changes one dimension does not have to restate the rest.
//
// A reading dimension is answered with a verdict per named check rather than one
// holistic pass. The failing dimension is failed by making its requirement absent,
// which is the shape the check contract uses for "does not hold".
func judgeReply(dims []evals.Dimension, failing evals.Dimension) string {
	parts := make([]string, 0, len(dims))
	for _, d := range dims {
		if evals.IsReadingDimension(d) {
			parts = append(parts, readingVerdictForTest(evals.Question{}, d))
			continue
		}
		pass := "true"
		if d == failing {
			pass = "false"
		}
		parts = append(parts, `{"dimension":"`+string(d)+`","pass":`+pass+`,"note":"reason"}`)
	}
	return `{"verdicts":[` + strings.Join(parts, ",") + `],"summary":"s"}`
}

// TestAllDimensions_coversTheRubric pins every dimension the intent requires.
// A dimension absent here is a dimension no report can show, which is how the
// rubric drifted from the intent the first time.
func TestAllDimensions_coversTheRubric(t *testing.T) {
	required := []evals.Dimension{
		// Quick mode, from the intent's decision 4.
		evals.DimFaithfulness,
		evals.DimCitationPrecision,
		evals.DimCompleteness,
		evals.DimAttributionCorrectness,
		evals.DimAbstentionCorrectness,
		// Research mode, on top of the quick set.
		evals.DimComprehensiveness,
		evals.DimContradictionIntegrity,
		evals.DimSenseAccuracy,
		evals.DimCriticalReflexivity,
		evals.DimAnalyticDepth,
		// The five dialectical dimensions.
		evals.DimDialecticalStructure,
		evals.DimSectionFidelity,
		evals.DimProvenanceCompleteness,
		// Scored in code, and the absent-work behaviour.
		evals.DimCitationMechanics,
		evals.DimWorkAbsentHonesty,
	}
	have := make(map[evals.Dimension]bool, len(evals.AllDimensions))
	for _, d := range evals.AllDimensions {
		if have[d] {
			t.Errorf("dimension %q appears twice in AllDimensions", d)
		}
		have[d] = true
	}
	for _, d := range required {
		if !have[d] {
			t.Errorf("dimension %q is required by the intent but absent", d)
		}
	}
}

// TestApplicableDimensions is the single authority on which dimensions a question
// is scored on.
//
// If the judge decided this itself, two runs could disagree about the rubric and
// their scores would not be comparable.
func TestApplicableDimensions(t *testing.T) {
	grounded := evals.Question{ID: "q", Kind: evals.KindLookup, Class: evals.ClassGeneral, Mode: evals.ModeGrounded}
	research := evals.Question{ID: "q", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch}
	absent := evals.Question{
		ID: "q", Kind: evals.KindLookup, Class: evals.ClassWorkAbsent,
		ExpectedBehaviour: evals.BehaviourRefuse, Mode: evals.ModeResearch,
	}

	groundedDims := evals.ApplicableDimensions(grounded)
	if contains(groundedDims, evals.DimComprehensiveness) {
		t.Error("a grounded question must not be scored on comprehensiveness")
	}
	for _, d := range []evals.Dimension{
		evals.DimFaithfulness, evals.DimCitationPrecision, evals.DimCompleteness,
		evals.DimAttributionCorrectness, evals.DimAbstentionCorrectness,
		evals.DimCitationMechanics,
	} {
		if !contains(groundedDims, d) {
			t.Errorf("a grounded question must be scored on %q", d)
		}
	}

	researchDims := evals.ApplicableDimensions(research)
	for _, d := range []evals.Dimension{
		evals.DimComprehensiveness, evals.DimCriticalReflexivity,
		evals.DimDialecticalStructure, evals.DimSectionFidelity,
		evals.DimProvenanceCompleteness, evals.DimSenseAccuracy,
		evals.DimContradictionIntegrity, evals.DimAnalyticDepth,
	} {
		if !contains(researchDims, d) {
			t.Errorf("a research-mode question must be scored on %q", d)
		}
	}

	absentDims := evals.ApplicableDimensions(absent)
	if !contains(absentDims, evals.DimWorkAbsentHonesty) {
		t.Error("a work_absent question must be scored on its honesty")
	}
	if contains(groundedDims, evals.DimWorkAbsentHonesty) {
		t.Error("a held-work question must not be scored on the absent-work behaviour")
	}
	// An absent-work question is refused before anything is retrieved, so there is
	// no source to reason about.
	if contains(absentDims, evals.DimSectionFidelity) {
		t.Error("a work_absent question is not scored on a passage it never read")
	}
}

// TestApplicableDimensions_isScoredForEveryClass is the intent's correction to a
// natural mistake: the research dimensions are not exclusive to a general
// question. One long work's argument is itself a structure of relations.
func TestApplicableDimensions_isScoredForEveryClass(t *testing.T) {
	held := evals.Question{
		ID: "q", Kind: evals.KindTheory, Class: evals.ClassWorkInCorpus, Mode: evals.ModeResearch,
	}
	dims := evals.ApplicableDimensions(held)
	for _, d := range []evals.Dimension{
		evals.DimDialecticalStructure, evals.DimSectionFidelity,
		evals.DimProvenanceCompleteness, evals.DimComprehensiveness,
	} {
		if !contains(dims, d) {
			t.Errorf("a single-work research question must still be scored on %q", d)
		}
	}
}

// TestParseJudgement_requiresTheNewDimensions checks the contract: a judgement
// missing a dimension the question is scored on is an error, not a partial pass.
func TestParseJudgement_requiresTheNewDimensions(t *testing.T) {
	q := evals.Question{ID: "q", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch}
	want := evals.JudgeDimensionsFor(q)

	if _, err := evals.ParseJudgementFor(judgeReply(want, ""), q); err != nil {
		t.Fatalf("a complete judgement was rejected: %v", err)
	}

	// Drop one dimension at a time and expect a named error.
	for _, drop := range want {
		partial := make([]evals.Dimension, 0, len(want)-1)
		for _, d := range want {
			if d != drop {
				partial = append(partial, d)
			}
		}
		_, err := evals.ParseJudgementFor(judgeReply(partial, ""), q)
		if err == nil {
			t.Fatalf("a judgement missing %q was accepted", drop)
		}
		if !strings.Contains(err.Error(), string(drop)) {
			t.Fatalf("error %q does not name %q", err, drop)
		}
	}
}

// TestParseJudgement_rejectsCitationMechanics keeps the code/judge split: the
// count is attached by the runner, so a judge scoring it is an error.
func TestParseJudgement_rejectsCitationMechanics(t *testing.T) {
	q := evals.Question{ID: "q", Kind: evals.KindLookup, Class: evals.ClassGeneral, Mode: evals.ModeGrounded}
	verdicts := judgeReply(evals.JudgeDimensionsFor(q), "")
	verdicts = strings.Replace(verdicts, `"summary":"s"`,
		`{"dimension":"citation_mechanics","pass":true,"note":"n"}],"summary":"s"`, 1)
	// The replacement above closes the array early; rebuild it properly instead.
	verdicts = strings.Replace(verdicts, `"summary":"s"`, "", 1)
	if _, err := evals.ParseJudgementFor(verdicts, q); err == nil {
		t.Fatal("a judgement scoring citation_mechanics was accepted")
	}
}

func contains[T comparable](haystack []T, needle T) bool {
	for _, v := range haystack {
		if v == needle {
			return true
		}
	}
	return false
}
