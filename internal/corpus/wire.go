package corpus

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/commoddity/tributary/internal/contract"
)

// wireDocument is the JSON shape `PUT /v1/documents` accepts, matching
// schemas/document.v1.json field for field.
//
// contract.Document deliberately carries no JSON tags: it is decoded from raw
// JSON at the boundary, never serialised from it. So the importer states the
// wire shape here, in one place, rather than marshalling the internal struct
// and hoping the field names agree.
type wireDocument struct {
	Provider     string        `json:"provider"`
	ExternalID   string        `json:"external_id"`
	Kind         string        `json:"kind"`
	Title        string        `json:"title"`
	Authors      []string      `json:"authors"`
	Source       wireSource    `json:"source"`
	PublishedAt  string        `json:"published_at"`
	UpdatedAt    string        `json:"updated_at"`
	Language     *string       `json:"language,omitempty"`
	CanonicalURL *string       `json:"canonical_url,omitempty"`
	MediaURL     *string       `json:"media_url,omitempty"`
	DurationS    *int          `json:"duration_s,omitempty"`
	Topics       []wireTopic   `json:"topics"`
	Summary      *string       `json:"summary,omitempty"`
	Translator   *string       `json:"translator,omitempty"`
	Edition      *string       `json:"edition,omitempty"`
	Sections     []wireSection `json:"sections,omitempty"`
	Segments     []wireSegment `json:"segments,omitempty"`
}

type wireSource struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type wireTopic struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

type wireSection struct {
	Path  []string `json:"path"`
	Title string   `json:"title"`
	Text  string   `json:"text"`
}

type wireSegment struct {
	StartMs int64  `json:"start_ms"`
	EndMs   int64  `json:"end_ms"`
	Text    string `json:"text"`
}

// EncodeDocument turns a validated contract document into the wire JSON the
// ingest API accepts. It is the one place that knows the field names.
func EncodeDocument(doc contract.Document) (json.RawMessage, error) {
	if doc.Provider == "" || doc.ExternalID == "" {
		return nil, fmt.Errorf("encode document: provider and external_id are required")
	}
	w := wireDocument{
		Provider:     doc.Provider,
		ExternalID:   doc.ExternalID,
		Kind:         string(doc.Kind),
		Title:        doc.Title,
		Authors:      doc.Authors,
		Source:       wireSource{ID: doc.Source.ID, Name: doc.Source.Name, URL: doc.Source.URL},
		PublishedAt:  formatTime(doc.PublishedAt),
		UpdatedAt:    formatTime(doc.UpdatedAt),
		Language:     doc.Language,
		CanonicalURL: doc.CanonicalURL,
		MediaURL:     doc.MediaURL,
		DurationS:    doc.DurationS,
		Summary:      doc.Summary,
		Translator:   doc.Translator,
		Edition:      doc.Edition,
	}
	// Topics is required by the schema as an array; nil would marshal as null,
	// which the contract rejects.
	w.Topics = make([]wireTopic, 0, len(doc.Topics))
	for _, t := range doc.Topics {
		w.Topics = append(w.Topics, wireTopic{Slug: t.Slug, Name: t.Name, Category: t.Category})
	}
	if doc.Authors == nil {
		w.Authors = []string{}
	}
	for _, s := range doc.Sections {
		w.Sections = append(w.Sections, wireSection{Path: s.Path, Title: s.Title, Text: s.Text})
	}
	for _, s := range doc.Segments {
		w.Segments = append(w.Segments, wireSegment{StartMs: s.StartMs, EndMs: s.EndMs, Text: s.Text})
	}
	return json.Marshal(w)
}

// formatTime renders a time the way the schema's date/date-time pattern wants.
// The zero time becomes empty, which the validator rejects rather than the
// encoder inventing a date.
func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}
