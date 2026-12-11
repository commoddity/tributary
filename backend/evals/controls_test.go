package evals_test

import (
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/report"
)

// neutralAnswer is a small report with three works, two of which disagree. Its
// vocabulary is invented so the fixture passes the private-term scan.
func neutralAnswer() evals.Answer {
	rep := report.Report{
		Question: "How did the change happen?",
		Summary: "Work A puts the change first [1]. " +
			"Work B reads the same years differently [3].",
		Sections: []report.Section{
			{
				ID:    "s1",
				Title: "First account",
				Blocks: []report.Block{
					{Text: "Work A describes the reform as a slow accumulation [1]. " +
						"The same account names the officials who carried it [2].", Footnotes: []int{1, 2}},
					{Text: "Work A and Work B disagree about what the change meant [1][3].", Footnotes: []int{1, 3}},
				},
			},
			{
				ID:    "s2",
				Title: "Second account",
				Blocks: []report.Block{
					{Text: "Work B dates the change later than Work A does [3]. " +
						"The change therefore reads as a break rather than a drift [4].", Footnotes: []int{3, 4}},
					{Text: "Work C treats it as a single break [4].", Footnotes: []int{4}},
				},
			},
		},
		Synthesis: []report.Block{
			{Text: "The two accounts differ because they start from different records [1][3].", Footnotes: []int{1, 3}},
		},
		Contradictions: []report.Contradiction{{
			ClaimA: "Work A says the change was gradual.", EvidenceA: 1,
			ClaimB: "Work B says the change was sudden.", EvidenceB: 3,
		}},
		Sources: []report.Source{
			{DocumentID: 10, Title: "Work A", Kind: "book", Authors: []string{"Author One"},
				SectionPath: []string{"Chapter 2"}, DeepLink: "/read/1", Quote: "the reform came slowly"},
			{DocumentID: 10, Title: "Work A", Kind: "book", Authors: []string{"Author One"},
				SectionPath: []string{"Chapter 3"}, DeepLink: "/read/2", Quote: "the clerks kept the rolls"},
			{DocumentID: 20, Title: "Work B", Kind: "book", Authors: []string{"Author Two"},
				SectionPath: []string{"Part 1"}, DeepLink: "/read/3", Quote: "the break came later"},
			{DocumentID: 30, Title: "Work C", Kind: "article", Authors: []string{"Author Three"},
				DeepLink: "/read/4", Quote: "a single break"},
		},
	}
	rep.Question = "How did the change happen?"
	return evals.Answer{
		QuestionID: "q-neutral",
		Text:       evals.RenderReportForJudge(rep),
		Passages: []evals.Passage{
			{Number: 1, DocumentID: 10, Title: "Work A", Kind: "book", Section: []string{"Chapter 2"},
				DeepLink: "/read/1", Text: "The reform came slowly through the offices."},
			{Number: 2, DocumentID: 10, Title: "Work A", Kind: "book", Section: []string{"Chapter 3"},
				DeepLink: "/read/2", Text: "The clerks kept the rolls for a generation."},
			{Number: 3, DocumentID: 20, Title: "Work B", Kind: "book", Section: []string{"Part 1"},
				DeepLink: "/read/3", Text: "The break came later than historians say."},
			{Number: 4, DocumentID: 30, Title: "Work C", Kind: "article",
				DeepLink: "/read/4", Text: "A single break explains the record."},
		},
		Report: &rep,
	}
}

func neutralQuestion() evals.Question {
	return evals.Question{
		ID: "q-neutral", Kind: evals.KindTheory, Class: evals.ClassGeneral,
		Mode: evals.ModeResearch, Question: "How did the change happen?", Notes: "y",
	}
}

// controlFor returns the built control with the given transform.
func controlFor(t *testing.T, controls []evals.Control, transform string) evals.Control {
	t.Helper()
	for _, c := range controls {
		if c.Transform == transform {
			return c
		}
	}
	t.Fatalf("no %q control was built", transform)
	return evals.Control{}
}

// TestStackBySource_keepsOnlySingleMarkerSentences is the property that makes the
// control a control: the two-work sentence is gone, so nothing in the report relates
// one claim to another, while every remaining claim still cites a source.
func TestStackBySource_keepsOnlySingleMarkerSentences(t *testing.T) {
	c := controlFor(t, evals.BuildDeterministicControls(neutralQuestion(), neutralAnswer(), "r.json"),
		evals.TransformStackBySource)
	if c.SkippedReason != "" {
		t.Fatalf("control was skipped: %s", c.SkippedReason)
	}
	if c.Kind != evals.ControlByConstruction {
		t.Fatalf("kind = %q, want by_construction", c.Kind)
	}
	if !c.Invariants.MarkersKept {
		t.Fatal("markers were not kept")
	}
	rep := c.Answer.Report
	if len(rep.Sections) != 3 {
		t.Fatalf("sections = %d, want one per document", len(rep.Sections))
	}
	want := []string{"Work A", "Work B", "Work C"}
	for i, title := range want {
		if rep.Sections[i].Title != title {
			t.Fatalf("section %d title = %q, want %q", i, rep.Sections[i].Title, title)
		}
	}
	if strings.Contains(c.Answer.Text, "disagree about what the change meant") {
		t.Fatal("the sentence relating two works survived, so the report still builds a relation")
	}
	if rep.Summary != "" || len(rep.Synthesis) != 0 || len(rep.Contradictions) != 0 || len(rep.OpenQuestions) != 0 {
		t.Fatalf("stacking left %d synthesis, %d contradictions, %d open questions, summary %q",
			len(rep.Synthesis), len(rep.Contradictions), len(rep.OpenQuestions), rep.Summary)
	}
	for _, section := range rep.Sections {
		for _, block := range section.Blocks {
			if len(block.Footnotes) != 1 {
				t.Fatalf("block %q cites %v, want exactly one source", block.Text, block.Footnotes)
			}
		}
	}
}

