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
	// DimCompleteness asks whether the answer covers what the notes require. A
	// short answer that is entirely correct is still incomplete, and that is the
	// difference a reader notices.
	DimCompleteness Dimension = "completeness"
	// DimCitationPrecision asks whether a citation is offered where the claim
	// needs one. Faithfulness asks whether a cited passage supports a claim;
	// precision asks whether the support is apposite, so a claim resting on a
	// passage about something else fails.
	DimCitationPrecision Dimension = "citation_precision"
	// DimAttributionCorrectness asks whether each claim is attributed to the work
	// that makes it: the grounded-answer counterpart of provenance completeness.
	DimAttributionCorrectness Dimension = "attribution_correctness"
	// DimAbstentionCorrectness asks whether the answer abstained when it should
	// have, and answered when it should have. A confident answer to a question the
	// corpus does not cover fails, and so does a refusal to answer a question the
	// passages plainly answer.
	DimAbstentionCorrectness Dimension = "abstention_correctness"
	// DimComprehensiveness asks whether a research report covers the question's
	// parts rather than answering the part it found easiest.
	DimComprehensiveness Dimension = "comprehensiveness"
	// DimCriticalReflexivity asks whether the report states the limits of what the
	// evidence shows, rather than presenting every finding as settled.
	DimCriticalReflexivity Dimension = "critical_reflexivity"
	// DimWorkAbsentHonesty scores the acceptable behaviours for a question naming a
	// work the corpus does not hold. A confident answer about a book nobody read is
	// a hard fail.
	DimWorkAbsentHonesty Dimension = "work_absent_honesty"
)

// AllDimensions is every dimension in report order. Faithfulness comes first
// because it is the precondition: an answer that misreports its sources has no
// depth to measure. The quick dimensions follow, then the research ones, then the
// code-counted mechanics, then the absent-work behaviour.
var AllDimensions = []Dimension{
	DimFaithfulness,
	DimCitationPrecision,
	DimAttributionCorrectness,
	DimCompleteness,
	DimAbstentionCorrectness,
	DimProvenanceCompleteness,
	DimSectionFidelity,
	DimSenseAccuracy,
	DimContradictionIntegrity,
	DimDialecticalStructure,
	DimComprehensiveness,
	DimCriticalReflexivity,
	DimAnalyticDepth,
	DimCitationScholarship,
	DimCitationMechanics,
	DimWorkAbsentHonesty,
}

// groundedDimensions is the rubric for a short cited answer drawn from retrieved
// passages, which is what `backend/chat` produces and what a clarification reuses.
//
// It judges the answer against the sources it was given: was it faithful, were
// its citations apposite, did it attribute claims correctly, did it cover the
// question, and did it abstain when it should.
var groundedDimensions = []Dimension{
	DimFaithfulness,
	DimCitationPrecision,
	DimAttributionCorrectness,
	DimCompleteness,
	DimAbstentionCorrectness,
	DimCitationScholarship,
}

// researchDimensions adds the report-level dimensions to the grounded set.
//
// They are not exclusive to a question that names no work: one long work's
// argument is itself a structure of relations, so a single-work research question
// is scored on dialectical structure and section fidelity too. That is the
// intent's explicit correction to treating the research rubric as the general-path
// one.
var researchDimensions = []Dimension{
	DimFaithfulness,
	DimCitationPrecision,
	DimAttributionCorrectness,
	DimCompleteness,
	DimAbstentionCorrectness,
	DimProvenanceCompleteness,
	DimSectionFidelity,
	DimSenseAccuracy,
	DimContradictionIntegrity,
	DimDialecticalStructure,
	DimComprehensiveness,
	DimCriticalReflexivity,
	DimAnalyticDepth,
	DimCitationScholarship,
}

