package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
	"go.yaml.in/yaml/v4"
)

// TestLabelSkeleton covers the generator a person starts from.
func TestLabelSkeleton(t *testing.T) {
	set := evals.Set{Name: "s", Questions: []evals.Question{
		{ID: "b", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Notes: "n"},
		{ID: "a", Kind: evals.KindLookup, Class: evals.ClassGeneral, Mode: evals.ModeGrounded, Notes: "n"},
		{ID: "c", Kind: evals.KindLookup, Class: evals.ClassWorkAbsent,
			ExpectedBehaviour: evals.BehaviourRefuse, Mode: evals.ModeResearch, Notes: "n"},
	}}
	sk := evals.NewLabelSkeleton(set)

	if sk.Source != evals.SourceSynthetic {
		t.Fatalf("source = %q, want synthetic: a generated file is not a person's verdicts", sk.Source)
	}
	if len(sk.Answers) != 3 {
		t.Fatalf("answers = %d, want 3", len(sk.Answers))
	}
	// Sorted by id, so two generations of the same set are identical.
	if sk.Answers[0].QuestionID != "a" || sk.Answers[2].QuestionID != "c" {
		t.Fatalf("answers are not sorted: %v", sk.Answers)
	}
	// Every listed dimension must be one the runner will require, or a person fills
	// in a verdict the loader then rejects.
	for _, a := range sk.Answers {
		var q evals.Question
		for _, candidate := range set.Questions {
			if candidate.ID == a.QuestionID {
				q = candidate
			}
		}
		want := evals.JudgeDimensionsFor(q)
		if len(a.Verdicts) != len(want) {
			t.Fatalf("%s: %d verdicts, want %d", a.QuestionID, len(a.Verdicts), len(want))
		}
		for i, d := range want {
			if a.Verdicts[i].Dimension != d {
				t.Fatalf("%s: verdict %d = %q, want %q", a.QuestionID, i, a.Verdicts[i].Dimension, d)
			}
		}
	}
	if sk.VerdictCount() <= 0 {
		t.Fatal("skeleton asks for no verdicts")
	}
}

// TestParseLabels_stubVerdictsAreDropped checks that a skeleton loaded unedited
// compares nothing, rather than counting 111 guesses as agreement.
func TestParseLabels_stubVerdictsAreDropped(t *testing.T) {
	set := evals.Set{Name: "s", Questions: []evals.Question{
		{ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Notes: "n"},
	}}
	sk := evals.NewLabelSkeleton(set)
	raw := marshalSkeleton(t, sk)

	labels, err := evals.ParseLabels(raw, set)
	if err != nil {
		t.Fatalf("ParseLabels: %v", err)
	}
	if got := labels.Judged(); got != 0 {
		t.Fatalf("judged answers = %d, want 0: a TODO note is not a verdict", got)
	}
}

// TestParseLabels_readsTheSource keeps the provenance of a labels file, so a
// report can refuse to present a synthetic comparison as reliability.
func TestParseLabels_readsTheSource(t *testing.T) {
	set := evals.Set{Name: "s", Questions: []evals.Question{
		{ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Notes: "n"},
	}}
	body := `source: human
answers:
  - question_id: q1
    verdicts:
      - dimension: faithfulness
        pass: true
        note: the claim is quoted from the cited passage
`
	labels, err := evals.ParseLabels([]byte(body), set)
	if err != nil {
		t.Fatalf("ParseLabels: %v", err)
	}
	if labels.Source != evals.SourceHuman {
		t.Fatalf("source = %q, want human", labels.Source)
	}
	if labels.Judged() != 1 {
		t.Fatalf("judged = %d, want 1", labels.Judged())
	}
}

// TestReport_warnsAboutSyntheticLabels is the guard against the one failure a
// calibration number must never have: being read as a human reliability claim when
// it was two models agreeing.
func TestReport_warnsAboutSyntheticLabels(t *testing.T) {
	r := evals.Report{
		Set: "public-sample", StartedAt: "2026-12-07T00:00:00Z",
		Calibration: &evals.AgreementReport{
			AnswersCompared: 3, LabelledAnswers: 3, Overall: 0.9,
			Source: evals.SourceSynthetic,
			Dimensions: map[evals.Dimension]*evals.DimensionAgreement{
				evals.DimFaithfulness: {Compared: 3, Agreed: 3, Agreement: 1},
			},
		},
	}
	md := r.Markdown()
	if !strings.Contains(md, "not human labels") {
		t.Errorf("report does not warn that the labels are synthetic:\n%s", md)
	}
}

// TestReport_noWarningForHumanLabels checks the other direction: a real labels file
// must not carry the warning.
func TestReport_noWarningForHumanLabels(t *testing.T) {
	r := evals.Report{
		Set: "public-sample", StartedAt: "2026-12-07T00:00:00Z",
		Calibration: &evals.AgreementReport{
			AnswersCompared: 3, LabelledAnswers: 3, Overall: 1,
			Source: evals.SourceHuman,
			Dimensions: map[evals.Dimension]*evals.DimensionAgreement{
				evals.DimFaithfulness: {Compared: 3, Agreed: 3, Agreement: 1},
			},
		},
	}
	if md := r.Markdown(); strings.Contains(md, "not human labels") {
		t.Error("a human labels file must not be flagged as synthetic")
	}
}

func marshalSkeleton(t *testing.T, sk evals.LabelSkeleton) []byte {
	t.Helper()
	raw, err := yaml.Marshal(sk)
	if err != nil {
		t.Fatalf("marshal skeleton: %v", err)
	}
	return raw
}
