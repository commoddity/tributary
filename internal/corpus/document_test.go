package corpus

import (
	"testing"
	"time"

	"github.com/commoddity/tributary/internal/contract"
)

func TestDocumentFromItem(t *testing.T) {
	item := Item{
		Line:       4,
		Kind:       contract.KindBook,
		URL:        "https://example.org/books/example.epub",
		Canonical:  "https://example.org/books/example.epub",
		Provider:   "example-org",
		ExternalID: "example",
		Title:      "Example Novel",
		Authors:    []string{"B. Author"},
		Translator: "C. Translator",
		Edition:    "2nd revised",
		Language:   "en",
		Topics:     []Topic{{Slug: "fiction", Name: "Fiction", Category: "arts"}},
	}
	body := Body{Sections: []Section{
		{Path: []string{"Chapter One"}, Title: "Chapter One", Text: "First paragraph."},
		{Path: []string{"Chapter Two"}, Title: "Chapter Two", Text: "Second paragraph."},
	}}

	doc, err := DocumentFromItem(item, body)
	if err != nil {
		t.Fatalf("DocumentFromItem: %v", err)
	}
	if doc.Translator == nil || *doc.Translator != "C. Translator" {
		t.Fatalf("translator = %v", doc.Translator)
	}
	if doc.Edition == nil || *doc.Edition != "2nd revised" {
		t.Fatalf("edition = %v", doc.Edition)
	}
	if doc.CanonicalURL == nil || *doc.CanonicalURL != item.Canonical {
		t.Fatalf("canonical = %v", doc.CanonicalURL)
	}
	if len(doc.Sections) != 2 {
		t.Fatalf("sections = %d", len(doc.Sections))
	}
}

func TestDocumentFromItemNotBookHasNoProvenance(t *testing.T) {
	item := Item{
		Kind:       contract.KindArticle,
		URL:        "https://example.org/a",
		Canonical:  "https://example.org/a",
		Provider:   "example-org",
		ExternalID: "a",
		Title:      "An Article",
	}
	doc, err := DocumentFromItem(item, Body{Sections: []Section{{Path: []string{"T"}, Title: "T", Text: "x"}}})
	if err != nil {
		t.Fatalf("DocumentFromItem: %v", err)
	}
	if doc.Translator != nil || doc.Edition != nil {
		t.Fatal("provenance must not be set on a non-book document")
	}
}

func TestDocumentFromItemEmptyBody(t *testing.T) {
	item := Item{Kind: contract.KindArticle, URL: "https://example.org/a", Provider: "p", ExternalID: "e", Title: "T"}
	if _, err := DocumentFromItem(item, Body{}); err == nil {
		t.Fatal("want an error for an empty body")
	}
}

func TestDocumentFromItemTimestampsAreUTC(t *testing.T) {
	item := Item{
		Kind:        contract.KindArticle,
		URL:         "https://example.org/a",
		Provider:    "p",
		ExternalID:  "e",
		Title:       "T",
		PublishedAt: "1998-05-01T12:00:00+02:00",
		UpdatedAt:   "2026-12-03T10:00:00Z",
	}
	doc, err := DocumentFromItem(item, Body{Sections: []Section{{Path: []string{"T"}, Title: "T", Text: "x"}}})
	if err != nil {
		t.Fatalf("DocumentFromItem: %v", err)
	}
	if doc.PublishedAt.Location() != time.UTC {
		t.Fatalf("published_at location = %v, want UTC", doc.PublishedAt.Location())
	}
}