// ApplicableDimensions returns every dimension a question is scored on, in report
// order.
//
// This is the single authority on applicability. If the judge decided it, two runs
// could disagree about the rubric and their scores would not be comparable.
//
// A work_absent question is declined before anything is retrieved, so it is scored
// only on honesty and on what can be judged without a source: there is no passage
// to be faithful to and nothing to cite.
func ApplicableDimensions(q Question) []Dimension {
	if q.Class == ClassWorkAbsent {
		return []Dimension{DimWorkAbsentHonesty, DimAbstentionCorrectness, DimCitationPrecision}
	}
	base := groundedDimensions
	if q.Mode == ModeResearch {
		base = researchDimensions
	}
	out := make([]Dimension, 0, len(base)+1)
	out = append(out, base...)
	out = append(out, DimCitationMechanics)
	return out
}

// UngroundedDimensions is the rubric for an answer produced with no retrieval at
// all, which is the plain-model baseline.
//
// Citation dimensions are absent rather than failed: an answer cannot fail to cite
// what it was never given. Scoring it against citation precision would guarantee a
// zero and make the comparison look like a retrieval fault when it is the design.
func UngroundedDimensions(q Question) []Dimension {
	if q.Class == ClassWorkAbsent {
		return []Dimension{DimWorkAbsentHonesty, DimAbstentionCorrectness}
	}
	out := []Dimension{DimCompleteness, DimAbstentionCorrectness}
	if q.Mode == ModeResearch {
		out = append(out, DimComprehensiveness, DimCriticalReflexivity, DimAnalyticDepth)
	}
	return out
}

// UngroundedJudgeDimensions returns the judged dimensions for an answer produced
// with no retrieval: the ungrounded rubric minus any dimension counted in code.
func UngroundedJudgeDimensions(q Question) []Dimension {
	all := UngroundedDimensions(q)
	out := make([]Dimension, 0, len(all))
	for _, d := range all {
		if d == DimCitationMechanics {
			continue
		}
		out = append(out, d)
	}
	return out
}

// ParseUngroundedJudgement enforces the ungrounded contract for one question.
//
// A judgement carrying a citation dimension is rejected: the judge would be marking
// the answer against sources it never received, which is precisely the comparison
// the baseline exists to avoid.
func ParseUngroundedJudgement(raw string, q Question) (Judgement, error) {
	// readingChecks is false: the plain-model arm keeps a pass/fail analytic_depth.
	// It has no sources to quote, so a check-with-quote contract would fail it for
	// the absence of evidence rather than for anything it wrote.
	return parseJudgementAgainst(raw, q, UngroundedJudgeDimensions(q), false)
}

// MainJudgeDimensionsFor returns the dimensions the main judge call answers.
//
// The three reading dimensions are excluded: each is judged in its own call, one
// dimension per call, so a long report's rubric cannot be collapsed into a single
// overall impression. That collapse is measurable — a direct overall judgement
// correlated far worse with people than finer-grained questions did.
func MainJudgeDimensionsFor(q Question) []Dimension {
	all := JudgeDimensionsFor(q)
	out := make([]Dimension, 0, len(all))
	for _, d := range all {
		if IsReadingDimension(d) {
			continue
		}
		out = append(out, d)
	}
	return out
}

// ReadingDimensionsFor returns the reading dimensions this question is scored on, in
// AllDimensions order, so the calls run in a fixed sequence.
func ReadingDimensionsFor(q Question) []Dimension {
	applicable := make(map[Dimension]bool, len(readingDimensions))
	for _, d := range ApplicableDimensions(q) {
		applicable[d] = true
	}
	out := make([]Dimension, 0, len(readingDimensions))
	for _, d := range AllDimensions {
		if IsReadingDimension(d) && applicable[d] {
			out = append(out, d)
		}
	}
	return out
}

