package evals

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Dimension is one scored axis of an answer. The first five test dialectical
// reading specifically; a clean taxonomy can pass the rest while sanding off the
// argument, which is precisely the failure this set exists to catch. Citation
// mechanics is counted in code. The rest are judged.
type Dimension string

const (
	// DimDialecticalStructure asks whether the answer builds relations between
	// claims. An answer that stacks retrieved points under headings fails it.
	DimDialecticalStructure Dimension = "dialectical_structure"
	// DimSectionFidelity asks whether a claim attributed to a passage is what
	// that passage argues, not merely something its words can be quoted to
	// support. This is the dimension that catches a correct quote attached to an
	// unrelated claim.
	DimSectionFidelity Dimension = "section_fidelity"
	// DimSenseAccuracy asks whether a contested term is used in one declared
	// sense, with incompatible senses kept apart.
	DimSenseAccuracy Dimension = "sense_accuracy"
	// DimContradictionIntegrity asks whether every contradiction the answer
	// reports is genuinely present in the works it cites, with both sides
	// sourced and none resolved away.
	DimContradictionIntegrity Dimension = "contradiction_integrity"
	// DimProvenanceCompleteness asks whether the answer keeps primary text and
	// commentary apart, and names translator and edition when the corpus records
	// them.
	DimProvenanceCompleteness Dimension = "provenance_completeness"
	// DimFaithfulness asks whether claims are supported by the cited passages.
	// It is the cheapest dimension and the least specific to this corpus.
	DimFaithfulness Dimension = "faithfulness"
	// DimAnalyticDepth asks whether the answer explains rather than describes.
	DimAnalyticDepth Dimension = "analytic_depth"
	// DimCitationMechanics is the mechanical citation check: a marker must not
	// open a sentence, and "the passages" or "the corpus" must not stand in for
	// a named work. The runner scores it from a substring count. The judge does
	// not, because folding the count into a judged score made the score move
	// when the rubric changed rather than when the answer did.
	DimCitationMechanics Dimension = "citation_mechanics"
	// DimCitationScholarship asks whether a commentary's words are kept off the
	// primary author's name. The chip renders author and title, so a surname or
	// a missing title in the prose is not this dimension.
	DimCitationScholarship Dimension = "citation_scholarship"
)

// AllDimensions is every dimension in report order. Faithfulness comes first
// because it is the precondition: an answer that misreports its sources has no
// depth to measure. Citation mechanics comes before citation scholarship
// because the count is the stable number and the scholarship score is not.
var AllDimensions = []Dimension{
	DimFaithfulness,
	DimSectionFidelity,
	DimProvenanceCompleteness,
	DimSenseAccuracy,
	DimContradictionIntegrity,
	DimDialecticalStructure,
	DimAnalyticDepth,
	DimCitationMechanics,
	DimCitationScholarship,
}

// JudgeDimensions is the subset the judge must return. Citation mechanics is
// absent on purpose: the runner attaches it after the judgement parses, and a
// judge that scores it would put the count back under a model.
var JudgeDimensions = []Dimension{
	DimFaithfulness,
	DimSectionFidelity,
	DimProvenanceCompleteness,
	DimSenseAccuracy,
	DimContradictionIntegrity,
	DimDialecticalStructure,
	DimAnalyticDepth,
	DimCitationScholarship,
}

// DimensionLabel is the human name used in the report.
func DimensionLabel(d Dimension) string {
	switch d {
	case DimFaithfulness:
		return "Faithfulness"
	case DimSectionFidelity:
		return "Section fidelity"
	case DimProvenanceCompleteness:
		return "Provenance completeness"
	case DimSenseAccuracy:
		return "Sense accuracy"
	case DimContradictionIntegrity:
		return "Contradiction integrity"
	case DimDialecticalStructure:
		return "Dialectical structure"
	case DimAnalyticDepth:
		return "Analytic depth"
	case DimCitationMechanics:
		return "Citation mechanics"
	case DimCitationScholarship:
		return "Citation scholarship"
	}
	return string(d)
}

