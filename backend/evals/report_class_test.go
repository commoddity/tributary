package evals

import (
	"strings"
	"testing"
)

func TestReport_judgedScoresAreBrokenDownByClass(t *testing.T) {
	r := Report{
		Set: "s",
		QuestionSet: []Question{
			{ID: "a", Class: ClassWorkInCorpus, Kind: KindLookup},
			{ID: "b", Class: ClassWorkInCorpus, Kind: KindLookup},
			{ID: "c", Class: ClassGeneral, Kind: KindTheory},
		},
		Questions: []Answer{
			{QuestionID: "a", Judgement: Judgement{Verdicts: []Verdict{
				{Dimension: DimFaithfulness, Pass: false, Note: "no usable passage"},
				{Dimension: DimCompleteness, Pass: false, Note: "nothing found"},
			}}},
			{QuestionID: "b", Judgement: Judgement{Verdicts: []Verdict{
				{Dimension: DimFaithfulness, Pass: false, Note: "no usable passage"},
				{Dimension: DimCompleteness, Pass: false, Note: "nothing found"},
			}}},
			{QuestionID: "c", Judgement: Judgement{Verdicts: []Verdict{
				{Dimension: DimFaithfulness, Pass: true, Note: "ok"},
				{Dimension: DimCompleteness, Pass: true, Note: "ok"},
			}}},
		},
	}
	md := r.Markdown()

	if !strings.Contains(md, "Judged by class") {
		t.Fatalf("the judged section has no class breakdown:\n%s", md[:600])
	}
	if !strings.Contains(md, "0/4") {
		t.Fatalf("the Class A row does not show the 0/4 failure:\n%s", md)
	}
	if !strings.Contains(md, "2/2") {
		t.Fatalf("the Class C row does not show the 2/2 pass:\n%s", md)
	}
}

// TestReport_classBreakdownKeepsAClassesApartWithoutPooling is the arithmetic: a question's
// class comes from the set, and an answer for a question not in the set is dropped rather than
// guessed at.
func TestReport_classBreakdownKeepsAClassesApartWithoutPooling(t *testing.T) {
	r := Report{
		QuestionSet: []Question{
			{ID: "a", Class: ClassWorkInCorpus},
			{ID: "c", Class: ClassGeneral},
		},
		Questions: []Answer{
			{QuestionID: "a", Judgement: Judgement{Verdicts: []Verdict{{Dimension: DimFaithfulness}}}},
			{QuestionID: "ghost", Judgement: Judgement{Verdicts: []Verdict{
				{Dimension: DimFaithfulness}, {Dimension: DimCompleteness},
			}}},
		},
	}
	rows := r.judgedByClass()
	if len(rows) != 1 || rows[0].Class != ClassWorkInCorpus {
		t.Fatalf("got %+v, want one row for work_in_corpus and nothing for an unknown id", rows)
	}
	if rows[0].Scored != 1 {
		t.Fatalf("class row scored %d verdicts, want 1", rows[0].Scored)
	}
}

// TestReport_classBreakdownOmitsAClassWithNoAnswers keeps a class the set does not contain out
// of the table, rather than printing a zero that reads like a total failure.
func TestReport_classBreakdownOmitsAClassWithNoAnswers(t *testing.T) {
	r := Report{
		QuestionSet: []Question{{ID: "c", Class: ClassGeneral}},
		Questions: []Answer{
			{QuestionID: "c", Judgement: Judgement{Verdicts: []Verdict{{Dimension: DimFaithfulness, Pass: true}}}},
		},
	}
	rows := r.judgedByClass()
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1: %+v", len(rows), rows)
	}
	for _, row := range rows {
		if row.Scored == 0 {
			t.Fatalf("class %q was reported with no verdicts", row.Class)
		}
	}
}
