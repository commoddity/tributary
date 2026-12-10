package evals

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/report"
)

// sampleReportForExtraction builds a report with enough prose to be readable.
func sampleReportForExtraction(question string) report.Report {
	return report.Report{
		Question: question,
		Summary:  "The argument runs through both works [1].",
		Sections: []report.Section{{
			ID: "sq1", Title: "The first mechanism",
			Blocks: []report.Block{{Text: "It is dispossession [1].", Footnotes: []int{1}}},
		}},
		Sources: []report.Source{{ChunkID: 11, DocumentID: 1, Title: "A Work",
			Quote: "It is dispossession."}},
	}
}

// answerWithScore builds a judged answer at a given pass rate.
func answerWithScore(id string, passed, total int) Answer {
	verdicts := make([]Verdict, 0, total)
	for i := 0; i < total; i++ {
		pass := i < passed
		note := "ok"
		if !pass {
			note = "failed"
		}
		verdicts = append(verdicts, Verdict{Dimension: AllDimensions[i%len(AllDimensions)], Pass: pass, Note: note})
	}
	rep := sampleReportForExtraction("Question " + id + "?")
	return Answer{
		QuestionID: id,
		Question:   "Question " + id + "?",
		Report:     &rep,
		Passages:   []Passage{{Number: 1, Title: "A Work", Text: "It is dispossession."}},
		Judgement:  Judgement{Verdicts: verdicts},
	}
}

// TestSamplesFromAnswer_keepsTheReport is the whole point: a score is not a document.
//
// An evaluation can say a report satisfied a rubric and still tell nobody whether a reader would
// use it. Without the report itself the run cannot produce anything a person can read, and the
// only evidence about usefulness stays a number produced by a model.
func TestSamplesFromAnswer_keepsTheReport(t *testing.T) {
	samples := SamplesFromAnswer([]Answer{answerWithScore("q1", 3, 4)})
	if len(samples) != 1 {
		t.Fatalf("got %d samples, want 1", len(samples))
	}
	s := samples[0]
	if s.QuestionID != "q1" {
		t.Fatalf("question id is %q", s.QuestionID)
	}
	if !strings.Contains(s.Report.Markdown(), "dispossession") {
		t.Fatal("the report was not carried")
	}
	if s.Score != 0.75 {
		t.Fatalf("score is %v, want 0.75", s.Score)
	}
	if len(s.Failed) != 1 {
		t.Fatalf("failed dimensions are %v, want one", s.Failed)
	}
}

// TestSamplesFromAnswer_skipsAnAnswerWithNoReport keeps a judged answer that came from an engine
// (which has no report) out of the document, rather than printing an empty heading.
func TestSamplesFromAnswer_skipsAnAnswerWithNoReport(t *testing.T) {
	a := answerWithScore("q1", 2, 2)
	a.Report = nil
	if got := SamplesFromAnswer([]Answer{a}); len(got) != 0 {
		t.Fatalf("an answer with no report produced %d samples", len(got))
	}
}

// TestPickSpread_coversTheRangeNotTheBest is the reason to read three reports at all.
//
// Three reports that all scored 15/15 tell a reader less than one strong, one middling and one
// weak: the point of reading them is to see where the system is good and where it is not, and a
// sample of the best cases cannot show that.
func TestPickSpread_coversTheRangeNotTheBest(t *testing.T) {
	answers := []Answer{
		answerWithScore("a", 5, 5),
		answerWithScore("b", 4, 5),
		answerWithScore("c", 3, 5),
		answerWithScore("d", 2, 5),
		answerWithScore("e", 1, 5),
	}
	picked := PickSpread(SamplesFromAnswer(answers), 3)
	if len(picked) != 3 {
		t.Fatalf("got %d reports, want 3", len(picked))
	}
	// One from each end and one from the middle, in ascending score order.
	if picked[0].Score != 0.2 {
		t.Fatalf("weakest is %v, want 0.2", picked[0].Score)
	}
	if picked[2].Score != 1.0 {
		t.Fatalf("strongest is %v, want 1.0", picked[2].Score)
	}
	if picked[1].Score <= picked[0].Score || picked[1].Score >= picked[2].Score {
		t.Fatalf("the middle pick is not between the ends: %v", picked[1].Score)
	}
}

// TestPickSpread_returnsEverythingWhenThereIsLittle stops a small run from being padded or
// silently truncated: with two reports there is nothing to choose between.
func TestPickSpread_returnsEverythingWhenThereIsLittle(t *testing.T) {
	answers := []Answer{answerWithScore("a", 5, 5), answerWithScore("b", 2, 5)}
	if got := PickSpread(SamplesFromAnswer(answers), 3); len(got) != 2 {
		t.Fatalf("got %d reports, want both", len(got))
	}
}

// TestRenderSamples_saysTheScoreIsNotAVerdict keeps a reader from treating the rubric number as
// the answer to "is this any use". The number is included because it helps a reader choose what
// to read, and it is labelled because otherwise it reads as a verdict.
func TestRenderSamples_saysTheScoreIsNotAVerdict(t *testing.T) {
	doc := RenderSamples(SamplesFromAnswer([]Answer{answerWithScore("q1", 3, 4)}))
	for _, want := range []string{
		"# Reports to read",
		"Machine score:",
		"not a verdict on usefulness",
		"Question q1?",
		"dispossession",
	} {
		if !strings.Contains(doc, want) {
			t.Fatalf("the document is missing %q:\n%s", want, doc)
		}
	}
}
