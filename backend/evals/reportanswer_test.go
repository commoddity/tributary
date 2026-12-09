package evals

import (
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/report"
)

// sampleResearchReport builds a report with every part a real one can have: a summary, two
// sections, a synthesis, a contradiction, an open question, an unanswered sub-question and
// sources.
func sampleResearchReport() report.Report {
	published := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	return report.Report{
		Question: "Why does the pattern persist?",
		Method:   "literature-review",
		Summary:  "The pattern persists because of the relation between the two mechanisms [1].",
		Sections: []report.Section{
			{ID: "sq1", Title: "The first mechanism", Blocks: []report.Block{
				{Text: "The first mechanism is dispossession [1].", Footnotes: []int{1}},
			}},
			{ID: "sq2", Title: "The second mechanism", Blocks: []report.Block{
				{Text: "The second is the wage relation [2].", Footnotes: []int{2}},
			}},
		},
		Synthesis: []report.Block{
			{Text: "Read together they are two sides of one process [1][2].", Footnotes: []int{1, 2}},
		},
		Contradictions: []report.Contradiction{{
			ClaimA: "Dispossession is primary", EvidenceA: 1,
			ClaimB: "The wage relation is primary", EvidenceB: 2,
			Note: "The sources do not settle which is prior.",
		}},
		OpenQuestions: []string{"Whether the order holds outside this period."},
		Unanswered:    []string{"What the third sub-question asked."},
		Sources: []report.Source{
			{ChunkID: 11, DocumentID: 1, Title: "A Work", Authors: []string{"An Author"},
				Kind: "book", PublishedAt: &published, SectionPath: []string{"Chapter 1"},
				Quote: "The first mechanism is dispossession."},
			{ChunkID: 12, DocumentID: 2, Title: "Another Work", Kind: "article",
				SectionPath: []string{"Section 2"}, Quote: "The second is the wage relation."},
		},
		Partial: true,
	}
}

// TestRenderReportForJudge_keepsEveryPart is the reason a report needs its own adapter: a
// judge shown only concatenated prose could not tell whether a contradiction was reported or
// quietly resolved, which is the dimension most specific to this product.
func TestRenderReportForJudge_keepsEveryPart(t *testing.T) {
	got := RenderReportForJudge(sampleResearchReport())

	for _, want := range []string{
		"## Summary",
		"## The first mechanism",
		"## The second mechanism",
		"## Synthesis",
		"## Contradictions",
		"Claim A [1]: Dispossession is primary",
		"Claim B [2]: The wage relation is primary",
		"Note: The sources do not settle which is prior.",
		"## Open questions",
		"## What the corpus did not answer",
		"marked partial",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("the rendering is missing %q:\n%s", want, got)
		}
	}
}

// TestReportSourcesToPassages_numberMatchesTheMarkers is the correspondence the judge depends
// on. A marker [2] in the prose must be checked against source 2, or every claim is checked
// against the wrong evidence and the faithfulness score is noise.
func TestReportSourcesToPassages_numberMatchesTheMarkers(t *testing.T) {
	ps := reportSourcesToPassages(sampleResearchReport())
	if len(ps) != 2 {
		t.Fatalf("got %d passages, want 2", len(ps))
	}
	if ps[0].Number != 1 || ps[1].Number != 2 {
		t.Fatalf("passage numbers are %d then %d, want 1 then 2", ps[0].Number, ps[1].Number)
	}
	if !strings.Contains(ps[0].Text, "first mechanism is dispossession") {
		t.Fatalf("source 1's text is %q", ps[0].Text)
	}
	if ps[0].DocumentID != 1 || ps[1].DocumentID != 2 {
		t.Fatalf("document ids are %d and %d", ps[0].DocumentID, ps[1].DocumentID)
	}
}

// TestReportSourcesToPassages_saysWhenThereIsNoQuote stops a source with no stored quotation
// looking like a fabricated one. The judge is told what evidence exists rather than handed an
// empty passage.
func TestReportSourcesToPassages_saysWhenThereIsNoQuote(t *testing.T) {
	rep := report.Report{Sources: []report.Source{{Title: "A Work", SectionPath: []string{"Chapter 2"}}}}
	ps := reportSourcesToPassages(rep)
	if len(ps) != 1 {
		t.Fatalf("got %d passages", len(ps))
	}
	if !strings.Contains(ps[0].Text, "no quotation was stored") {
		t.Fatalf("a sourceless quotation is not labelled: %q", ps[0].Text)
	}
}

