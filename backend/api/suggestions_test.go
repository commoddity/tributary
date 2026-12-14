package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/database/store"
)

type fakeSuggestionReader struct {
	pools map[string][]store.Suggestion
	err   error
}

func (f fakeSuggestionReader) Suggestions(context.Context) (map[string][]store.Suggestion, error) {
	return f.pools, f.err
}

func getSuggestions(t *testing.T, reader api.SuggestionReader) (int, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	api.NewSuggestions(reader).Get(rec, httptest.NewRequest(http.MethodGet, "/v1/research/suggestions", nil))
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v (%s)", err, rec.Body.String())
	}
	return rec.Code, body
}

func TestSuggestionsAnswersOnePoolPerMethod(t *testing.T) {
	code, body := getSuggestions(t, fakeSuggestionReader{pools: map[string][]store.Suggestion{
		"literature-review": {{Question: "Did enclosure change tenure?"}},
		"compare-sources": {
			{
				Question: "Is the fault in the crisis or in the response that met it?",
				Claim:    "Whether a crisis causes a policy or follows from it.",
				Works: []store.SuggestionWork{
					{Title: "The Social Cancer", Authors: []string{"J. Rizal"}, Year: 1912, Kind: "book"},
					{Title: "The Underdogs", Authors: []string{"M. Azuela"}, Year: 1915, Kind: "book"},
				},
			},
		},
	}})
	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	pools, ok := body["pools"].(map[string]any)
	if !ok {
		t.Fatalf("the answer carries no pools object: %v", body)
	}
	if _, stillThere := body["questions"]; stillThere {
		t.Fatalf("the answer still carries the old questions list: %v", body)
	}
	survey, ok := pools["literature-review"].([]any)
	if !ok || len(survey) != 1 {
		t.Fatalf("survey pool = %v, want one example", pools["literature-review"])
	}
	compare, ok := pools["compare-sources"].([]any)
	if !ok || len(compare) != 1 {
		t.Fatalf("compare pool = %v, want one example", pools["compare-sources"])
	}
	first, _ := compare[0].(map[string]any)
	works, ok := first["works"].([]any)
	if !ok || len(works) != 2 {
		t.Fatalf("the comparison's works = %v, want both works", first["works"])
	}
	named, _ := works[0].(map[string]any)
	if named["title"] != "The Social Cancer" {
		t.Fatalf("works[0] = %v, want its title", works[0])
	}
	if named["year"] != float64(1912) {
		t.Fatalf("works[0].year = %v, want the catalogue's year", named["year"])
	}
	authors, _ := named["authors"].([]any)
	if len(authors) != 1 || authors[0] != "J. Rizal" {
		t.Fatalf("works[0].authors = %v, want the catalogue's author", named["authors"])
	}
	if _, hasWorks := survey[0].(map[string]any)["works"]; hasWorks {
		t.Fatalf("a survey example carries a works list: %v", survey[0])
	}
	if first["claim"] != "Whether a crisis causes a policy or follows from it." {
		t.Fatalf("the comparison's claim = %v, want the stored one", first["claim"])
	}
	if _, hasClaim := survey[0].(map[string]any)["claim"]; hasClaim {
		t.Fatalf("a survey example carries a claim: %v", survey[0])
	}
}

func TestSuggestionsOmitsAMethodWithNoExamples(t *testing.T) {
	code, body := getSuggestions(t, fakeSuggestionReader{pools: map[string][]store.Suggestion{
		"literature-review": {{Question: "Did enclosure change tenure?"}},
		"build-a-timeline":  {},
	}})
	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	pools := body["pools"].(map[string]any)
	if _, ok := pools["build-a-timeline"]; ok {
		t.Fatalf("an empty method is present: %v", pools)
	}
}

func TestSuggestionsSurvivesAnUnwiredReader(t *testing.T) {
	code, body := getSuggestions(t, nil)
	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	pools, ok := body["pools"].(map[string]any)
	if !ok || len(pools) != 0 {
		t.Fatalf("pools = %v, want an empty object", body["pools"])
	}
}
