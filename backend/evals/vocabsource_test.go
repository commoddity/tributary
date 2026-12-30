package evals

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestSeedQuestionsFromCollectionsAreDeterministicAndCarryWorks(t *testing.T) {
	brief := CollectionsBrief{Collections: []Collection{
		{
			Title: "Alpha Collection", Slug: "alpha",
			Summary: "a synthetic summary",
			Items:   []Item{{Title: "First Synthetic Work"}, {Title: "Second Synthetic Work"}},
		},
		{Title: "Beta Collection", Slug: "beta", Summary: "another synthetic summary"},
	}}
	seeds := SeedQuestionsFromCollections(brief, 10)
	if len(seeds) != 2 {
		t.Fatalf("seeds = %d, want 2", len(seeds))
	}
	if seeds[0].ID != "col-alpha" || seeds[1].ID != "col-beta" {
		t.Fatalf("ids = %q, %q", seeds[0].ID, seeds[1].ID)
	}
	if len(seeds[0].Works) != 2 || seeds[0].Works[0] != "First Synthetic Work" {
		t.Fatalf("works = %+v", seeds[0].Works)
	}
	if !strings.Contains(seeds[0].Question, "Alpha Collection") {
		t.Fatalf("question = %q", seeds[0].Question)
	}
	again := SeedQuestionsFromCollections(brief, 10)
	for i := range seeds {
		if seeds[i].Question != again[i].Question || strings.Join(seeds[i].Works, "|") != strings.Join(again[i].Works, "|") {
			t.Fatalf("seed %d is not deterministic: %+v vs %+v", i, seeds[i], again[i])
		}
	}
}

func TestSeedQuestionsFromSuggestionsWalkAllMethods(t *testing.T) {
	snap := SuggestionSnapshot{Fingerprint: "fp1", Methods: map[string][]SuggestionEntry{
		"literature-review": {{Question: "Synthetic question one?", Works: []string{"Work A"}}},
		"build-a-timeline":  {{Question: "Synthetic question two?"}},
	}}
	seeds := SeedQuestionsFromSuggestions(snap)
	if len(seeds) != 2 {
		t.Fatalf("seeds = %d, want 2", len(seeds))
	}
	if seeds[0].ID != "pool-build-a-timeline-1" || seeds[1].ID != "pool-literature-review-1" {
		t.Fatalf("ids = %q, %q", seeds[0].ID, seeds[1].ID)
	}
}

func TestVocabEvalSetFlagsUnmappedWorksAndResolvesMapped(t *testing.T) {
	seeds := []SeedQuestion{{
		ID:       "col-alpha",
		Question: "A synthetic question?",
		Works:    []string{"Mapped Work", "Unmapped Work"},
	}}
	gold := map[string][]GoldItem{"mapped work": {{Provider: "p", ExternalID: "e1"}}}
	set := VocabEvalSet("paired", seeds, gold, 5)
	if len(set.Questions) != 1 {
		t.Fatalf("questions = %d, want 1", len(set.Questions))
	}
	q := set.Questions[0]
	if len(q.Gold) != 1 || q.Gold[0].ExternalID != "e1" {
		t.Fatalf("gold = %+v", q.Gold)
	}
	if q.Mode != ModeResearch || q.Class != ClassGeneral {
		t.Fatalf("question defaults = %+v", q)
	}
	if !strings.Contains(q.Notes, "Unmapped Work") {
		t.Fatalf("unmapped work not flagged: %q", q.Notes)
	}
	body, err := serializeSet(set)
	if err == nil {
		if _, perr := Parse(body); perr != nil {
			t.Fatalf("built set does not parse: %v", perr)
		}
	}
}

func serializeSet(set Set) ([]byte, error) {
	return yaml.Marshal(set)
}
