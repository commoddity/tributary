package evals

import (
	"strings"
	"testing"
)

func readerReport() Report {
	return Report{
		Set: "s",
		QuestionSet: []Question{{
			ID:       "q1",
			Question: "Why does capital concentrate?",
			Notes:    "It must name the mechanism. It must not assert a figure without a source.",
		}},
		Questions: []Answer{{
			QuestionID: "q1",
			Question:   "Why does capital concentrate?",
			Text:       "Because the larger firm can afford machinery the smaller one cannot [1].",
			Passages: []Passage{
				{Number: 1, Title: "A Source", Text: "The larger firm can afford machinery the smaller one cannot."},
			},
			Judgement: Judgement{Verdicts: []Verdict{
				{Dimension: DimFaithfulness, Pass: true, Note: "UNIQUE-JUDGE-REASON"},
			}},
		}},
	}
}

// TestReaderReviewDoc_asksForVerdictsAndForUsefulness is the merge: one document, one pass
// through one answer, producing both the calibration and the specification.
//
// The prose-only version was the right question and fed nothing: the publishing gate still
// requires labelled answers, so a document that produced only prose could never satisfy it. The
// calibration sheet was the inverse, asking for verdicts in a volume nobody finishes.
func TestReaderReviewDoc_asksForVerdictsAndForUsefulness(t *testing.T) {
	doc := ReaderReviewDoc(ReaderReviewSettings{Report: readerReport()})

	// Calibration half: a bare verdict line per dimension, in the shape the importer reads.
	for _, d := range DefaultReviewDimensions() {
		blank := "- " + DimensionLabel(d) + ": PASS or FAIL — "
		if !strings.Contains(doc, blank) {
			t.Fatalf("no verdict line for %q:\n%s", DimensionLabel(d), doc)
		}
	}
	// Usefulness half: the questions that are a spec rather than a score.
	for _, want := range []string{
		"Would you use an answer like this?",
		"Was any of it wrong",
		"What a good answer has to contain.",
	} {
		if !strings.Contains(doc, want) {
			t.Fatalf("the doc is missing %q", want)
		}
	}
}

// TestReaderReviewDoc_cannotLeakTheJudgement keeps the verdicts independent. A reader who has
// seen the machine's opinion is agreeing or disagreeing, not judging.
func TestReaderReviewDoc_cannotLeakTheJudgement(t *testing.T) {
	doc := ReaderReviewDoc(ReaderReviewSettings{Report: readerReport()})
	for _, forbidden := range []string{"UNIQUE-JUDGE-REASON", "passed", "verdicts matched"} {
		if strings.Contains(strings.ToLower(doc), strings.ToLower(forbidden)) {
			t.Fatalf("the review doc reveals the machine's opinion: %q", forbidden)
		}
	}
}

// TestReaderReviewDoc_verdictReasonIsNotPrefilled is the trap that would silently poison every
// label: the importer reads everything after the dash as the reason, so putting the dimension's
// own question there fills the reason field with our words. A verdict whose reason is our
// sentence cannot be compared with the judge's reasoning, which is the whole point.
func TestReaderReviewDoc_verdictReasonIsNotPrefilled(t *testing.T) {
	doc := ReaderReviewDoc(ReaderReviewSettings{Report: readerReport()})
	for _, d := range DefaultReviewDimensions() {
		line := "- " + DimensionLabel(d) + ": PASS or FAIL — (your reason, in your own words)"
		if !strings.Contains(doc, line) {
			t.Fatalf("the verdict line for %q is not bare:\n%s", DimensionLabel(d), doc)
		}
	}
	// And the dimension explanations must not sit on a verdict line.
	for _, line := range strings.Split(doc, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "- ") {
			continue
		}
		if strings.Contains(line, "PASS or FAIL") && !strings.Contains(line, "(your reason") {
			t.Fatalf("a verdict line carries prefilled text: %q", line)
		}
	}
}

// TestReaderReviewDoc_roundTripsThroughTheImporter is the connection that was missing. A
// document nobody can import is not calibration, whatever it asks.
func TestReaderReviewDoc_roundTripsThroughTheImporter(t *testing.T) {
	doc := ReaderReviewDoc(ReaderReviewSettings{Report: readerReport()})
	// Fill in the verdicts as a person would.
	filled := strings.ReplaceAll(doc, "PASS or FAIL — (your reason, in your own words)", "PASS — checked against the standard")
	filled = strings.ReplaceAll(filled, "- Comprehensiveness: PASS — checked against the standard",
		"- Comprehensiveness: FAIL — it answered only the easy part")

	labels, problems, err := ParseFilledSheet(filled)
	if err != nil {
		t.Fatalf("the review doc does not import: %v", err)
	}
	if len(problems) != 0 {
		t.Fatalf("problems importing a fully filled sheet: %v", problems)
	}
	if len(labels.Answers) != 1 || labels.Answers[0].QuestionID != "q1" {
		t.Fatalf("imported %+v, want one answer for q1", labels.Answers)
	}
	if labels.Source != SourceHuman {
		t.Fatalf("imported source is %q, want human", labels.Source)
	}
	// The verdict must survive as a fail, not be lost or defaulted to a pass.
	got := labels.Answers[0].Verdicts
	if len(got) != len(DefaultReviewDimensions()) {
		t.Fatalf("imported %d verdicts, want %d: %+v", len(got), len(DefaultReviewDimensions()), got)
	}
	if got[0].Dimension != DimComprehensiveness || got[0].Pass {
		t.Fatalf("the comprehensiveness verdict was not imported as a fail: %+v", got[0])
	}
}

