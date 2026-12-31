package report

import (
	"strings"
	"testing"
)

func TestReportRendersRelationDispositions(t *testing.T) {
	rep := Report{
		Question: "How do they connect?",
		RelationDispositions: []RelationDisposition{
			{From: "value", To: "labour", Predicate: "presupposes", Why: "Value only exists as the product of labour.", Status: RelationConfirmed, Evidence: []int{1, 2}, Note: "Both passages state the link."},
			{From: "extraction", To: "consent", Predicate: "determines", Why: "Rents buy consent.", Status: RelationNotReached, Note: "No passage states the predicate."},
		},
		Sources: []Source{{ChunkID: 11, Title: "A Work", Quote: "Value is the product of labour.", N: 1}, {ChunkID: 12, Title: "B Work", Quote: "Labour is prior.", N: 2}},
	}
	md := rep.Markdown()
	for _, want := range []string{"## Plan relations", "value presupposes labour", "confirmed", "[1][2]", "extraction determines consent", "not reached"} {
		if !strings.Contains(md, want) {
			t.Fatalf("markdown missing %q:\n%s", want, md)
		}
	}
	html := rep.PrintHTML()
	for _, want := range []string{"Plan relations", "value presupposes labour", "confirmed", "not reached"} {
		if !strings.Contains(html, want) {
			t.Fatalf("html missing %q:\n%s", want, html)
		}
	}
}

func TestReportWithoutDispositionsRendersUnchanged(t *testing.T) {
	rep := Report{Question: "Q", Summary: "S", Sections: []Section{{Title: "A", Blocks: []Block{{Text: "Body [1]."}}}}}
	if strings.Contains(rep.Markdown(), "Plan relations") {
		t.Fatalf("a report with no dispositions rendered a relation section:\n%s", rep.Markdown())
	}
	if strings.Contains(rep.PrintHTML(), "Plan relations") {
		t.Fatalf("a report with no dispositions rendered a relation section")
	}
}

func TestCombineKeepsRelationDispositions(t *testing.T) {
	out := Combine([]Turn{
		{Question: "One", RelationDispositions: []RelationDisposition{{From: "a", To: "b", Predicate: "expresses", Status: RelationConfirmed, Evidence: []int{1}}}},
		{Question: "Two"},
	})
	if len(out.RelationDispositions) != 1 || out.RelationDispositions[0].Status != RelationConfirmed {
		t.Fatalf("dispositions = %+v, want the first turn's disposition", out.RelationDispositions)
	}
}
