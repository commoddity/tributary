package prompts

import (
	"strings"
	"testing"
)

// TestAnswerPrompt_forbidsInventedSpecifics pins the instruction that a 40-question
// eval found necessary.
//
// The measured failure: an answer introduced a headline ("IMF and World Bank-Backed
// Reforms Have Spiked Nigeria's Meat Prices") and a named journalist that appeared in
// no supplied passage. A named headline and a named author read as sourced, so this is
// the failure most likely to fool a reader. The prompt permitted general knowledge when
// "genuinely needed", which is a judgement the model resolves in favour of writing more.
func TestAnswerPrompt_forbidsInventedSpecifics(t *testing.T) {
	var l Loader
	body, err := l.Text("clarify_answer.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	lower := strings.ToLower(body)
	for _, want := range []string{
		"headline",
		"author name",
		"invent",
	} {
		if !strings.Contains(lower, want) {
			t.Errorf("the answer prompt does not mention %q", want)
		}
	}
}

// TestAnswerPrompt_doesNotOfferAnUnconditionalKnowledgeEscape records the removal of
// the clause that let a model fill a gap from outside the corpus.
//
// The old text was: "Do not fill a gap with general knowledge unless you label it as
// such and it is genuinely needed." The escape hatch is the problem: "genuinely needed"
// is decided by the same model that wants to write a complete answer, and the measured
// result was invented specifics rather than labelled generalities.
func TestAnswerPrompt_doesNotOfferAnUnconditionalKnowledgeEscape(t *testing.T) {
	var l Loader
	body, err := l.Text("clarify_answer.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if strings.Contains(body, "unless you label it as such and it is genuinely needed") {
		t.Fatal("the unconditional general-knowledge escape is still present")
	}
}

// TestAnswerPrompt_lengthIsEarned records the instruction the length correlation
// justified: unfaithful answers were 31% longer than faithful ones, so length must be
// presented as something the passages earn rather than as a shape to fill.
func TestAnswerPrompt_lengthIsEarned(t *testing.T) {
	var l Loader
	body, err := l.Text("clarify_answer.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !strings.Contains(strings.ToLower(body), "as long as the passages support") {
		t.Error("the prompt does not say length must be earned by the passages")
	}
}
