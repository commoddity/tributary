package evals

import (
	"strings"
	"testing"
)

func readerReport() Report {
	return Report{
		Set: "s",
		QuestionSet: []Question{{
			ID: "q1", Question: "Why does capital concentrate?", Notes: "It must name the mechanism. It must not assert a figure without a source.",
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

// TestReaderReviewDoc_asksTheReaderAndNothingElse is the point of the document: it is for
// a person deciding whether an answer was any use, not for calibrating a judge.
//
// So it must carry the question and the answer, and must not carry a dimension name, a
// machine verdict, or a pass rate. A reader shown the rubric starts scoring in our
// vocabulary instead of reporting what they actually thought.
func TestReaderReviewDoc_asksTheReaderAndNothingElse(t *testing.T) {
	doc := ReaderReviewDoc(ReaderReviewSettings{Report: readerReport()})

	for _, forbidden := range []string{"UNIQUE-JUDGE-REASON", "Faithfulness", "dialectical_structure", "passed", "verdict"} {
		if strings.Contains(strings.ToLower(doc), strings.ToLower(forbidden)) {
			t.Fatalf("the review doc contains %q, which belongs to the calibration sheet", forbidden)
		}
	}
	for _, required := range []string{
		"Why does capital concentrate?",
		"Because the larger firm can afford machinery",
		"A Source",
		"Did it answer the question",
	} {
		if !strings.Contains(doc, required) {
			t.Fatalf("the review doc is missing %q", required)
		}
	}
}

// TestReaderReviewDoc_defaultLimitIsSmall guards the reader's attention. A document with
// thirty answers is one nobody finishes carefully, and a half-read answer produces a
// confident wrong opinion.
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
	if got := strings.Count(doc, "### The answer"); got != DefaultReaderReviewLimit {
		t.Fatalf("the doc shows %d answers, want the default of %d", got, DefaultReaderReviewLimit)
	}
}

// TestReaderReviewDoc_showsOnePassageToSpotCheck gives the reader one claim to verify by
// hand, because that is what tells us whether the citation apparatus is honest, and it
// costs a minute rather than an hour.
func TestReaderReviewDoc_showsOnePassageToSpotCheck(t *testing.T) {
	doc := ReaderReviewDoc(ReaderReviewSettings{Report: readerReport()})
	if !strings.Contains(doc, "One citation to check by hand") {
		t.Fatal("the doc gives the reader nothing to verify")
	}
	if !strings.Contains(doc, "Does that passage support the claim") {
		t.Fatal("the spot-check asks no question")
	}
}

// TestReaderReviewDoc_prefersTheGroundedArm is about which answer a reader would actually
// receive. A comparison run holds an ungrounded arm too, and showing that one would ask the
// reader to review an answer the product never gives.
func TestReaderReviewDoc_prefersTheGroundedArm(t *testing.T) {
	r := Report{Comparison: &Comparison{Baselines: []BaselineResult{
		{Baseline: BaselinePlainLLM, Answers: []Answer{{
			QuestionID: "q1", Question: "Q?", Text: "GROUNDLESS-ANSWER",
		}}},
		{Baseline: BaselineGrounded, Answers: []Answer{{
			QuestionID: "q1", Question: "Q?", Text: "GROUNDED-ANSWER",
		}}},
	}}}
	doc := ReaderReviewDoc(ReaderReviewSettings{Report: r})
	if !strings.Contains(doc, "GROUNDED-ANSWER") {
		t.Fatal("the review doc did not use the grounded arm")
	}
	if strings.Contains(doc, "GROUNDLESS-ANSWER") {
		t.Fatal("the review doc showed the ungrounded arm, which the product never gives a reader")
	}
}

// TestTruncateRunes_doesNotSplitACharacter keeps the spot-check from printing a broken rune
// at the cut, which reads as corruption in a document meant to build trust.
func TestTruncateRunes_doesNotSplitACharacter(t *testing.T) {
	// Multi-byte characters, cut in the middle of one.
	got := truncateRunes("ααααα", 3)
	if !strings.HasPrefix(got, "ααα") {
		t.Fatalf("got %q", got)
	}
	if !strings.HasSuffix(got, "…") {
		t.Fatalf("the truncation is not marked: %q", got)
	}
}
