package prompts

import (
	"strings"
	"testing"
)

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

func TestAnswerPrompt_asksForTwoCitedSidesWhenTheSourcesDisagree(t *testing.T) {
	var l Loader
	body, err := l.Text("clarify_answer.prompt")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	for _, want := range []string{"Disagreement A:", "Disagreement B:", "different works"} {
		if !strings.Contains(body, want) {
			t.Errorf("the answer prompt does not mention %q", want)
		}
	}
}