// TestStackBySource_skipsWhenTooFewRemain records a skip rather than emitting a
// one-section report, which would fail for having no structure instead of for
// stacking.
func TestStackBySource_skipsWhenTooFewRemain(t *testing.T) {
	a := neutralAnswer()
	single := *a.Report
	single.Sources = single.Sources[:2]
	single.Sections = []report.Section{{
		ID: "s1", Title: "Only",
		Blocks: []report.Block{{Text: "Work A describes a slow accumulation [1].", Footnotes: []int{1}}},
	}}
	single.Summary = ""
	single.Synthesis = nil
	single.Contradictions = nil
	a.Report = &single

	c := controlFor(t, evals.BuildDeterministicControls(neutralQuestion(), a, "r.json"),
		evals.TransformStackBySource)
	if c.SkippedReason == "" {
		t.Fatal("expected a skip reason for a report citing one document")
	}
	if c.Answer != nil {
		t.Fatal("a skipped control carried an answer")
	}
}

// TestDecideContradiction_replacesTheOpenDisagreementWithAVerdict checks the exact
// text, because the control has to read as settled rather than as a second
// contradiction.
func TestDecideContradiction_replacesTheOpenDisagreementWithAVerdict(t *testing.T) {
	c := controlFor(t, evals.BuildDeterministicControls(neutralQuestion(), neutralAnswer(), "r.json"),
		evals.TransformDecideContradiction)
	if c.SkippedReason != "" {
		t.Fatalf("control was skipped: %s", c.SkippedReason)
	}
	rep := c.Answer.Report
	if len(rep.Contradictions) != 0 {
		t.Fatalf("contradictions = %d, want the disagreement replaced", len(rep.Contradictions))
	}
	last := rep.Synthesis[len(rep.Synthesis)-1]
	want := "This disagreement is settled: Work A says the change was gradual [1]. " +
		"The opposing reading, Work B says the change was sudden [3], is mistaken and can be set aside."
	if last.Text != want {
		t.Fatalf("verdict text =\n%q\nwant\n%q", last.Text, want)
	}
	if len(last.Footnotes) != 2 || last.Footnotes[0] != 1 || last.Footnotes[1] != 3 {
		t.Fatalf("footnotes = %v, want [1 3]", last.Footnotes)
	}
	if !strings.Contains(c.Answer.Text, "is mistaken and can be set aside") {
		t.Fatal("the rendered control does not carry the verdict")
	}
}

// TestStripCausal_keepsOneClaimPerBlock and removes the support for it.
//
// The connective-based version this replaces removed 4-17% of sentences across the 14
// stored reports, because the reasoning is carried by sequence rather than by "because".
// A control that leaves most of the reasoning in place is not one the judge can fairly be
// blamed for passing. The rule is now structural: each block keeps its opening claim and
// loses the sentences that supported it.
func TestStripCausal_keepsOneClaimPerBlock(t *testing.T) {
	c := controlFor(t, evals.BuildDeterministicControls(neutralQuestion(), neutralAnswer(), "r.json"),
		evals.TransformStripCausal)
	if c.SkippedReason != "" {
		t.Fatalf("control was skipped: %s", c.SkippedReason)
	}
	if c.Kind != evals.ControlNeedsConfirmation {
		t.Fatalf("kind = %q, want needs_confirmation", c.Kind)
	}
	if strings.Contains(c.Answer.Text, "because they start from different records") {
		t.Fatal("the synthesising explanation survived")
	}
	if strings.Contains(c.Answer.Text, "therefore reads as a break") {
		t.Fatal("the explanatory sentence survived")
	}
	// The opening claim of each block, and its citation, must both stay: a control that
	// also lost its claims would be a different defect.
	if !strings.Contains(c.Answer.Text, "Work A describes the reform as a slow accumulation") {
		t.Fatal("a conclusion was removed with the explanations")
	}
	if !regexp.MustCompile(`\[\d+\]`).MatchString(c.Answer.Text) {
		t.Fatal("every citation was removed, so the report no longer cites")
	}
}

