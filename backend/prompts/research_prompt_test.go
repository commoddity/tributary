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
	for _, want := range []string{"cannot be true together", "different conflicts", "cannot contradict a claim about conduct after that event"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the research write prompt does not mention %q", want)
		}
	}
}

func TestResearchWritePrompt_refusesUnstatedCausalLinks(t *testing.T) {
	var l Loader
	body, err := l.Text("research_write.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"does not excuse a relation the cited passages do not give", "keep any causal direction to the one the passage gives", "setting out that work's own policy programme on its own terms is restatement", "do not combine stated conditions or steps into a sequence the passage does not state"} {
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
	for _, want := range []string{"packs several specifics", "every one of them stated", "do not widen a list of measures", "do not add an item", "same work or carry the same title", "copy a nearby id", "same document as [n], a different passage"} {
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
	for _, want := range []string{"scholar's summary", "as the later commentator reads", "secondary author's report", "name the source of a figure", "do not attribute that figure to the outlet"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the research write prompt does not mention %q", want)
		}
	}
}

func TestResearchWritePrompt_keepsNegationsAndParagraphWork(t *testing.T) {
	var l Loader
	body, err := l.Text("research_write.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"keep a negation attached to its clause", "do not turn an omission into a telling", "say how what it reports bears on the question", "every sentence must earn its place"} {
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

func TestResearchWriteSimplePrompt_pinsSubjectsAndInference(t *testing.T) {
	var l Loader
	body, err := l.Text("research_write_simple.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"supported by the passage cited", "do not merge two different subjects", "primary or first-hand account", "say what is inference", "name it in `intro`", "do not restate a passage", "keep a term's senses apart", "is not a relation", "causal connective"} {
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
	for _, want := range []string{"not just a nearby one", "does not state", "move a term from the subject", "lacks passages for a work", "in february this year", "no wider than the passage", "named thesis", "without naming the label"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the research write prompt does not mention %q", want)
		}
	}
}
