// Judge calibration: how far a model's verdicts agree with a person's on a
// labelled subset.
//
// The number exists to stop a single judge being read as authoritative. It is
// deliberately per dimension, because a judge can be dependable on faithfulness
// and unreliable on whether a claim matches a passage's argument, and one pooled
// figure would hide exactly that.
package evals

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"go.yaml.in/yaml/v4"
)

// DimensionAgreement is one dimension's agreement between a person and the judge.
type DimensionAgreement struct {
	// Compared is how many answers both sides judged on this dimension.
	Compared int `json:"compared"`
	// Agreed is how many of those verdicts matched.
	Agreed int `json:"agreed"`
	// Agreement is Agreed/Compared, or zero when nothing was compared.
	Agreement float64 `json:"agreement"`
	// LowerConfidence marks a dimension whose verdicts need the judge to read an
	// argument rather than check a word, and which the intent says to treat as
	// less reliable than faithfulness.
	LowerConfidence bool `json:"lower_confidence,omitempty"`
}

// AgreementReport aggregates a calibration comparison.
type AgreementReport struct {
	// AnswersCompared is how many labelled answers also had a judgement.
	AnswersCompared int `json:"answers_compared"`
	// LabelledAnswers is how many answers the labels file covers. A large gap
	// between this and AnswersCompared means the labels are not measuring what was
	// run.
	LabelledAnswers int `json:"labelled_answers"`
	// UnmatchedLabels names labelled questions with no judgement, so a silent gap
	// is visible.
	UnmatchedLabels []string `json:"unmatched_labels,omitempty"`
	// Dimensions is keyed by dimension.
	Dimensions map[Dimension]*DimensionAgreement `json:"dimensions"`
	// Overall is the pooled agreement across every compared dimension. It is not
	// the mean of the per-dimension figures: a dimension compared twice should not
	// weigh the same as one compared fifty times.
	Overall float64 `json:"overall"`
}

// lowerConfidenceDimensions are the dimensions the intent treats as less reliable
// than faithfulness, because they ask the judge to judge an argument rather than a
// quotation.
var lowerConfidenceDimensions = map[Dimension]bool{
	DimSectionFidelity:      true,
	DimSenseAccuracy:        true,
	DimDialecticalStructure: true,
	DimComprehensiveness:    true,
	DimCriticalReflexivity:  true,
}

// IsLowerConfidence reports whether a dimension's agreement should be read with
// more caution than faithfulness.
func IsLowerConfidence(d Dimension) bool { return lowerConfidenceDimensions[d] }

// Agreement compares a person's labels to the judge's verdicts.
//
// Only pairs both sides judged are compared. A label with no judgement, or a
// verdict with no label, contributes nothing rather than counting as disagreement:
// counting it as a failure would punish the judge for a run that did not cover the
// labelled question, which is a run problem, not an accuracy one.
func Agreement(human, judge map[string]Judgement) *AgreementReport {
	out := &AgreementReport{
		LabelledAnswers: len(human),
		Dimensions:      make(map[Dimension]*DimensionAgreement),
	}
	agreed, compared := 0, 0
	ids := make([]string, 0, len(human))
	for id := range human {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		jv, ok := judge[id]
		if !ok {
			out.UnmatchedLabels = append(out.UnmatchedLabels, id)
			continue
		}
		out.AnswersCompared++
		humanPass := verdictMap(human[id])
		judgePass := verdictMap(jv)
		for dim, hp := range humanPass {
			jp, judged := judgePass[dim]
			if !judged {
				continue
			}
			da, ok := out.Dimensions[dim]
			if !ok {
				da = &DimensionAgreement{LowerConfidence: IsLowerConfidence(dim)}
				out.Dimensions[dim] = da
			}
			da.Compared++
			compared++
			if hp == jp {
				da.Agreed++
				agreed++
			}
		}
	}
	for _, da := range out.Dimensions {
		if da.Compared > 0 {
			da.Agreement = float64(da.Agreed) / float64(da.Compared)
		}
	}
	if compared > 0 {
		out.Overall = float64(agreed) / float64(compared)
	}
	sort.Strings(out.UnmatchedLabels)
	return out
}

func verdictMap(j Judgement) map[Dimension]bool {
	out := make(map[Dimension]bool, len(j.Verdicts))
	for _, v := range j.Verdicts {
		out[v.Dimension] = v.Pass
	}
	return out
}

// SortedDimensions returns the agreement's dimensions in report order, so a
// rendered table never depends on map iteration.
func (a *AgreementReport) SortedDimensions() []Dimension {
	if a == nil {
		return nil
	}
	out := make([]Dimension, 0, len(a.Dimensions))
	for d := range a.Dimensions {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		ri, rj := dimensionRank(out[i]), dimensionRank(out[j])
		if ri != rj {
			return ri < rj
		}
		return out[i] < out[j]
	})
	return out
}

func dimensionRank(d Dimension) int {
	for i, known := range AllDimensions {
		if known == d {
			return i
		}
	}
	return len(AllDimensions)
}

// Labels is a person's verdicts, written before reading the judge's.
type Labels struct {
	Answers []LabelledAnswer `yaml:"answers"`
}

// LabelledAnswer is one person's verdicts on one answer.
type LabelledAnswer struct {
	QuestionID string    `yaml:"question_id"`
	Verdicts   []Verdict `yaml:"verdicts"`
}

// ParseLabels reads a labels file and checks it against the set it calibrates.
//
// A label naming a question the set does not contain, or a dimension that question
// is not scored on, is an error: calibration against a rubric nobody applied is
// not a measurement.
func ParseLabels(raw []byte, set Set) (Labels, error) {
	var labels Labels
	if err := yaml.Unmarshal(raw, &labels); err != nil {
		return Labels{}, fmt.Errorf("evals: parse labels: %w", err)
	}
	byID := make(map[string]Question, len(set.Questions))
	for _, q := range set.Questions {
		byID[q.ID] = q
	}
	seen := make(map[string]struct{}, len(labels.Answers))
	for _, a := range labels.Answers {
		q, ok := byID[a.QuestionID]
		if !ok {
			return Labels{}, fmt.Errorf("evals: labels name question %q, which set %q does not contain", a.QuestionID, set.Name)
		}
		if _, dup := seen[a.QuestionID]; dup {
			return Labels{}, fmt.Errorf("evals: labels contain question %q twice", a.QuestionID)
		}
		seen[a.QuestionID] = struct{}{}
		applicable := make(map[Dimension]bool)
		for _, d := range ApplicableDimensions(q) {
			applicable[d] = true
		}
		for _, v := range a.Verdicts {
			if !applicable[v.Dimension] {
				return Labels{}, fmt.Errorf(
					"evals: labels score %q on question %q, which that question is not scored on",
					v.Dimension, a.QuestionID)
			}
			if strings.TrimSpace(v.Note) == "" {
				return Labels{}, fmt.Errorf("evals: labels give no reason for %q on question %q", v.Dimension, a.QuestionID)
			}
		}
	}
	return labels, nil
}

// LoadLabels reads a labels file from disk.
func LoadLabels(path string, set Set) (Labels, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Labels{}, fmt.Errorf("evals: read labels: %w", err)
	}
	return ParseLabels(raw, set)
}

// HumanVerdicts turns labels into the map Agreement compares against.
func HumanVerdicts(l Labels) map[string]Judgement {
	out := make(map[string]Judgement, len(l.Answers))
	for _, a := range l.Answers {
		out[a.QuestionID] = Judgement{Verdicts: a.Verdicts}
	}
	return out
}
