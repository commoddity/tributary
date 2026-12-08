package evals

import "testing"

// answerWithCitations builds an answer whose passages carry or omit locators.
func answerWithCitations(section bool, link bool, text bool) Answer {
	p := Passage{Number: 1, Title: "A Work"}
	if section {
		p.Section = []string{"Part II", "Chapter 1"}
	}
	if link {
		p.DeepLink = "https://example.org/work#chapter-1"
	}
	if text {
		p.Text = "The argument."
	}
	return Answer{QuestionID: "q1", Passages: []Passage{p}}
}

// TestCitationResolvabilityOf_countsWhatAResearcherNeeds is the check that holds whether the prose
// is any good: a citation naming only a title sends a reader to a whole book.
func TestCitationResolvabilityOf_countsWhatAResearcherNeeds(t *testing.T) {
	c := CitationResolvabilityOf(answerWithCitations(true, true, true))
	if c.Total != 1 || c.WithSection != 1 || c.WithLink != 1 || c.WithText != 1 {
		t.Fatalf("got %+v, want everything counted once", c)
	}
	if !c.Resolves() {
		t.Fatal("a citation with a section path does not report as resolving")
	}
}

// TestCitationResolvabilityOf_countsASectionlessCitationAsUnresolved is the finding, not an error:
// a work with no internal structure legitimately has none, and the count says so.
func TestCitationResolvabilityOf_countsASectionlessCitationAsUnresolved(t *testing.T) {
	c := CitationResolvabilityOf(answerWithCitations(false, true, true))
	if c.WithSection != 0 || c.WithLink != 1 {
		t.Fatalf("got %+v, want no section but the link counted", c)
	}
	if c.Resolves() {
		t.Fatal("a citation with no section path reported as resolving")
	}
}

// TestCitationResolvabilityOf_treatsAnEmptyPathAsNoPath stops a path recorded as [""] counting as
// a one-element one, which would make an unresolvable citation look resolvable.
func TestCitationResolvabilityOf_treatsAnEmptyPathAsNoPath(t *testing.T) {
	a := Answer{QuestionID: "q1", Passages: []Passage{{Number: 1, Title: "A Work", Section: []string{""}}}}
	if c := CitationResolvabilityOf(a); c.WithSection != 0 {
		t.Fatalf("an empty section path counted as a section: %+v", c)
	}
}

// TestCitationResolvabilityOfAll_skipsAFailedAnswer keeps an answer that never produced text from
// diluting the rate: it offered no citations, so it has none to resolve.
func TestCitationResolvabilityOfAll_skipsAFailedAnswer(t *testing.T) {
	ok := answerWithCitations(true, true, true)
	bad := Answer{QuestionID: "q2", Err: "boom", Passages: []Passage{{Number: 1, Title: "X"}}}

	c := CitationResolvabilityOfAll([]Answer{ok, bad})
	if c.Total != 1 || c.WithSection != 1 {
		t.Fatalf("got %+v, want only the successful answer counted", c)
	}
}

// TestCitationResolvability_zeroIsNotAPerfectScore guards the division: a run that cited nothing
// must report zero, not 100% of nothing.
func TestCitationResolvability_zeroIsNotAPerfectScore(t *testing.T) {
	if r := (CitationResolvability{}).Rate(); r != 0 {
		t.Fatalf("an empty count reports %v, want 0", r)
	}
	if (CitationResolvability{}).Resolves() {
		t.Fatal("an empty count reports as resolving")
	}
}
