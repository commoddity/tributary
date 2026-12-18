package corpus

import (
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/contract"
)

func TestEncodeDocumentDerivesParagraphStarts(t *testing.T) {
	doc := contract.Document{
		Provider:   "example-press",
		ExternalID: "book-one",
		Kind:       contract.KindArticle,
		Title:      "Book One",
		Authors:    []string{"Ada Lovelace"},
		Source:     contract.Source{ID: "example-press", Name: "Example Press", URL: "https://example.test"},
		UpdatedAt:  time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		Sections: []contract.Section{{
			Path:              []string{"Body"},
			Title:             "Body",
			Text:              "Heading First paragraph. Second paragraph.",
			Paragraphs:        []string{"Heading", "First paragraph.", "Second paragraph."},
			ParagraphHeadings: []int{0},
		}},
	}
	raw, err := EncodeDocument(doc)
	if err != nil {
		t.Fatalf("EncodeDocument: %v", err)
	}
	if !strings.Contains(string(raw), `"paragraph_starts":[0,8,25]`) {
		t.Fatalf("paragraph_starts missing from wire: %s", raw)
	}
	if !strings.Contains(string(raw), `"heading_starts":[0]`) {
		t.Fatalf("heading_starts missing from wire: %s", raw)
	}
}
