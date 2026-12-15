package clarify

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

func promptOf(t *testing.T, sel Selection, passages []Passage) string {
	t.Helper()
	m := &chainModel{text: "An answer [1]."}
	fake := &search.FakeRetriever{
		ExpandFn: func(_ context.Context, id int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: id, Text: "alpha bravo"}, nil
		},
	}
	eng := NewEngine(fake, nil, nil, 4)
	eng.Chain = &model.Chain{Chat: []model.Hop{{Provider: "fake", Model: "fake", Caller: m}}}
	if err := eng.AnswerFrom(t.Context(), "what does alpha mean", Context{Passages: passages, Selection: sel}, 0, func(Event) error { return nil }); err != nil {
		t.Fatalf("answer: %v", err)
	}
	return m.prompt
}

func onePassage() []Passage {
	return []Passage{{Number: 1, Title: "A Work", Text: "alpha bravo"}}
}

func TestClarifyPromptStatesTheSelection(t *testing.T) {
	prompt := promptOf(t, Selection{
		Scope: ScopeReport, ReportCited: 57, ReportSupplied: 4, Supplied: 4, Candidates: 60, Omitted: 56, UsedTokens: 1_500, BudgetTokens: 16_000,
	}, onePassage())

	if !strings.Contains(prompt, "4 of the report's 57 cited passages") {
		t.Fatalf("the prompt does not say how much of the report it was given:\n%s", prompt)
	}
	if strings.Contains(prompt, "the passages it cited, and further passages from the same works") {
		t.Fatal("the prompt still claims the passages are the report's whole evidence")
	}
	if !strings.Contains(prompt, "absence here is not evidence") {
		t.Fatalf("the prompt does not say an absence is not a finding:\n%s", prompt)
	}
}

func TestClarifyPromptStatesAFullSelection(t *testing.T) {
	prompt := promptOf(t, Selection{Scope: ScopeReport, ReportCited: 57, ReportSupplied: 57, Supplied: 57, Candidates: 57}, onePassage())

	if !strings.Contains(prompt, "every one of the report's 57 cited passages") {
		t.Fatalf("a full selection does not say so:\n%s", prompt)
	}
	if strings.Contains(prompt, "left out for length") {
		t.Fatal("a full selection claims passages were left out")
	}
}

func TestClarifyPromptNamesTheSearchScopeForACorpusAnswer(t *testing.T) {
	prompt := promptOf(t, Selection{Scope: ScopeCorpus, Supplied: 12, Candidates: 12}, onePassage())

	if !strings.Contains(prompt, "12 passages a search of the corpus returned") {
		t.Fatalf("a corpus answer does not say where its passages came from:\n%s", prompt)
	}
	if strings.Contains(prompt, "cited passages") {
		t.Fatal("a corpus answer claims to be drawn from a report it never read")
	}
}
