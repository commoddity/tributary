// Package corpus turns a corpus manifest into contract-shaped documents.
//
// It is the importer's core: this package does no fetching and no extraction
// by itself. LoadManifest reads a hand-written JSONL manifest and resolves each
// line into an Item with a locator and a canonical URL. Extraction adapters
// consume those items later.
package corpus

import (
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"

	"github.com/commoddity/tributary/internal/contract"
)

// LocatorKind says how an Item is reached.
type LocatorKind string

// Locator kinds.
const (
	// LocatorURL is a remote resource the importer fetches.
	LocatorURL LocatorKind = "url"
	// LocatorFile is a file beside the manifest.
	LocatorFile LocatorKind = "file"
)

// Item is one manifest line, resolved.
type Item struct {
	// Line is the 1-based physical line in the manifest.
	Line int

	Locator   LocatorKind
	URL       string // absolute and validated when Locator is LocatorURL
	File      string // absolute path inside the manifest directory when LocatorFile
	Canonical string // resolved canonical URL; empty only for kind "other"

	// Deleted marks a tombstone from an export: the item existed and was
	// removed upstream. A tombstone deletes the stored document and carries no
	// locator, so it is never extracted.
	Deleted bool

	Kind       contract.Kind
	Provider   string
	ExternalID string
	Title      string
	Authors    []string
	Source     Source
	// Revision is the source's own version marker, when it has one. It is
	// part of the extraction fingerprint, so a source that bumps it forces a
	// re-extract even when the locator did not move.
	Revision    string
	PublishedAt string
	UpdatedAt   string
	Language    string
	Summary     string
	Topics      []Topic
	Translator  string
	Edition     string
	// MediaURL is the downloadable audio or video file, when the source has one.
	// A spoken item's locator is its page; this is the media itself, which is
	// what a future transcription adapter reads.
	MediaURL string
	// DurationS is the media length in whole seconds, when known.
	DurationS *int
}

// Source is the optional source override.
type Source struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

// Topic is the optional topic override.
type Topic struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

// ItemError is one rejected line. It never stops the rest of the file.
type ItemError struct {
	Line    int
	Locator string
	Message string
}

func (e ItemError) Error() string {
	if e.Locator == "" {
		return fmt.Sprintf("line %d: %s", e.Line, e.Message)
	}
	return fmt.Sprintf("line %d (%s): %s", e.Line, e.Locator, e.Message)
}

// ItemErrors is every rejected line, in file order.
type ItemErrors []ItemError

func (e ItemErrors) Error() string {
	msgs := make([]string, len(e))
	for i := range e {
		msgs[i] = e[i].Error()
	}
	return strings.Join(msgs, "; ")
}

// canonicalFor resolves the canonical URL for one raw item. A URL locator is
// its own canonical URL unless overridden. A file locator must supply one,
// because a local path is not something a citation can link to.
func canonicalFor(line int, kind contract.Kind, raw string, isFile bool) (string, error) {
	if raw == "" {
		if kind == contract.KindOther {
			return "", nil
		}
		if isFile {
			return "", fmt.Errorf("missing canonical_url for a file item of kind %q", kind)
		}
		return "", nil // a URL locator defaults to itself; filled by the caller
	}
	if !contract.ValidURL(raw) {
		return "", fmt.Errorf("invalid canonical_url %q", raw)
	}
	return raw, nil
}

// itemIdentity resolves the provider and external id for an item.
//
// external_id is the idempotency key: it identifies the document for an update,
// a skip and a delete. Deriving it from the locator would mean a changed URL
// creates a second document instead of updating the first, so it is required
// and is never inferred. provider may be omitted only when it derives from the
// locator's host, because the host is stable for one corpus.
func itemIdentity(rawURL, rawFile, provider, externalID string) (string, string, error) {
	e := strings.TrimSpace(externalID)
	if e == "" {
		return "", "", fmt.Errorf("external_id is required: it is the idempotency key")
	}

	p := strings.TrimSpace(provider)
	if p == "" {
		if rawURL != "" {
			u, err := url.Parse(rawURL)
			if err != nil {
				return "", "", fmt.Errorf("parse locator %q: %w", rawURL, err)
			}
			p = u.Hostname()
		} else {
			p = filepath.Base(filepath.Dir(rawFile))
		}
		if normaliseProvider(p) == "" {
			return "", "", fmt.Errorf("cannot derive a provider from %q; send provider", firstNonEmpty(rawURL, rawFile))
		}
	}
	return normaliseProvider(p), clip(e, 512), nil
}

// normaliseProvider makes a provider slug acceptable to the document contract:
// lowercase, alphanumeric runs joined by single hyphens.
func normaliseProvider(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	return clip(out, 64)
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v != "" {
			return v
		}
	}
	return ""
}

// sortItems orders items by line so callers see the manifest in file order
// regardless of how they collected them.
func sortItems(items []Item) {
	sort.SliceStable(items, func(i, j int) bool { return items[i].Line < items[j].Line })
}