// TestReaderReviewDoc_scoresWhatTheJudgeScores is the condition that makes the labels useful.
//
// Calibration compares a reader's verdict with the judge's on the same dimension. A dimension
// the reader scores and the judge does not is a verdict with nothing to compare against, and it
// would be silently dropped by the agreement report — so the sheet would look complete and
// calibrate nothing.
func TestReaderReviewDoc_scoresWhatTheJudgeScores(t *testing.T) {
	// The research rubric is the widest one, and a reader's dimensions must be a subset.
	q := Question{Kind: KindTheory, Class: ClassGeneral, Mode: ModeResearch}
	judged := make(map[Dimension]bool, len(JudgeDimensionsFor(q)))
	for _, d := range JudgeDimensionsFor(q) {
		judged[d] = true
	}
	for _, d := range DefaultReviewDimensions() {
		if !judged[d] {
			t.Fatalf("%q is offered for labelling but the judge never scores a research answer on "+
				"it, so the verdict has nothing to compare against", d)
		}
	}
}

// TestReaderReviewDoc_omitsDimensionsNeedingEveryPassage records the reason faithfulness is not
// asked of a reader.
//
// Faithfulness needs every passage the answer was given. A review document prints one, because
// printing them all is the 1.4 MB sheet nobody finishes. Asking a reader to judge faithfulness
// from one passage makes their verdict a different question from the judge's, and comparing two
// different questions produces a number that looks like agreement and is not.
func TestReaderReviewDoc_omitsDimensionsNeedingEveryPassage(t *testing.T) {
	for _, d := range DefaultReviewDimensions() {
		switch d {
		case DimFaithfulness, DimCitationPrecision, DimAttributionCorrectness,
			DimProvenanceCompleteness, DimSectionFidelity, DimCitationScholarship,
			DimCitationMechanics:
			t.Fatalf("%q requires every supplied passage, so a reader shown one cannot judge it", d)
		}
	}
}

// TestReaderReviewDoc_unfinishedVerdictsAreReportedNotDefaulted keeps a blank line a task
// rather than a pass. Counting a blank as a pass would manufacture agreement nobody expressed.
func TestReaderReviewDoc_unfinishedVerdictsAreReportedNotDefaulted(t *testing.T) {
	doc := ReaderReviewDoc(ReaderReviewSettings{Report: readerReport()})
	labels, problems, err := ParseFilledSheet(doc)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(problems) == 0 {
		t.Fatal("a wholly blank sheet reported no problems, so blanks would import as verdicts")
	}
	if len(labels.Answers) != 0 {
		t.Fatalf("a blank sheet imported %d answers", len(labels.Answers))
	}
}

// TestReaderReviewDoc_passesTheWholeStandard is what makes the verdicts judgeable against the
// same text the machine used. A one-sentence summary of the standard would ask the reader to
// score against something the judge never saw.
func TestReaderReviewDoc_passesTheWholeStandard(t *testing.T) {
	r := readerReport()
	r.QuestionSet[0].Notes = "First requirement. Second requirement, which a summary would drop."
	doc := ReaderReviewDoc(ReaderReviewSettings{Report: r})
	if !strings.Contains(doc, "Second requirement, which a summary would drop.") {
		t.Fatalf("the standard was truncated:\n%s", doc)
	}
}

// TestReaderReviewDoc_defaultLimitIsSmall guards the reader's attention.
func TestReaderReviewDoc_defaultLimitIsSmall(t *testing.T) {
	r := Report{Questions: []Answer{}}
	for i := 0; i < 10; i++ {
		r.Questions = append(r.Questions, Answer{
			QuestionID: "q" + string(rune('0'+i)),
			Question:   "Question?",
			Text:       "An answer.",
		})
	}
	doc := ReaderReviewDoc(ReaderReviewSettings{Report: r})
	if got := strings.Count(doc, "**The answer.**"); got != DefaultReaderReviewLimit {
		t.Fatalf("the doc shows %d answers, want the default of %d", got, DefaultReaderReviewLimit)
	}
}
