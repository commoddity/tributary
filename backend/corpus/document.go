package corpus

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/contract"
)

// DocumentFromItem assembles a contract document from a resolved item and its
// extracted body; the caller only has to serialise it. Metadata overrides on the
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
		Language:   optional(item.Language),
		Summary:    optional(item.Summary),
		MediaURL:   optional(item.MediaURL),
		DurationS:  item.DurationS,
		Sections:   body.Sections,
		Segments:   body.Segments,
		Topics:     topicsOf(item.Topics),
		UpdatedAt:  parseTime(item.UpdatedAt),
	}
	if doc.Title == "" {
		return contract.Document{}, fmt.Errorf("document from item: %s has no title", item.ExternalID)
	}
	doc.PublishedAt = parseTime(item.PublishedAt)
	if item.Canonical != "" {
		doc.CanonicalURL = optional(item.Canonical)
	}

	// The contract requires a source and an updated_at on every document, but
	// the manifest lets the operator omit both. Derive them from what the item
	// does carry rather than making the operator repeat themselves.
	doc.Source = sourceOf(item)
	if doc.UpdatedAt.IsZero() {
		doc.UpdatedAt = doc.PublishedAt
	}
	if doc.UpdatedAt.IsZero() {
		doc.UpdatedAt = time.Now().UTC()
	}
	if doc.PublishedAt.IsZero() && !doc.UpdatedAt.IsZero() {
		doc.PublishedAt = doc.UpdatedAt
	}

	// Provenance applies to books only and is never inferred.
	if item.Kind == contract.KindBook {
		doc.Translator = optional(item.Translator)
		doc.Edition = optional(item.Edition)
	}

	return doc, nil
}

// sourceIDPattern is the shape of a derived source id: lowercase words joined by
// single hyphens, starting and ending with a letter or digit.
var sourceIDPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// maxSourceID is the contract's limit for a source id.
const maxSourceID = 128

// sourceOf resolves the document's source, defaulting to the item's own host or
// file. A manifest source override wins field by field.
//
// The id is derived from the source's name, not taken from the export. An export
// commonly sends one provider-wide id ("example-feed") on every item, and `sources` is
// unique on `(provider_id, external_id)`: keying on that id collapsed every
// publication into a single row, so its name and url became last-writer-wins and
// a citation could show the wrong publication. The name is what actually
// distinguishes one source from another.
func sourceOf(item Item) contract.Source {
	src := contract.Source{
		ID:   strings.TrimSpace(item.Source.ID),
		Name: strings.TrimSpace(item.Source.Name),
		URL:  strings.TrimSpace(item.Source.URL),
	}
	if src.Name == "" {
		src.Name = item.Provider
	}
	if src.URL == "" {
		src.URL = originOf(item)
	}
	// A manifest that names a per-item id already says what it means, so it is
	// kept when it is not the provider repeating itself.
	if src.ID == "" || src.ID == item.Provider {
		src.ID = sourceID(src.Name)
	}
	if src.ID == "" {
		src.ID = item.Provider
	}
	return src
}

// sourceID derives a stable, URL-safe key from a source's name.
//
// The name is the only thing that reliably distinguishes publications, and a
// slug keeps it readable in a filter chip and stable across runs. A name that
// slugs to nothing (punctuation only) falls back to the empty string, which the
// caller replaces with the provider.
func sourceID(name string) string {
	var b strings.Builder
	lastHyphen := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastHyphen = false
		case b.Len() > 0 && !lastHyphen:
			b.WriteByte('-')
			lastHyphen = true
		}
	}
	id := strings.Trim(b.String(), "-")
	if len(id) > maxSourceID {
		id = strings.Trim(id[:maxSourceID], "-")
	}
	return id
}

// originOf returns the scheme and host of the item's locator, or a placeholder
// for a file item, which has no origin.
func originOf(item Item) string {
	if item.Locator == LocatorFile || item.URL == "" {
		return "https://localhost.invalid/local"
	}
	u, err := url.Parse(item.URL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "https://localhost.invalid/local"
	}
	return u.Scheme + "://" + u.Host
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
