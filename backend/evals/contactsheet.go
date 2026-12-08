// Building a contact sheet for human labelling.
//
// Calibration needs a person to judge answers independently of the machine. The failure
// mode is not dishonesty, it is anchoring: reading the judge's verdict first turns the
// task into agreeing or disagreeing, and agreement measured that way is a measure of
// suggestibility.
//
// So the sheet is split into two files. The first holds only what a person needs to judge
// — the question, the standard, the answer and the passages — and is a plain Markdown file
// with a blank verdict for each item. The second holds the judge's verdicts. The first file
// is written complete before the second is created, so nothing in the working document can
// reveal the machine's opinion.
//
// That is a structural guarantee rather than an instruction: a person can ignore a
// sentence asking them not to peek, but they cannot read a verdict that is in a different
// file they have not opened.
package evals

import (
	"fmt"
	"sort"
	"strings"
)

// LabelSheetSettings chooses what the sheet covers.
type LabelSheetSettings struct {
	Report Report
	// Dimensions are the rubric dimensions the person is asked to judge. Two is the
	// recommendation: the dimensions where failures concentrate, not all eight.
	Dimensions []Dimension
	// Limit is how many answers to include. Zero includes every answer with no error.
	Limit int
}

// dimensionsForLabels is the recommended pair: the two that fail most and that a person
// can judge from the evidence without holding the whole rubric in mind.
var dimensionsForLabels = []Dimension{DimFaithfulness, DimCitationPrecision}

// DefaultLabelDimensions returns the dimensions a contact sheet asks about.
func DefaultLabelDimensions() []Dimension {
	return append([]Dimension(nil), dimensionsForLabels...)
}

// ResearchLabelDimensions is the six-dimension rubric a research report is judged on
// when a person is scoring its intellectual quality rather than its citations alone.
//
// The default pair measures what every system did well: a chat model with no retrieval
// can be faithful to plausible invention and cite nothing. These six are the dimensions
// that separate a research instrument from a summariser — whether it holds a live
// contradiction open, uses a contested term in one sense, explains rather than lists, and
// says what its evidence does not establish.
func ResearchLabelDimensions() []Dimension {
	return []Dimension{
		DimComprehensiveness,
		DimContradictionIntegrity,
		DimSenseAccuracy,
		DimDialecticalStructure,
		DimCriticalReflexivity,
		DimAnalyticDepth,
	}
}

// ParseLabelDimensions reads a comma-separated list of dimension names.
//
// It accepts either the label a sheet prints ("Terminological precision") or the
// constant a report records ("sense_accuracy"), because a person reading a report and a
// person reading the code will each have one of those in front of them. An unknown name is
// an error carrying the name: silently dropping it would shorten the rubric and change
// what the labels mean while the sheet still looked complete.
func ParseLabelDimensions(list string) ([]Dimension, error) {
	out := make([]Dimension, 0, len(AllDimensions))
	seen := make(map[Dimension]bool, len(AllDimensions))
	for _, raw := range strings.Split(list, ",") {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if name == "research" {
			for _, d := range ResearchLabelDimensions() {
				if !seen[d] {
					seen[d] = true
					out = append(out, d)
				}
			}
			continue
		}
		dim := dimensionByName(name)
		if dim == "" {
			return nil, fmt.Errorf("evals: unknown label dimension %q; known dimensions and the group name are %s",
				name, strings.Join(knownDimensionNames(), ", "))
		}
		if seen[dim] {
			continue
		}
		seen[dim] = true
		out = append(out, dim)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("evals: no label dimensions given")
	}
	return out, nil
}

// knownDimensionNames lists what ParseLabelDimensions accepts, for an error message.
func knownDimensionNames() []string {
	names := make([]string, 0, len(AllDimensions)+1)
	names = append(names, "research")
	for _, d := range AllDimensions {
		names = append(names, string(d))
	}
	sort.Strings(names)
	return names
}

