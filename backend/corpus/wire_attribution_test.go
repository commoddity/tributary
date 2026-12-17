package corpus_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/corpus"
)

func strPtr(s string) *string { return &s }

func TestEncodeDocument_attributionRoundTrip(t *testing.T) {
	doc := contract.Document{
		Provider:     "example-press",
		ExternalID:   "book-1",
		Kind:         contract.KindBook,
		Title:        "A Sample Book",
		Authors:      []string{"Ada Lovelace"},
		CanonicalURL: strPtr("https://example.com/books/sample"),
		Source:       contract.Source{ID: "example-press", Name: "Example Press", URL: "https://example.com/press"},
		UpdatedAt:    time.Date(2020, 6, 16, 8, 30, 0, 0, time.UTC),
		IsJournalism: true,
		Topics:       []contract.Topic{},
		Sections: []contract.Section{
			{
				Path:        []string{"Chapter 1"},
				Title:       "Departure",
				Text:        "The ship left the harbor.",
				Attribution: &contract.Attribution{Work: "Harbor Notes", Authors: []string{"A. Writer"}},
			},
		},
	}
	raw, err := corpus.EncodeDocument(doc)
	if err != nil {
		t.Fatal(err)
	}
	got, verr := contract.Validate(raw, 1_000_000)
	if verr != nil {
		t.Fatalf("Validate: %v (raw: %s)", verr, raw)
	}
	if !got.IsJournalism {
		t.Fatalf("is_journalism lost through EncodeDocument: %s", raw)
	}
	attr := got.Sections[0].Attribution
	if attr == nil || attr.Work != "Harbor Notes" || len(attr.Authors) != 1 || attr.Authors[0] != "A. Writer" {
		t.Fatalf("attribution = %+v", attr)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	section := fields["sections"].([]any)[0].(map[string]any)
	if _, ok := section["attribution"]; !ok {
		t.Fatalf("encoded section missing attribution: %s", raw)
	}
}
