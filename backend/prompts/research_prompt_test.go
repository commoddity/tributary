package prompts

import (
	"strings"
	"testing"
)

func TestResearchWritePrompt_pinsFiguresToThePassagesComparison(t *testing.T) {
	var l Loader
	body, err := l.Text("research_write.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"counterfactual", "baseline", "compute a new percentage"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the research write prompt does not mention %q", want)
		}
	}
}

func TestResearchWritePrompt_refusesInventedContradictions(t *testing.T) {
	var l Loader
	body, err := l.Text("research_write.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"cannot be true together", "different conflicts"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the research write prompt does not mention %q", want)
		}
	}
}

func TestResearchWritePrompt_pinsEachSpecificInAPackedSentence(t *testing.T) {
	var l Loader
	body, err := l.Text("research_write.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"packs several specifics", "every one of them stated", "do not widen a list of measures", "travel restrictions"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the research write prompt does not mention %q", want)
		}
	}
}

func TestResearchWritePrompt_keepsASecondarySummaryAsCommentary(t *testing.T) {
	var l Loader
	body, err := l.Text("research_write.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"modern scholar's summary of a classic", "as lauesen reads", "secondary author's report"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the research write prompt does not mention %q", want)
		}
	}
}

func TestResearchWriteSimplePrompt_asksForACrossWorkRelation(t *testing.T) {
	var l Loader
	body, err := l.Text("research_write_simple.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"two or more works", "relates claims", "citation on each side", "how one claim bears on the other", "must join them"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the simple write prompt does not mention %q", want)
		}
	}
}

func TestResearchWritePrompt_keepsAMarkerOnItsOwnClaim(t *testing.T) {
	var l Loader
	body, err := l.Text("research_write.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"not just a nearby one", "does not state", "move a term from the subject", "lacks passages for a work", "in february this year", "no wider than the passage", "named thesis", "labour\naristocracy"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the research write prompt does not mention %q", want)
		}
	}
}
