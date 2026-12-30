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

func TestResearchWritePrompt_refusesReportedSpeechContradictionSides(t *testing.T) {
	var l Loader
	body, err := l.Text("research_write.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	if strings.Contains(lower, "makes or reports") {
		t.Error("the research write prompt still lets a reported view stand as a contradiction side")
	}
	for _, want := range []string{"actually makes", "only reports another author's view", "unless the passage endorses"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the research write prompt does not mention %q", want)
		}
	}
}

func TestResearchHarvestPrompt_asksForASufficiencyVerdict(t *testing.T) {
	var l Loader
	body, err := l.Text("research_harvest.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{`"kept"`, `"sufficient"`, `"reason"`, "another author's view", "named group"} {
		if !strings.Contains(lower, want) && !strings.Contains(body, want) {
			t.Errorf("the harvest read prompt does not mention %q", want)
		}
	}
}

func TestResearchReviewPrompt_refusesReportedSpeechAndCompatibleClaims(t *testing.T) {
	var l Loader
	body, err := l.Text("research_review.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"only reports another author's view", "can both be true", "unsupported"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the research review prompt does not mention %q", want)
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

func TestResearchWriteSimplePrompt_writesAPartialAnswerFromKeptPassages(t *testing.T) {
	var l Loader
	body, err := l.Text("research_write_simple.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"even when the answer is partial", "no kept passage bears on the question"} {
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

func TestResearchWritePrompt_doesNotRepeatAMarkerOnConsecutiveSentences(t *testing.T) {
	var l Loader
	body, err := l.Text("research_write.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"do not repeat the same citation marker on consecutive sentences", "cite a different passage", "adds no new claim carries no marker"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the research write prompt does not mention %q", want)
		}
	}
}

func TestResearchHarvestPrompt_treatsTheChunkAsAPointerToTheParentSection(t *testing.T) {
	var l Loader
	body, err := l.Text("research_harvest.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{"a chunk id is a pointer", "expanded parent section", "word for word"} {
		if !strings.Contains(lower, want) {
			t.Errorf("the research harvest prompt does not mention %q", want)
		}
	}
}

func TestResearchPlanPrompts_varyRelationVerbsAndGuardDirection(t *testing.T) {
	var l Loader
	for _, name := range []string{"research_plan.prompt", "research_plan_relations.prompt"} {
		body, err := l.Text(name)
		if err != nil {
			t.Fatalf("%s: load: %v", name, err)
		}
		lower := strings.ToLower(body)
		for _, want := range []string{
			"vary the relation verbs",
			"do not default to one safe verb",
			"choose the subject and verb so the sentence with `from` as its subject is literally true",
			"a place does not transform into another place",
			"must agree with the arrow direction",
		} {
			if !strings.Contains(lower, want) {
				t.Errorf("%s does not mention %q", name, want)
			}
		}
	}
}

func TestResearchRevisePlanPrompt_keepsRelationDirectionAndVariety(t *testing.T) {
	var l Loader
	body, err := l.Text("research_revise_plan.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{
		"reads as \"from <relation> to\"",
		"`why` must agree with the arrow direction",
		"vary the verbs",
		"defaulting to one safe verb",
	} {
		if !strings.Contains(lower, want) {
			t.Errorf("research_revise_plan.prompt does not mention %q", want)
		}
	}
}