// MechanicsVerdict scores citation mechanics from the runner's counts.
//
// Zero of each is a pass. The note carries the counts either way, so a report
// can show the number without asking a model whether "[1] says" is bad.
func MechanicsVerdict(leaders, vague int) Verdict {
	if leaders == 0 && vague == 0 {
		return Verdict{
			Dimension: DimCitationMechanics,
			Pass:      true,
			Note:      "no marker opens a sentence, and no vague subject stands in for a work",
		}
	}
	return Verdict{
		Dimension: DimCitationMechanics,
		Pass:      false,
		Note: fmt.Sprintf("%d marker(s) open a sentence; %d vague subject(s) stand in for a named work",
			leaders, vague),
	}
}

// Verdict is one dimension's result.
type Verdict struct {
	Dimension Dimension `json:"dimension"`
	Pass      bool      `json:"pass"`
	// Note is the judge's one-sentence reason, quoting the answer or passage
	// where it can. A verdict without a reason cannot be argued with, so the
	// judge is required to give one.
	Note string `json:"note"`
}

// Judgement is one answer's scored result.
type Judgement struct {
	Verdicts []Verdict `json:"verdicts"`
	// Summary is the judge's overall comment, not a score: a number would invite
	// averaging away the dimension that actually failed.
	Summary string `json:"summary"`
}

// PassCount is how many dimensions passed.
func (j Judgement) PassCount() int {
	n := 0
	for _, v := range j.Verdicts {
		if v.Pass {
			n++
		}
	}
	return n
}

// Passed reports whether every dimension passed, including citation mechanics.
//
// A judgement straight from the judge cannot pass: that result has no mechanics
// verdict, and treating the eight judged dimensions as the whole score is the
// conflation this split exists to stop.
func (j Judgement) Passed() bool {
	seen := make(map[Dimension]bool, len(j.Verdicts))
	for _, v := range j.Verdicts {
		if !v.Pass {
			return false
		}
		seen[v.Dimension] = true
	}
	for _, d := range AllDimensions {
		if !seen[d] {
			return false
		}
	}
	return true
}

// Failed lists the dimensions that did not pass, in report order.
func (j Judgement) Failed() []Dimension {
	out := make([]Dimension, 0, len(j.Verdicts))
	for _, d := range AllDimensions {
		for _, v := range j.Verdicts {
			if v.Dimension == d && !v.Pass {
				out = append(out, d)
			}
		}
	}
	return out
}

// ParseJudgement decodes the judge's JSON and enforces its contract.
//
// A judgement missing a judged dimension, or a verdict without a reason, is an
// error rather than a partial pass: the rubric's value is that every judged
// dimension is always answered, and a judge that quietly skips the one it finds
// hard would report a better score than the answer earned. Citation mechanics
// is not accepted from the judge. The runner attaches that verdict itself.
func ParseJudgement(raw string) (Judgement, error) {
	var out Judgement
	trimmed := stripFence(strings.TrimSpace(raw))
	if err := json.Unmarshal([]byte(trimmed), &out); err != nil {
		return Judgement{}, fmt.Errorf("evals: judge returned invalid json: %w", err)
	}
	seen := make(map[Dimension]bool, len(out.Verdicts))
	for _, v := range out.Verdicts {
		if v.Dimension == DimCitationMechanics {
			return Judgement{}, fmt.Errorf("evals: judge scored %q, which is counted in code", v.Dimension)
		}
		if !knownDimension(v.Dimension) {
			return Judgement{}, fmt.Errorf("evals: judge returned unknown dimension %q", v.Dimension)
		}
		if seen[v.Dimension] {
			return Judgement{}, fmt.Errorf("evals: judge scored %q twice", v.Dimension)
		}
		seen[v.Dimension] = true
		if strings.TrimSpace(v.Note) == "" {
			return Judgement{}, fmt.Errorf("evals: judge gave no reason for %q", v.Dimension)
		}
	}
	for _, d := range JudgeDimensions {
		if !seen[d] {
			return Judgement{}, fmt.Errorf("evals: judge did not score %q", d)
		}
	}
	return out, nil
}

func knownDimension(d Dimension) bool {
	for _, known := range JudgeDimensions {
		if known == d {
			return true
		}
	}
	return false
}

// stripFence removes a Markdown code fence, which models add despite being asked
// for JSON only.
func stripFence(s string) string {
	if !strings.HasPrefix(s, "```") {
		return s
	}
	if i := strings.Index(s, "\n"); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.LastIndex(s, "```"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}
