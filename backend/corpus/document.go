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
		Provider:     item.Provider,
		ExternalID:   item.ExternalID,
		Kind:         item.Kind,
		Title:        item.Title,
		Authors:      append([]string(nil), item.Authors...),
		Language:     optional(item.Language),
		Summary:      optional(item.Summary),
		MediaURL:     optional(item.MediaURL),
		DurationS:    item.DurationS,
		Sections:     body.Sections,
		Segments:     body.Segments,
		Topics:       topicsOf(item.Topics),
		UpdatedAt:    parseTime(item.UpdatedAt),
		IsJournalism: item.IsJournalism,
	}
	if doc.Title == "" {
		return contract.Document{}, fmt.Errorf("document from item: %s has no title", item.ExternalID)
	}
	if pub, precision := parsePublished(item.PublishedAt, item.UpdatedAt); pub != nil {
		doc.PublishedAt = pub
		doc.DatePrecision = precision
	} else {
		doc.DatePrecision = contract.PrecisionUnknown
	}
	if item.Canonical != "" {
		doc.CanonicalURL = optional(item.Canonical)
	}

	doc.Source = sourceOf(item)
	if doc.UpdatedAt.IsZero() && doc.PublishedAt != nil {
		doc.UpdatedAt = *doc.PublishedAt
	}
	if doc.UpdatedAt.IsZero() {
		doc.UpdatedAt = time.Now().UTC()
	}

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
	if src.ID == "" || src.ID == item.Provider {
		src.ID = sourceID(src.Name)
	}
	if src.ID == "" {
		src.ID = item.Provider
	}
	return src
}

// sourceID derives a stable, URL-safe key from a source's name.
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

// parsePublished reads a stated publication date and the precision it states:
// a bare year is stored as 1 January with precision year, a year-month as the
// first with precision month, and a full date as day. Empty yields nil and
// unknown. A stated date after updatedAt is left for the contract to refuse.
func parsePublished(published, updated string) (*time.Time, contract.DatePrecision) {
	s := strings.TrimSpace(published)
	if s == "" {
		return nil, contract.PrecisionUnknown
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			u := t.UTC()
			return &u, contract.PrecisionDay
		}
	}
	if len(s) == 4 {
		if t, err := time.Parse("2006", s); err == nil {
			u := t.UTC()
			return &u, contract.PrecisionYear
		}
	}
	if len(s) == 7 {
		if t, err := time.Parse("2006-01", s); err == nil {
			u := t.UTC()
			return &u, contract.PrecisionMonth
		}
	}
	return nil, contract.PrecisionUnknown
}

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
