package research

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/search"
)

func TestGenerateSimpleSuggestionsUsesTheSimplePrompt(t *testing.T) {
	fake := &scriptModel{texts: []string{`{"questions":["How did the river valley change after the dam?"]}`}}
	deps := suggestionDeps(newMemPool("f1"), "")
	deps.Model = fake
	got, err := GenerateSuggestions(t.Context(), deps, simpleRetrievalMethod, search.Facets{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d suggestions, want 1", len(got))
	}
	if !strings.Contains(fake.last, "chosen Simple Retrieval") {
		t.Fatalf("the simple prompt was not used:\n%s", fake.last)
	}
}

func TestGenerateSimpleSuggestionsTopsUpAndRefusesRephrasings(t *testing.T) {
	first := `{"questions":["How did the river valley change after the dam?"]}`
	second := `{"questions":["How did the river valley change after the dam was built?","What did the new reservoir change for farmers?"]}`
	fake := &scriptModel{texts: []string{first, second}, keepAllPrompts: true}
	deps := suggestionDeps(newMemPool("f1"), "")
	deps.Model = fake
	got, err := GenerateSuggestions(t.Context(), deps, simpleRetrievalMethod, search.Facets{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d suggestions %v, want the original and one new question", len(got), got)
	}
	if got[1].Question != "What did the new reservoir change for farmers?" {
		t.Fatalf("second question = %q, want the rephrasing refused", got[1].Question)
	}
	if len(fake.allPrompts) < 2 || !strings.Contains(fake.allPrompts[1], "after the dam?") {
		t.Fatalf("the top-up prompt did not list the existing question:\n%v", fake.allPrompts)
	}
}

func TestGenerateSimpleSuggestionsCapsAtThePoolSize(t *testing.T) {
	questions := make([]string, 0, SuggestionPoolSize+10)
	for i := 0; i < SuggestionPoolSize+10; i++ {
		questions = append(questions, `"simple question `+string(rune('a'+i%26))+` `+strings.Repeat("x", i)+`?"`)
	}
	answer := `{"questions":[` + strings.Join(questions, ",") + `]}`
	deps := suggestionDeps(newMemPool("f1"), answer)
	deps.Model = &scriptModel{texts: []string{answer}}
	got, err := GenerateSuggestions(t.Context(), deps, simpleRetrievalMethod, search.Facets{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != SuggestionPoolSize {
		t.Fatalf("got %d suggestions, want %d", len(got), SuggestionPoolSize)
	}
}

func TestEnsurePoolFillsTheSimpleRetrievalPool(t *testing.T) {
	p := newMemPool("f1")
	deps := suggestionDeps(p, "")
	deps.Works = func(context.Context) ([]search.Work, error) { return nil, nil }
	deps.Model = &scriptModel{repeat: `{"questions":["How did the river valley change after the dam?"]}`}
	if generated, err := EnsurePool(context.Background(), deps); err != nil || !generated {
		t.Fatalf("generated = %v, err = %v", generated, err)
	}
	if len(p.pool(simpleRetrievalMethod)) != 1 {
		t.Fatalf("simple-retrieval pool = %v, want one question", p.pool(simpleRetrievalMethod))
	}
}
