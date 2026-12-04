package corpus

import (
	"fmt"
	"strings"
	"time"

	"github.com/commoddity/tributary/internal/contract"
)

// DocumentFromItem assembles a contract document from a resolved item and its
// extracted body, so T41 only has to serialise it. Metadata overrides on the
// item win over anything an adapter guessed.
func DocumentFromItem(item Item, body Body) (contract.Document, error) {
	if body.IsEmpty() {
		return contract.Document{}, fmt.Errorf("document from item: %s has no extracted body", item.ExternalID)
	}
	if len(body.Sections) > 0 && len(body.Segments) > 0 {
		return contract.Document{}, fmt.Errorf("document from item: body has both sections and segments")
	}
	if item.Provider == "" || item.ExternalID == "" {
		return contract.Document{}, fmt.Errorf("document from item: provider and external_id are required")
	}

	doc := contract.Document{
		Provider:   item.Provider,
		ExternalID: item.ExternalID,
		Kind:       item.Kind,
		Title:      item.Title,
		Authors:    append([]string(nil), item.Authors...),
		Source: contract.Source{
			ID:   item.Source.ID,
			Name: item.Source.Name,
			URL:  item.Source.URL,
		},
		Language:  optional(item.Language),
		Summary:   optional(item.Summary),
		Sections:  body.Sections,
		Segments:  body.Segments,
		Topics:    topicsOf(item.Topics),
		UpdatedAt: parseTime(item.UpdatedAt),
	}
	if doc.Title == "" {
		doc.Title = firstNonEmpty(item.ExternalID, item.Canonical)
	}
	doc.PublishedAt = parseTime(item.PublishedAt)
	if item.Canonical != "" {
		doc.CanonicalURL = optional(item.Canonical)
	}

	// Provenance applies to books only and is never inferred.
	if item.Kind == contract.KindBook {
		doc.Translator = optional(item.Translator)
		doc.Edition = optional(item.Edition)
	}

	return doc, nil
}

// optional returns nil for an empty string, so the contract sees "absent"
// rather than an empty value it would reject.
func optional(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

// parseTime returns the zero time for an empty or unparseable value. The
// contract validator rejects a document whose dates are missing, so a bad date
// here surfaces there rather than being silently invented.
func parseTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

func topicsOf(in []Topic) []contract.Topic {
	if len(in) == 0 {
		return nil
	}
	out := make([]contract.Topic, 0, len(in))
	for _, t := range in {
		out = append(out, contract.Topic{Slug: t.Slug, Name: t.Name, Category: t.Category})
	}
	return out
}
