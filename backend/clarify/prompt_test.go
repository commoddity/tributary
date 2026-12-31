package clarify

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/prompts"
)

func TestPromptBytes_countMatchesRenderedPrompt(t *testing.T) {
	tmpl := "Read these.\n{{passages}}\n{{selection}}\nQuestion: {{question}}"
	in := Context{
		Passages:  []Passage{{Number: 1, Title: "Doc", Text: "alpha bravo"}},
		Selection: Selection{Scope: ScopeReport, ReportCited: 1, ReportSupplied: 1, Supplied: 1},
	}
	got := PromptBytes(tmpl, "what does alpha mean", in)
	if want := len(PromptText(tmpl, "what does alpha mean", in)); got != want {
		t.Fatalf("PromptBytes = %d, want %d", got, want)
	}
}

func TestPromptBytes_tracksAssembledPassageSize(t *testing.T) {
	tmpl := "{{passages}} {{selection}} {{question}}"
	small := Context{Passages: []Passage{{Number: 1, Title: "Doc", Text: "alpha"}}}
	passage := strings.Repeat("x", 4000)
	large := Context{Passages: []Passage{{Number: 1, Title: "Doc", Text: passage}}}
	if diff := PromptBytes(tmpl, "q", large) - PromptBytes(tmpl, "q", small); diff != 4000-len("alpha") {
		t.Fatalf("PromptBytes grew by %d, want %d", diff, 4000-len("alpha"))
	}
}

func TestTheShippedClarifyPromptStatesADisagreementInTheBody(t *testing.T) {
	text, err := prompts.Loader{}.Text(PromptFile)
	if err != nil {
		t.Fatalf("load %s: %v", PromptFile, err)
	}
	for _, gone := range []string{"Disagreement A:", "Disagreement B:"} {
		if strings.Contains(text, gone) {
			t.Fatalf("the prompt still asks for the %q closing line, so a reader sees a component instead of prose", gone)
		}
	}
	lower := strings.ToLower(text)
	if !strings.Contains(lower, "in the body") {
		t.Fatal("the prompt does not say where a disagreement goes, so the model may still append a closing line")
	}
	if !strings.Contains(text, "Limit:") {
		t.Fatal("the prompt dropped the Limit line, which is the one closing line the body cannot replace")
	}
}