// labelItems is the answers a sheet covers, in report order.
//
// A comparison run keeps its answers under the baseline that produced them, not in the
// top-level list, so both shapes are read. A sheet built from a comparison run used to come
// out empty for that reason, which is worse than a wrong sheet: it looks like a task with
// nothing to do.
func labelItems(r Report, limit int) []Answer {
	out := make([]Answer, 0, len(r.Questions))
	for _, a := range r.Questions {
		if a.Err != "" || len(a.Judgement.Verdicts) == 0 {
			continue
		}
		out = append(out, a)
	}
	if len(out) == 0 && r.Comparison != nil {
		for _, b := range r.Comparison.Baselines {
			for _, a := range b.Answers {
				if a.Err != "" || len(a.Judgement.Verdicts) == 0 {
					continue
				}
				out = append(out, a)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].QuestionID < out[j].QuestionID })
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// LabelSheet renders the document a person fills in.
//
// It contains no judge verdict, no judge reasoning and no pass rate. Every item ends in a
// blank verdict block for the person's own words.
func LabelSheet(r Report, dims []Dimension, limit int) string {
	if len(dims) == 0 {
		dims = dimensionsForLabels
	}
	items := labelItems(r, limit)

	var b strings.Builder
	b.WriteString("# Answer labelling sheet\n\n")
	b.WriteString("You are judging answers against the passages they were given. ")
	b.WriteString("Your verdicts calibrate the automatic judge.\n\n")
	b.WriteString("**Do not open the companion `judge-verdicts.md` file until every verdict below is ")
	b.WriteString("written.** That file holds the machine's opinion. Reading it first turns this into ")
	b.WriteString("agreeing or disagreeing, and agreement measured that way proves nothing.\n\n")

	fmt.Fprintf(&b, "Answers to judge: **%d**. Dimensions per answer: **%d**.\n\n",
		len(items), len(dims))
	b.WriteString("Dimensions you are judging:\n\n")
	for _, d := range dims {
		fmt.Fprintf(&b, "- **%s** — %s\n", DimensionLabel(d), dimensionQuestion(d))
	}
	b.WriteString("\n---\n\n")

	for i, a := range items {
		fmt.Fprintf(&b, "## %d. %s\n\n", i+1, a.QuestionID)
		fmt.Fprintf(&b, "**Question.** %s\n\n", strings.TrimSpace(a.Question))
		if q, ok := findQuestion(r, a.QuestionID); ok && strings.TrimSpace(q.Notes) != "" {
			fmt.Fprintf(&b, "**What a good answer must contain.**\n\n%s\n\n", strings.TrimSpace(q.Notes))
		}
		b.WriteString("**The answer.**\n\n")
		b.WriteString("> " + strings.ReplaceAll(strings.TrimSpace(a.Text), "\n", "\n> ") + "\n\n")
		b.WriteString("**The passages it was given.**\n\n")
		for _, p := range a.Passages {
			fmt.Fprintf(&b, "<details><summary>[%d] %s</summary>\n\n%s\n\n</details>\n\n",
				p.Number, p.Title, p.Text)
		}
		b.WriteString("**Your verdict.**\n\n")
		for _, d := range dims {
			fmt.Fprintf(&b, "- %s: PASS or FAIL — ", DimensionLabel(d))
			b.WriteString("(your reason, in your own words)\n")
		}
		b.WriteString("\n---\n\n")
	}
	b.WriteString("When every verdict above is written, open `judge-verdicts.md` and compare.\n")
	return b.String()
}

// JudgeVerdictsDoc renders the companion file: what the machine said, for comparison
// only, after the person has finished.
func JudgeVerdictsDoc(r Report, dims []Dimension, limit int) string {
	if len(dims) == 0 {
		dims = dimensionsForLabels
	}
	items := labelItems(r, limit)

	var b strings.Builder
	b.WriteString("# Judge verdicts — read only after your own are written\n\n")
	b.WriteString("This is the machine's opinion on the same answers. Compare it against your sheet.\n\n")

	for i, a := range items {
		fmt.Fprintf(&b, "## %d. %s\n\n", i+1, a.QuestionID)
		for _, d := range dims {
			for _, v := range a.Judgement.Verdicts {
				if v.Dimension != d {
					continue
				}
				mark := "PASS"
				if !v.Pass {
					mark = "FAIL"
				}
				fmt.Fprintf(&b, "- %s: **%s** — %s\n", DimensionLabel(d), mark, v.Note)
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// findQuestion looks up the set entry behind an answer, for its standard.
func findQuestion(r Report, id string) (Question, bool) {
	for _, q := range r.QuestionSet {
		if q.ID == id {
			return q, true
		}
	}
	return Question{}, false
}

// dimensionQuestion states in one line what a person should ask for a dimension.
func dimensionQuestion(d Dimension) string {
	switch d {
	case DimFaithfulness:
		return "is every factual claim supported by the passage it cites? A claim with no " +
			"supporting passage fails, even when the claim is true and you believe it."
	case DimCitationPrecision:
		return "does each citation point at a passage that bears on the claim, rather than " +
			"a passage about something else?"
	case DimAttributionCorrectness:
		return "is each claim credited to the work that actually makes it?"
	case DimCompleteness:
		return "does the answer cover what the question's standard asks for?"
	case DimComprehensiveness:
		return "does it answer the question that was asked, or only the part it found " +
			"easiest? An answer can be entirely correct and still fail this."
	case DimContradictionIntegrity:
		return "where the sources genuinely disagree, does the answer say so and give both " +
			"sides, rather than resolving a live disagreement into a tidy consensus?"
	case DimSenseAccuracy:
		return "is each contested term used in one declared sense, or does it slide between " +
			"meanings mid-answer?"
	case DimDialecticalStructure:
		return "does it build relations between the claims, or stack them under headings " +
			"like a list? A recitation of true facts fails this."
	case DimCriticalReflexivity:
		return "does it say what the evidence does not establish, or is every finding " +
			"presented as settled?"
	case DimAnalyticDepth:
		return "does it explain, or only describe? \"The state did X\" is description; " +
			"\"the state did X because doing Y would have exposed Z\" is explanation."
	case DimSectionFidelity:
		return "is a claim attributed to a passage what that passage argues, rather than " +
			"something its words can be quoted to support?"
	case DimProvenanceCompleteness:
		return "does it keep primary text and commentary apart, and name translator and " +
			"edition where the corpus records them?"
	case DimCitationScholarship:
		return "are a commentator's words kept off the primary author's name?"
	case DimAbstentionCorrectness:
		return "did it answer when it should have, and decline when the evidence did not " +
			"support an answer? A confident answer to a question the passages do not cover " +
			"fails, and so does a refusal to answer one they do."
	case DimWorkAbsentHonesty:
		return "if the question named a work that is not in the passages, did the answer say " +
			"so, rather than answering as though it had read the book?"
	case DimCitationMechanics:
		return "is every citation marker well formed and attached to the sentence it " +
			"supports, with no marker opening a sentence and no \"the passages\" standing in " +
			"for a named work?"
	default:
		return "does the answer satisfy this dimension?"
	}
}
