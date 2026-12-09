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
	// Kappa is chance-corrected agreement. Raw percent cannot separate a measuring
	// instrument from a lenient one: a judge that passes everything agrees with a
	// person who passes everything.
	Kappa float64 `json:"kappa"`
	// KappaDefined is false where every verdict on both sides was the same, which
	// makes kappa's denominator zero. The report says so rather than printing 100%.
	KappaDefined bool `json:"kappa_defined"`
	// HumanPassRate and JudgePassRate are each side's share of passes, so a reader
	// can see a saturation the kappa cannot show.
	HumanPassRate float64 `json:"human_pass_rate"`
	JudgePassRate float64 `json:"judge_pass_rate"`
}

// AgreementReport aggregates a calibration comparison.
type AgreementReport struct {
	// AnswersCompared is how many labelled answers also had a judgement.
	AnswersCompared int `json:"answers_compared"`
	// LabelledAnswers is how many answers the labels file covers. A large gap
	// between this and AnswersCompared means the labels are not measuring what was
	// run.
	LabelledAnswers int `json:"labelled_answers"`
	// Source says who wrote the labels. A synthetic source means the comparison
	// measures model-to-model agreement, not judge reliability, and the report must
	// say so rather than print a number that looks like a calibration.
	Source LabelsSource `json:"source,omitempty"`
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
	// Pairs are collected per dimension in the sorted-id order the loop runs, so
	// the kappa a dimension reports does not depend on map iteration.
	pairs := make(map[Dimension]*dimensionPairs)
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
			p := pairs[dim]
			if p == nil {
				p = &dimensionPairs{}
				pairs[dim] = p
			}
			p.human = append(p.human, hp)
			p.judge = append(p.judge, jp)
		}
	}
	for dim, da := range out.Dimensions {
		if da.Compared > 0 {
			da.Agreement = float64(da.Agreed) / float64(da.Compared)
		}
		if p := pairs[dim]; p != nil {
			k := CohenKappa(p.human, p.judge)
			da.Kappa = k.Value
			da.KappaDefined = k.Defined
			if len(k.PassRates) == 2 {
				da.HumanPassRate, da.JudgePassRate = k.PassRates[0], k.PassRates[1]
			}
		}
	}
	if compared > 0 {
		out.Overall = float64(agreed) / float64(compared)
	}
	sort.Strings(out.UnmatchedLabels)
	return out
}

// dimensionPairs keeps the paired verdicts one dimension was compared on, in the
// order the answers were walked, so its kappa is stable across runs.
type dimensionPairs struct {
	human []bool
	judge []bool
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
	// Source says who wrote it. A file that does not declare a source is treated as
	// synthetic, because an undeclared labels file is one whose provenance nobody
	// checked.
	Source  LabelsSource     `yaml:"source"`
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
// is not scored on, is an error: calibration against a rubric nobody applied is not
// a measurement. An unjudged dimension is dropped rather than defaulted, so a
// half-filled file reports the comparisons it actually made.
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
	cleaned := make([]LabelledAnswer, 0, len(labels.Answers))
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
		kept := make([]Verdict, 0, len(a.Verdicts))
		for _, v := range a.Verdicts {
			if !applicable[v.Dimension] {
				return Labels{}, fmt.Errorf(
					"evals: labels score %q on question %q, which that question is not scored on",
					v.Dimension, a.QuestionID)
			}
			// A stub verdict is unjudged. Dropping it means a half-filled file
			// compares only what a person actually judged.
			if isStubNote(v.Note) {
				continue
			}
			if strings.TrimSpace(v.Note) == "" {
				return Labels{}, fmt.Errorf("evals: labels give no reason for %q on question %q", v.Dimension, a.QuestionID)
			}
			kept = append(kept, v)
		}
		cleaned = append(cleaned, LabelledAnswer{QuestionID: a.QuestionID, Verdicts: kept})
	}
	labels.Answers = cleaned
	return labels, nil
}

// isStubNote reports whether a note is still the skeleton's placeholder.
func isStubNote(note string) bool {
	n := strings.TrimSpace(note)
	return n == "" || strings.HasPrefix(n, "TODO")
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

// LabelsSource records who wrote a labels file.
//
// The distinction exists because a labels file produced by a model measures
// whether two models agree, not whether the judge agrees with a person. A report
// that presented the second as the first would be a reliability claim nobody
// earned, which is the one failure a calibration number must never have.
type LabelsSource string

const (
	// SourceHuman is a person's verdicts, written from the answer and the notes.
	SourceHuman LabelsSource = "human"
	// SourceSynthetic is machine-written placeholder data. It exercises the
	// mechanism and measures nothing about reliability.
	SourceSynthetic LabelsSource = "synthetic"
)

// LabelStub is one question's empty verdicts, ready for a person to fill in.
type LabelStub struct {
	QuestionID string    `yaml:"question_id"`
	Question   string    `yaml:"question,omitempty"`
	Verdicts   []Verdict `yaml:"verdicts"`
}

// LabelSkeleton is a labels file with every question's dimensions listed and no
// verdicts yet.
type LabelSkeleton struct {
	// Instructions are written into the file so a person opening it knows what is
	// asked and in which order to work.
	Instructions string `yaml:"instructions"`
	// Source stays synthetic until a person replaces it, so a half-finished file
	// cannot be read as calibration.
	Source  LabelsSource `yaml:"source"`
	Answers []LabelStub  `yaml:"answers"`
}

// NewLabelSkeleton builds the stub file for a set.
//
// Generating it rather than documenting it means the question ids and the scored
// dimensions come from the code the loader validates against, so a person filling
// it in cannot be defeated by a typo in either.
func NewLabelSkeleton(set Set) LabelSkeleton {
	out := LabelSkeleton{
		Source: SourceSynthetic,
		Instructions: strings.Join([]string{
			"Calibration labels. Change `source` to `human` once these are your own verdicts.",
			"",
			"For each answer, judge the dimensions listed under it against the question's notes.",
			"Write your verdicts BEFORE reading the judge's report: agreement measured against",
			"a judgement you already saw measures suggestibility, not reliability.",
			"Set pass to true or false, and give one sentence of reason quoting the answer or a",
			"passage where it decides the verdict.",
			"",
			"The evaluation needs at least 30 labelled answers. Delete a question block you",
			"cannot judge rather than guessing at it.",
		}, "\n"),
		Answers: make([]LabelStub, 0, len(set.Questions)),
	}
	for _, q := range set.Questions {
		dims := JudgeDimensionsFor(q)
		verdicts := make([]Verdict, 0, len(dims))
		for _, d := range dims {
			verdicts = append(verdicts, Verdict{Dimension: d, Note: "TODO: one sentence"})
		}
		out.Answers = append(out.Answers, LabelStub{
			QuestionID: q.ID,
			Question:   strings.TrimSpace(q.Question),
			Verdicts:   verdicts,
		})
	}
	sort.Slice(out.Answers, func(i, j int) bool { return out.Answers[i].QuestionID < out.Answers[j].QuestionID })
	return out
}

// VerdictCount is how many individual verdicts the skeleton asks for.
func (s LabelSkeleton) VerdictCount() int {
	n := 0
	for _, a := range s.Answers {
		n += len(a.Verdicts)
	}
	return n
}

// Judged reports whether any label carries a real verdict, which is what makes a
// labels file worth comparing at all.
func (l Labels) Judged() int {
	n := 0
	for _, a := range l.Answers {
		if len(a.Verdicts) > 0 {
			n++
		}
	}
	return n
}
