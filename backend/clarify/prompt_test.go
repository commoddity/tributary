package clarify

import (
	"strings"
	"testing"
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