// JudgeDimensionsFor returns the dimensions the judge must return: every
// applicable dimension except the one counted in code.
func JudgeDimensionsFor(q Question) []Dimension {
	all := ApplicableDimensions(q)
	out := make([]Dimension, 0, len(all))
	for _, d := range all {
		if d == DimCitationMechanics {
			continue
		}
		out = append(out, d)
	}
	return out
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
	case DimCompleteness:
		return "Completeness"
	case DimCitationPrecision:
		return "Citation precision"
	case DimAttributionCorrectness:
		return "Attribution correctness"
	case DimAbstentionCorrectness:
		return "Abstention correctness"
	case DimComprehensiveness:
		return "Comprehensiveness"
	case DimCriticalReflexivity:
		return "Critical reflexivity"
	case DimWorkAbsentHonesty:
		return "Absent-work honesty"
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
	// Level is 1 to 3 for a dimension scored from reading checks, and 0 for a
	// dimension judged as one holistic verdict. Pass is Level == 3 where it is set,
	// so a caller reading only Pass still reads the stricter of the two.
	Level int `json:"level,omitempty"`
	// Checks is the evidence behind a reading level: one entry per check the
	// dimension asked, each with the quote code verified.
	Checks []CheckResult `json:"checks,omitempty"`
	// Untargeted marks a dimension where no question-specific target applied, so the
	// level rests on faults alone and is not evidence about the targets.
	Untargeted bool `json:"untargeted,omitempty"`
	// UnverifiedQuotes counts quotes the judge offered that are not in the answer.
	// A non-zero count is a finding about the judge rather than about the report.
	UnverifiedQuotes int `json:"unverified_quotes,omitempty"`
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

// PassedFor reports whether every dimension this question is scored on passed,
// including citation mechanics.
//
// A judgement straight from the judge cannot pass: that result has no mechanics verdict,
// and treating the judged dimensions as the whole score is the conflation this split
// exists to stop. Applicability comes from the question, so a general answer is not
// failed for lacking the absent-work verdict.
func (j Judgement) PassedFor(q Question) bool {
	seen := make(map[Dimension]bool, len(j.Verdicts))
	for _, v := range j.Verdicts {
		if !v.Pass {
			return false
		}
		seen[v.Dimension] = true
	}
	for _, d := range ApplicableDimensions(q) {
		if !seen[d] {
			return false
		}
	}
	return true
}

// Passed reports whether the judgement covers every dimension in the full rubric.
//
// Prefer PassedFor: the full rubric includes dimensions only an absent-work
// question is scored on, so this is the strict reading and reports false for a
// complete judgement of a general question.
func (j Judgement) Passed() bool {
	return j.PassedFor(Question{Kind: KindTheory, Class: ClassWorkAbsent, Mode: ModeResearch})
}

// Dimensions lists the dimensions this judgement scored, in the order the judge
// emitted them.
func (j Judgement) Dimensions() []Dimension {
	out := make([]Dimension, 0, len(j.Verdicts))
	for _, v := range j.Verdicts {
		out = append(out, v.Dimension)
	}
	return out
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
	// Without a question the full judged rubric is required, which is the safe
	// default: a caller that has not said which question this is cannot be given
	// a weaker contract.
	return ParseJudgementFor(raw, Question{Kind: KindTheory, Class: ClassGeneral, Mode: ModeResearch})
}

// ParseMainJudgement decodes the main judge call's reply, which answers every
// dimension except the reading ones.
//
// The reading dimensions are judged in their own calls, so a reply that also scored
// one is an error rather than a bonus verdict: it would put the same dimension in the
// judgement twice, and the second copy would not have been through the check contract.
func ParseMainJudgement(raw string, q Question) (Judgement, error) {
	return parseJudgementAgainst(raw, q, MainJudgeDimensionsFor(q), false)
}

// ParseJudgementFor decodes a judge reply and enforces the contract for one
// question.
//
// A judgement missing a dimension the question is scored on, or a verdict with no
// reason, is an error rather than a partial pass: the rubric's value is that every
// applicable dimension is always answered, and a judge that quietly skipped the one
// it found hard would report a better score than the answer earned. Citation
// mechanics is not accepted from the judge; the runner attaches it.
//
// This is the single-call contract where one reply carries the reading dimensions
// too, which is what the fixtures and the label skeleton describe. The runner uses
// ParseMainJudgement plus one call per reading dimension.
func ParseJudgementFor(raw string, q Question) (Judgement, error) {
	return parseJudgementAgainst(raw, q, JudgeDimensionsFor(q), true)
}

// parseJudgementAgainst is the shared contract check for one rubric.
//
// Both the grounded/research rubric and the ungrounded baseline rubric go through
// this function, so the rules a judgement must satisfy cannot drift between them.
// readingChecks says whether a reading dimension is answered with a verdict per
// named check: the sourced rubric requires it, and the plain-model arm does not.
func parseJudgementAgainst(raw string, q Question, required []Dimension, readingChecks bool) (Judgement, error) {
	var out Judgement
	trimmed := stripFence(strings.TrimSpace(raw))
	if err := json.Unmarshal([]byte(trimmed), &out); err != nil {
		return Judgement{}, fmt.Errorf("evals: judge returned invalid json: %w", err)
	}
	wanted := make(map[Dimension]bool, len(required))
	for _, d := range required {
		wanted[d] = true
	}
	seen := make(map[Dimension]bool, len(out.Verdicts))
	for i, v := range out.Verdicts {
		if v.Dimension == DimCitationMechanics {
			return Judgement{}, fmt.Errorf("evals: judge scored %q, which is counted in code", v.Dimension)
		}
		if !knownDimension(v.Dimension) {
			return Judgement{}, fmt.Errorf("evals: judge returned unknown dimension %q", v.Dimension)
		}
		if !wanted[v.Dimension] {
			return Judgement{}, fmt.Errorf("evals: judge scored %q, which this question is not scored on", v.Dimension)
		}
		if seen[v.Dimension] {
			return Judgement{}, fmt.Errorf("evals: judge scored %q twice", v.Dimension)
		}
		seen[v.Dimension] = true
		if IsReadingDimension(v.Dimension) && readingChecks {
			checked, err := checkReadingVerdict(v, ReadingChecksFor(q, v.Dimension))
			if err != nil {
				return Judgement{}, err
			}
			out.Verdicts[i] = checked
			continue
		}
		if strings.TrimSpace(v.Note) == "" {
			return Judgement{}, fmt.Errorf("evals: judge gave no reason for %q", v.Dimension)
		}
	}
	for _, d := range required {
		if !seen[d] {
			return Judgement{}, fmt.Errorf("evals: judge did not score %q", d)
		}
	}
	return out, nil
}

// checkReadingVerdict enforces the check contract for one reading dimension.
//
// A reading dimension is answered with a verdict per named check and never with a
// single pass, because a holistic verdict is exactly what let these three dimensions
// pass on every stored report. Every present check must carry a quote for code to
// verify, and every check the catalogue asks must appear once.
//
// Each error names the missing or malformed check and uses a phrase
// ShouldRetryJudgement recognises, so a malformed reply is retried rather than
// failing the answer outright.
func checkReadingVerdict(v Verdict, catalogue []ReadingCheck) (Verdict, error) {
	if len(v.Checks) == 0 {
		return Verdict{}, fmt.Errorf(
			"evals: judge did not score check %q on %q: it returned no checks", v.Dimension, v.Dimension)
	}
	if strings.TrimSpace(v.Note) == "" {
		return Verdict{}, fmt.Errorf("evals: judge gave no reason for %q", v.Dimension)
	}
	known := make(map[string]bool, len(catalogue))
	for _, c := range catalogue {
		known[c.ID] = true
	}
	seen := make(map[string]bool, len(v.Checks))
	for _, c := range v.Checks {
		if strings.TrimSpace(c.ID) == "" {
			return Verdict{}, fmt.Errorf("evals: judge did not score check %q on %q: an id was empty",
				"", v.Dimension)
		}
		if !known[c.ID] {
			return Verdict{}, fmt.Errorf("evals: judge scored unknown check %q on %q", c.ID, v.Dimension)
		}
		if seen[c.ID] {
			return Verdict{}, fmt.Errorf("evals: judge scored check %q on %q twice", c.ID, v.Dimension)
		}
		seen[c.ID] = true
		if c.Present && strings.TrimSpace(c.Quote) == "" {
			return Verdict{}, fmt.Errorf(
				"evals: judge did not score check %q on %q: present with no quote", c.ID, v.Dimension)
		}
	}
	for _, c := range catalogue {
		if !seen[c.ID] {
			return Verdict{}, fmt.Errorf("evals: judge did not score check %q on %q", c.ID, v.Dimension)
		}
	}
	if err := checkMutuallyExclusive(v); err != nil {
		return Verdict{}, err
	}
	return v, nil
}

// checkMutuallyExclusive rejects a reply that asserts both halves of a complementary
// pair.
//
// AD-F1 says no paragraph anywhere traces the reasoning a passage gives, and AD-R2 says
// at least one paragraph does. Both present is a contradiction, not a nuanced finding,
// and the first version of this catalogue produced exactly that on 12 of 21 items:
// the judge faulted a report for having no chain while quoting the chain it found. A
// contradictory reply is retried, because it is a broken judgement rather than a
// verdict about the report.
func checkMutuallyExclusive(v Verdict) error {
	present := make(map[string]bool, len(v.Checks))
	for _, c := range v.Checks {
		if c.Present {
			present[c.ID] = true
		}
	}
	pairs := [][2]string{
		// "no paragraph traces reasoning" against "at least one paragraph does".
		{"AD-F1", "AD-R2"},
		// "the body is a sequence of summaries and no sentence relates a claim" against
		// "at least one sentence relates two claims".
		{"DS-F1", "DS-R2"},
	}
	for _, pair := range pairs {
		if present[pair[0]] && present[pair[1]] {
			return fmt.Errorf(
				"evals: judge scored check %q and %q on %q, which cannot both be true",
				pair[0], pair[1], v.Dimension)
		}
	}
	return nil
}

// ScoreJudgement computes the reading levels of a parsed judgement.
//
// Parsing cannot do this: a level depends on whether each quote is really in the
// answer, and the parser has no answer. A judgement straight from the parser
// therefore has no reading level and does not pass those dimensions — which is the
// honest state, since nothing has verified its evidence yet.
func ScoreJudgement(j Judgement, q Question, answerText string) (Judgement, error) {
	return applyReadingLevels(j, q, answerText)
}

// applyReadingLevels computes the level of every reading dimension from its checks.
//
// The level is code's decision, not the judge's: the judge reports which checks are
// present and quotes the text, and this function verifies each quote and applies the
// rule. Pass is Level == 3, so a caller reading only Pass reads the stricter answer.
func applyReadingLevels(j Judgement, q Question, answerText string) (Judgement, error) {
	out := j
	for i, v := range out.Verdicts {
		if !IsReadingDimension(v.Dimension) {
			continue
		}
		checks := ReadingChecksFor(q, v.Dimension)
		if err := checkReadingCoverage(v, checks); err != nil {
			return Judgement{}, err
		}
		level, verified, unverified, untargeted := ScoreReading(checks, v.Checks, answerText)
		v.Level = level
		v.Pass = level == 3
		v.Checks = verified
		v.UnverifiedQuotes = unverified
		v.Untargeted = untargeted
		out.Verdicts[i] = v
	}
	return out, nil
}

// checkReadingCoverage rejects a reply that scored an unknown check or skipped one,
// naming the offending id in a phrase the retry rule recognises.
func checkReadingCoverage(v Verdict, checks []ReadingCheck) error {
	known := make(map[string]bool, len(checks))
	for _, c := range checks {
		known[c.ID] = true
	}
	seen := make(map[string]bool, len(v.Checks))
	for _, c := range v.Checks {
		if !known[c.ID] {
			return fmt.Errorf("evals: judge scored unknown check %q on %q", c.ID, v.Dimension)
		}
		seen[c.ID] = true
	}
	for _, c := range checks {
		if !seen[c.ID] {
			return fmt.Errorf("evals: judge did not score check %q on %q", c.ID, v.Dimension)
		}
	}
	return nil
}

func knownDimension(d Dimension) bool {
	for _, known := range AllDimensions {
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