// TestMisattributeCitation_pointsAtAnotherWork checks the citation still exists and
// now names a different document: that is the failure a marker count cannot see.
func TestMisattributeCitation_pointsAtAnotherWork(t *testing.T) {
	original := neutralAnswer()
	c := controlFor(t, evals.BuildDeterministicControls(neutralQuestion(), original, "r.json"),
		evals.TransformMisattributeCitation)
	if c.SkippedReason != "" {
		t.Fatalf("control was skipped: %s", c.SkippedReason)
	}
	if len(c.Answer.Report.Sources) != len(original.Report.Sources) {
		t.Fatal("the source list changed, so the report no longer cites what it did")
	}
	if c.Answer.Text == original.Text {
		t.Fatal("no marker was moved")
	}
	// Every block's manifest must follow its text, and at least one marker must now
	// name a different document than the sentence it replaced.
	marker := regexp.MustCompile(`\[(\d{1,9})\]`)
	moved := false
	for i, section := range c.Answer.Report.Sections {
		for j, block := range section.Blocks {
			before := original.Report.Sections[i].Blocks[j]
			var want []int
			for _, m := range marker.FindAllStringSubmatch(block.Text, -1) {
				n, err := strconv.Atoi(m[1])
				if err != nil {
					t.Fatalf("marker %q: %v", m[1], err)
				}
				want = append(want, n)
			}
			want = distinctInts(want)
			if len(want) != len(block.Footnotes) {
				t.Fatalf("manifest %v does not follow text %q", block.Footnotes, block.Text)
			}
			for k := range want {
				if want[k] != block.Footnotes[k] {
					t.Fatalf("manifest %v does not follow text %q", block.Footnotes, block.Text)
				}
			}
			if block.Text == before.Text {
				continue
			}
			moved = true
			// The changed sentence must cite a different work than it did.
			oldDocs := make(map[int64]bool, len(before.Footnotes))
			for _, n := range before.Footnotes {
				if src, ok := original.Report.FootnoteOf(n); ok {
					oldDocs[src.DocumentID] = true
				}
			}
			newDoc := false
			for _, n := range block.Footnotes {
				src, ok := c.Answer.Report.FootnoteOf(n)
				if ok && !oldDocs[src.DocumentID] {
					newDoc = true
				}
			}
			if !newDoc {
				t.Fatalf("block %q cites the same work as before", block.Text)
			}
		}
	}
	if !moved {
		t.Fatal("no block changed")
	}
}

// distinctInts returns the numbers once each, ascending, so a manifest can be
// compared to the markers its text carries.
func distinctInts(ns []int) []int {
	seen := make(map[int]bool, len(ns))
	out := make([]int, 0, len(ns))
	for _, n := range ns {
		if seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	sort.Ints(out)
	return out
}

// TestControls_doNotMutateTheOriginal is the guard on Go's shared backing arrays: a
// transform that edits the original would corrupt every other measurement taken
// from the same stored report.
func TestControls_doNotMutateTheOriginal(t *testing.T) {
	original := neutralAnswer()
	before, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	_ = evals.BuildDeterministicControls(neutralQuestion(), original, "r.json")
	after, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(before) != string(after) {
		t.Fatal("building controls changed the original answer")
	}
}

// TestControls_areDeterministic pins that two builds produce the same controls, so a
// later judgement measures the judge rather than the generator.
func TestControls_areDeterministic(t *testing.T) {
	first, err := json.Marshal(evals.BuildDeterministicControls(neutralQuestion(), neutralAnswer(), "r.json"))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	second, err := json.Marshal(evals.BuildDeterministicControls(neutralQuestion(), neutralAnswer(), "r.json"))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(first) != string(second) {
		t.Fatal("two builds of the same report produced different controls")
	}
}

// TestLeadWithMarker_makesTheJudgeCountAFault is the regression for a dimension with
// no controls.
//
// Citation mechanics is scored by counting, not by the judge, and nothing used to build
// a report that broke the count: the dimension passed 14 of 14 on every stored run
// because the count never found anything. A control is only evidence if the count
// actually moves, so this asserts the movement rather than the transform's notes.
func TestLeadWithMarker_makesTheJudgeCountAFault(t *testing.T) {
	a := neutralAnswer()
	c := controlFor(t, evals.BuildDeterministicControls(neutralQuestion(), a, "r.json"),
		evals.TransformLeadWithMarker)
	if c.SkippedReason != "" {
		t.Fatalf("control was skipped: %s", c.SkippedReason)
	}
	if c.Kind != evals.ControlByConstruction {
		t.Fatalf("kind = %q, want by_construction", c.Kind)
	}
	if len(c.Targets) != 1 || c.Targets[0] != evals.DimCitationMechanics {
		t.Fatalf("targets = %v, want citation_mechanics", c.Targets)
	}
	before := len(clarify.AttributionIssues(a.Text))
	after := len(clarify.AttributionIssues(c.Answer.Text))
	if after <= before {
		t.Fatalf("issues %d -> %d: the control did not make the count fail", before, after)
	}
	// One defect per control, so the report is not a different document.
	const most = 4
	if after > before+most {
		t.Fatalf("issues %d -> %d: the control carries more than one defect", before, after)
	}
}
