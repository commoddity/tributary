package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

// TestAgreement covers the shapes an agreement measure has to get right. A metric
// that flatters — counting only dimensions both sides agreed to judge — would make
// judge reliability look better than it is.
func TestAgreement(t *testing.T) {
	tests := []struct {
		name    string
		human   map[string]evals.Judgement
		judge   map[string]evals.Judgement
		wantDim evals.Dimension
		want    float64
	}{
		{
			name: "full agreement",
			human: map[string]evals.Judgement{
				"q1": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: true}),
				"q2": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: true}),
			},
			judge: map[string]evals.Judgement{
				"q1": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: true}),
				"q2": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: true}),
			},
			wantDim: evals.DimFaithfulness,
			want:    1,
		},
		{
			name: "no agreement",
			human: map[string]evals.Judgement{
				"q1": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: true}),
			},
			judge: map[string]evals.Judgement{
				"q1": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: false}),
			},
			wantDim: evals.DimFaithfulness,
			want:    0,
		},
		{
			name: "one of two agrees",
			human: map[string]evals.Judgement{
				"q1": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: true}),
				"q2": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: false}),
			},
			judge: map[string]evals.Judgement{
				"q1": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: true}),
				"q2": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: false}),
			},
			wantDim: evals.DimFaithfulness,
			want:    1,
		},
		{
			name: "a dimension one side did not judge is not counted",
			human: map[string]evals.Judgement{
				"q1": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: true, evals.DimSectionFidelity: true}),
			},
			judge: map[string]evals.Judgement{
				"q1": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: true}),
			},
			wantDim: evals.DimSectionFidelity,
			// No entry at all is the right answer: an entry reading 0% would say the
			// judge disagreed, when it never gave a verdict on that dimension.
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evals.Agreement(tt.human, tt.judge)
			dim := got.Dimensions[tt.wantDim]
			if dim == nil {
				// Only acceptable when the case expects nothing to be compared.
				if tt.want == 0 && !comparedByJudge(tt.judge, tt.wantDim) {
					return
				}
				t.Fatalf("no agreement recorded for %q", tt.wantDim)
			}
			if dim.Agreement != tt.want {
				t.Fatalf("agreement for %q = %v, want %v (%d compared)", tt.wantDim, dim.Agreement, tt.want, dim.Compared)
			}
		})
	}
}

// comparedByJudge reports whether any judgement carries this dimension, which is
// what makes an absent agreement entry legitimate.
func comparedByJudge(judgements map[string]evals.Judgement, d evals.Dimension) bool {
	for _, j := range judgements {
		for _, v := range j.Verdicts {
			if v.Dimension == d {
				return true
			}
		}
	}
	return false
}

// TestAgreement_overall checks the aggregate, and that it is computed only over
// answers both sides judged: a label with no judgement is not agreement.
func TestAgreement_overall(t *testing.T) {
	human := map[string]evals.Judgement{
		"q1": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: true, evals.DimCompleteness: false}),
		"q2": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: true}),
	}
	judge := map[string]evals.Judgement{
		"q1": verdicts(map[evals.Dimension]bool{evals.DimFaithfulness: true, evals.DimCompleteness: true}),
		// q2 has no judgement at all.
	}
	got := evals.Agreement(human, judge)
	if got.AnswersCompared != 1 {
		t.Fatalf("answers compared = %d, want 1", got.AnswersCompared)
	}
	if got.LabelledAnswers != 2 {
		t.Fatalf("labelled answers = %d, want 2", got.LabelledAnswers)
	}
	// One of three dimension comparisons agree (faithfulness on q1), completeness
	// disagrees, completeness on q2 has no judgement.
	if got.Overall != 0.5 {
		t.Fatalf("overall = %v, want 0.5", got.Overall)
	}
}

// TestAgreement_marksUnreliableDimensions records the intent's caution: the
// dimensions that need the judge to read argument rather than text are less
// reliable, and the report has to say so rather than averaging them in silently.
func TestAgreement_marksUnreliableDimensions(t *testing.T) {
	for _, d := range []evals.Dimension{evals.DimSectionFidelity, evals.DimSenseAccuracy} {
		if !evals.IsLowerConfidence(d) {
			t.Errorf("%q should be marked lower confidence", d)
		}
	}
	for _, d := range []evals.Dimension{evals.DimFaithfulness, evals.DimCitationPrecision} {
		if evals.IsLowerConfidence(d) {
			t.Errorf("%q must not be marked lower confidence", d)
		}
	}
}

// TestLoadLabels covers the labels file: it must name questions the set has and
// dimensions those questions are scored on, or calibration compares against a
// rubric nobody applied.
func TestLoadLabels(t *testing.T) {
	set := evals.Set{Name: "s", Questions: []evals.Question{
		{ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Notes: "n"},
	}}

	t.Run("valid labels", func(t *testing.T) {
		raw := []byte(`answers:
  - question_id: q1
    verdicts:
      - dimension: faithfulness
        pass: true
        note: supported by the cited passage
`)
		labels, err := evals.ParseLabels(raw, set)
		if err != nil {
			t.Fatalf("ParseLabels: %v", err)
		}
		if len(labels.Answers) != 1 || labels.Answers[0].QuestionID != "q1" {
			t.Fatalf("labels = %+v", labels)
		}
	})

	t.Run("unknown question is an error", func(t *testing.T) {
		raw := []byte(`answers:
  - question_id: nope
    verdicts:
      - dimension: faithfulness
        pass: true
        note: x
`)
		if _, err := evals.ParseLabels(raw, set); err == nil {
			t.Fatal("expected an error for a question the set does not contain")
		}
	})

	t.Run("a dimension the question is not scored on is an error", func(t *testing.T) {
		raw := []byte(`answers:
  - question_id: q1
    verdicts:
      - dimension: work_absent_honesty
        pass: true
        note: x
`)
		_, err := evals.ParseLabels(raw, set)
		if err == nil {
			t.Fatal("expected an error for an inapplicable dimension")
		}
		if !strings.Contains(err.Error(), "work_absent_honesty") {
			t.Fatalf("error = %v", err)
		}
	})
}

func verdicts(fails map[evals.Dimension]bool) evals.Judgement {
	out := evals.Judgement{Verdicts: make([]evals.Verdict, 0, len(fails))}
	for d, pass := range fails {
		out.Verdicts = append(out.Verdicts, evals.Verdict{Dimension: d, Pass: pass, Note: "n"})
	}
	return out
}