// TestReportToAnswer_carriesTheLinkAndSection checks that a report source's locator survives
// the conversion. Without it the citation-resolvability count reads zero for a run whose
// stored sources all have a deep link, which is what happened when the field was added.
func TestReportToAnswer_carriesTheLinkAndSection(t *testing.T) {
	rep := report.Report{Sources: []report.Source{{
		ChunkID: 11, DocumentID: 7, Title: "A Work",
		SectionPath: []string{"Part I", "Chapter 2"},
		DeepLink:    "https://example.org/read#a",
		Quote:       "It named a relation.",
	}}}
	ps := reportSourcesToPassages(rep)
	if len(ps) != 1 {
		t.Fatalf("got %d passages", len(ps))
	}
	if ps[0].DeepLink != "https://example.org/read#a" {
		t.Fatalf("deep link = %q, want the source's", ps[0].DeepLink)
	}
	if len(ps[0].Section) != 2 || ps[0].Section[1] != "Chapter 2" {
		t.Fatalf("section = %v, want the source's path", ps[0].Section)
	}
	if got := CitationResolvabilityOf(Answer{Passages: ps}); got.WithLink != 1 || got.WithSection != 1 {
		t.Fatalf("resolvability = %+v, want one citation with a link and a section", got)
	}
}

// TestReportToAnswer_carriesTheQuestionAndKind keeps the answer attached to the question it
// answers, so a report cannot be scored against another question's standard.
func TestReportToAnswer_carriesTheQuestionAndKind(t *testing.T) {
	q := Question{ID: "q7", Kind: KindTheory, Class: ClassGeneral, Mode: ModeResearch,
		Question: "Why does the pattern persist?"}
	a := ReportToAnswer(q, sampleResearchReport())

	if a.QuestionID != "q7" || a.Kind != KindTheory {
		t.Fatalf("answer is %q/%q, want q7/theory", a.QuestionID, a.Kind)
	}
	if a.Question != q.Question {
		t.Fatalf("answer question is %q", a.Question)
	}
	if !strings.Contains(a.Text, "first mechanism") {
		t.Fatal("the answer text is empty of the report's prose")
	}
}

// TestRenderReportForJudge_anEmptyReportIsStated stops an empty report reading as a missing
// answer. The system produced nothing, and that is the finding.
func TestRenderReportForJudge_anEmptyReportIsStated(t *testing.T) {
	got := RenderReportForJudge(report.Report{})
	if !strings.Contains(got, "the report was empty") {
		t.Fatalf("an empty report rendered as %q", got)
	}
}

// TestReportToAnswer_aReportWithNoSourcesHasNoPassages is the honest shape for an unsourced
// report: the judge then scores an argument with nothing behind it, which is the finding,
// rather than being handed passages the report never cited.
func TestReportToAnswer_aReportWithNoSourcesHasNoPassages(t *testing.T) {
	rep := sampleResearchReport()
	rep.Sources = nil
	a := ReportToAnswer(Question{ID: "q1"}, rep)
	if len(a.Passages) != 0 {
		t.Fatalf("a report citing nothing produced %d passages", len(a.Passages))
	}
}

// TestReportToAnswer_usesTheResearchRubric is the applicability check. A report judged on the
// grounded rubric would be missing every dimension the product is actually about.
func TestReportToAnswer_usesTheResearchRubric(t *testing.T) {
	q := Question{ID: "q1", Kind: KindTheory, Class: ClassGeneral, Mode: ModeResearch}
	dims := JudgeDimensionsFor(q)

	for _, want := range []Dimension{
		DimContradictionIntegrity, DimDialecticalStructure,
		DimComprehensiveness, DimCriticalReflexivity, DimAnalyticDepth,
	} {
		var found bool
		for _, d := range dims {
			if d == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("a research report is not scored on %q", want)
		}
	}
}
