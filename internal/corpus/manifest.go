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

	Kind        contract.Kind
	Provider    string
	ExternalID  string
	Title       string
	Authors     []string
	Source      Source
	PublishedAt string
	UpdatedAt   string
	Language    string
	Summary     string
	Topics      []Topic
	Translator  string
	Edition     string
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

// deriveIdentity returns the provider and external id for an item. An explicit
// override wins. Otherwise the pair derives from the locator in one documented
// way: the provider is the host, or the parent directory name for a file, and
// the external id is the last path segment. Both are normalised and truncated
// so two distinct locators rarely collide; a real collision is reported.
func deriveIdentity(line int, rawURL, rawFile, provider, externalID string) (string, string, error) {
	p, e := strings.TrimSpace(provider), strings.TrimSpace(externalID)
	if p != "" && e != "" {
		return normaliseProvider(p), clip(e, 512), nil
	}

	var host, last string
	if rawURL != "" {
		u, err := url.Parse(rawURL)
		if err != nil {
			return "", "", fmt.Errorf("parse locator %q: %w", rawURL, err)
		}
		host = u.Hostname()
		last = lastSegment(u.Path)
	} else {
		host = filepath.Base(filepath.Dir(rawFile))
		last = strings.TrimSuffix(filepath.Base(rawFile), filepath.Ext(rawFile))
	}
	if last == "" {
		return "", "", fmt.Errorf("cannot derive an external id from %q", firstNonEmpty(rawURL, rawFile))
	}
	if p == "" {
		p = host
	}
	if e == "" {
		e = last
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

func lastSegment(p string) string {
	p = strings.TrimSuffix(p, "/")
	p = filepath.Base(p)
	if p == "." || p == "/" {
		return ""
	}
	return p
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
