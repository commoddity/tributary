package research

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/report"
)

func reportWithProse(paragraphs ...string) report.Report {
	blocks := make([]report.Block, 0, len(paragraphs))
	for _, text := range paragraphs {
		blocks = append(blocks, report.Block{Text: text})
	}
	return report.Report{Sections: []report.Section{{Title: "A section", Blocks: blocks}}}
}

func withDispositions(rep report.Report, ds ...report.RelationDisposition) report.Report {
	rep.RelationDispositions = ds
	return rep
}

func TestAReportThatNeverNamesADeclaredRelationsTermsIsAGap(t *testing.T) {
	gaps := skeletonGaps(samplePlan(), reportWithProse(
		"The sources disagree about the period and nothing else is settled.",
	))
	if len(gaps) == 0 {
		t.Fatal("a report that named neither of the plan's terms was accepted")
	}
	if !strings.Contains(strings.Join(gaps, " "), "labour") {
		t.Fatalf("the gap does not name the missing term: %+v", gaps)
	}
}

func TestAReportThatNamesBothTermsIsNotAGap(t *testing.T) {
	gaps := skeletonGaps(samplePlan(), withDispositions(reportWithProse(
		"The evidence joins value to labour only through the harvest.",
	), report.RelationDisposition{From: "c1", To: "c2", Predicate: "presupposes", Status: report.RelationConfirmed}))
	if len(gaps) != 0 {
		t.Fatalf("a report naming both terms was still a gap: %+v", gaps)
	}
}

func TestAParaphrasedRelationTermIsNotAGap(t *testing.T) {
	plan := Plan{
		Version: "v1",
		Method:  "literature-review",
		Concepts: []Concept{
			{ID: "c1", Term: "labour", Kind: "concept"},
			{ID: "c2", Term: "value", Kind: "concept"},
		},
		Relations: []Relation{{From: "c1", To: "c2", Relation: "produces", Why: "Labour creates value."}},
	}
	gaps := skeletonGaps(plan, withDispositions(reportWithProse(
		"Labouring workers produce values that circulate as money.",
	), report.RelationDisposition{From: "c1", To: "c2", Predicate: "produces", Status: report.RelationConfirmed}))
	if len(gaps) != 0 {
		t.Fatalf("a paraphrase of both terms was still treated as a gap: %+v", gaps)
	}
}

func TestAPlanWithNoRelationsHasNoGaps(t *testing.T) {
	plan := samplePlan()
	plan.Relations = nil
	if gaps := skeletonGaps(plan, reportWithProse("Anything at all.")); len(gaps) != 0 {
		t.Fatalf("a plan with no relations produced gaps: %+v", gaps)
	}
}

func TestTheGapNamesTheRelationAsASentence(t *testing.T) {
	gaps := skeletonGaps(samplePlan(), reportWithProse("Nothing about either term."))
	if len(gaps) == 0 {
		t.Fatal("no gap")
	}
	if !strings.Contains(gaps[0], "presupposes") {
		t.Fatalf("the gap does not name the predicate: %q", gaps[0])
	}
}
