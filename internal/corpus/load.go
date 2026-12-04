package corpus

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/commoddity/tributary/internal/contract"
)

// maxLineBytes bounds one manifest line so a pathological file cannot exhaust
// memory, mirroring the importer's bounded-memory constraint.
const maxLineBytes = 1 << 20

// rawItem is the manifest line as written. Unknown fields are rejected, so a
// typo cannot silently drop an override.
type rawItem struct {
	URL          string   `json:"url"`
	File         string   `json:"file"`
	Kind         string   `json:"kind"`
	Title        string   `json:"title"`
	Authors      []string `json:"authors"`
	Source       *Source  `json:"source"`
	Revision     string   `json:"revision"`
	PublishedAt  string   `json:"published_at"`
	UpdatedAt    string   `json:"updated_at"`
	Language     string   `json:"language"`
	Summary      string   `json:"summary"`
	Topics       []Topic  `json:"topics"`
	Translator   string   `json:"translator"`
	Edition      string   `json:"edition"`
	CanonicalURL string   `json:"canonical_url"`
	MediaURL     string   `json:"media_url"`
	DurationS    *int     `json:"duration_s"`
	Provider     string   `json:"provider"`
	ExternalID   string   `json:"external_id"`
	Deleted      bool     `json:"deleted"`
}

var allowedFields = map[string]bool{
	"url": true, "file": true, "kind": true, "title": true, "authors": true,
	"source": true, "revision": true, "published_at": true, "updated_at": true, "language": true,
	"summary": true, "topics": true, "translator": true, "edition": true,
	"canonical_url": true, "provider": true, "external_id": true, "deleted": true,
	// media_url and duration_s appear on an exported podcast episode. Importing
	// one is refused earlier as a transcription task, but the keys must still
	// parse: the error an operator sees should be the transcription one, never
	// "unknown field".
	"media_url": true, "duration_s": true,
}

// LoadManifestFile loads a manifest from disk. Errors are reported against the
// file, not against the reader.
func LoadManifestFile(path string) ([]Item, ItemErrors, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("corpus: open manifest: %w", err)
	}
	defer func() { _ = f.Close() }()
	return LoadManifest(f, filepath.Dir(path))
}

// LoadManifest reads JSONL from r and resolves every line. dir is the manifest's
// directory; a file locator resolves against it and may not escape it.
//
// A rejected line becomes an ItemError and never stops the file. The returned
// error is non-nil only when the file cannot be read at all.
func LoadManifest(r io.Reader, dir string) ([]Item, ItemErrors, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("corpus: resolve manifest directory: %w", err)
	}

	var (
		items []Item
		errs  ItemErrors
		seen  = map[string]int{}
	)

	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), maxLineBytes)
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}

		item, ierr := parseItem(line, text, absDir)
		if ierr != nil {
			errs = append(errs, *ierr)
			continue
		}

		key := item.Provider + "\x00" + item.ExternalID
		if prev, dup := seen[key]; dup {
			errs = append(errs, ItemError{
				Line:    line,
				Locator: locatorOf(item),
				Message: fmt.Sprintf("duplicate provider %q and external_id %q, already used on line %d", item.Provider, item.ExternalID, prev),
			})
			continue
		}
		seen[key] = line

		items = append(items, *item)
	}
	if err := sc.Err(); err != nil {
		return nil, nil, fmt.Errorf("corpus: read manifest: %w", err)
	}

	sortItems(items)
	return items, errs, nil
}

func locatorOf(it *Item) string {
	if it.Locator == LocatorFile {
		return it.File
	}
	return it.URL
}

// parseItem resolves one non-blank, non-comment line.
func parseItem(line int, text, absDir string) (*Item, *ItemError) {
	fail := func(format string, args ...any) *ItemError {
		return &ItemError{Line: line, Locator: guessLocator(text), Message: fmt.Sprintf(format, args...)}
	}

	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "{") {
		return nil, fail("line is not a JSON object")
	}
	if err := rejectUnknownFields(text); err != nil {
		return nil, fail("%s", err)
	}

	var raw rawItem
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return nil, fail("malformed JSON: %v", err)
	}

	// A tombstone names what to delete, not a document, so it is resolved
	// before kind: a deletion has no kind.
	if raw.Deleted {
		return parseTombstone(line, raw, fail)
	}

	kind, err := resolveKind(raw.Kind)
	if err != nil {
		return nil, fail("%s", err)
	}

	// Title is required and is never derived. Falling back to an id or a URL
	// would import a document whose only human-readable name is a slug, which
	// reads as a bug long after the import.
	hasURL, hasFile := raw.URL != "", raw.File != ""
	if hasURL == hasFile {
		return nil, fail("exactly one of url or file is required, got %d", boolCount(hasURL, hasFile))
	}

	if raw.Translator != "" || raw.Edition != "" {
		if kind != contract.KindBook {
			return nil, fail("translator and edition are only valid on kind %q, got %q", contract.KindBook, kind)
		}
	}

	title := strings.TrimSpace(raw.Title)
	if title == "" {
		return nil, fail("title is required")
	}

	item := &Item{
		Line:        line,
		Kind:        kind,
		Title:       title,
		Authors:     trimAll(raw.Authors),
		Revision:    strings.TrimSpace(raw.Revision),
		PublishedAt: strings.TrimSpace(raw.PublishedAt),
		UpdatedAt:   strings.TrimSpace(raw.UpdatedAt),
		Language:    strings.TrimSpace(raw.Language),
		Summary:     strings.TrimSpace(raw.Summary),
		Topics:      raw.Topics,
		Translator:  strings.TrimSpace(raw.Translator),
		Edition:     strings.TrimSpace(raw.Edition),
		MediaURL:    strings.TrimSpace(raw.MediaURL),
		DurationS:   raw.DurationS,
	}
	if raw.Source != nil {
		item.Source = *raw.Source
		item.Source.Name = strings.TrimSpace(item.Source.Name)
		item.Source.ID = strings.TrimSpace(item.Source.ID)
		item.Source.URL = strings.TrimSpace(item.Source.URL)
	}

	switch {
	case hasURL:
		item.Locator = LocatorURL
		item.URL = strings.TrimSpace(raw.URL)
		if !contract.ValidURL(item.URL) {
			return nil, fail("invalid url %q", item.URL)
		}
	case hasFile:
		item.Locator = LocatorFile
		rel := strings.TrimSpace(raw.File)
		if filepath.IsAbs(rel) {
			return nil, fail("file locator must be relative to the manifest, got an absolute path")
		}
		resolved := filepath.Join(absDir, filepath.Clean(rel))
		if !within(absDir, resolved) {
			return nil, fail("file locator escapes the manifest directory")
		}
		item.File = resolved
	}

	canonical, err := canonicalFor(line, kind, strings.TrimSpace(raw.CanonicalURL), hasFile)
	if err != nil {
		return nil, fail("%s", err)
	}
	if canonical == "" && hasURL && kind != contract.KindOther {
		canonical = item.URL
	}
	item.Canonical = canonical

	// media_url is where the audio or video file actually lives. Only a spoken
	// kind has one, and a malformed value is rejected rather than carried into
	// a contract document the server would refuse.
	if item.MediaURL != "" {
		if !KindNeedsTranscription(item.Kind) {
			return nil, fail("media_url is only valid on a spoken kind, got %q", item.Kind)
		}
		if !contract.ValidURL(item.MediaURL) {
			return nil, fail("invalid media_url %q", item.MediaURL)
		}
	}

	provider, externalID, err := itemIdentity(item.URL, item.File, raw.Provider, raw.ExternalID)
	if err != nil {
		return nil, fail("%s", err)
	}
	item.Provider, item.ExternalID = provider, externalID

	// source.name is the publisher: the site or institute for an article, the
	// press for a book, the show for a podcast episode, the channel for a
	// video. One field covers all four, and it is never invented, because a
	// document whose publisher is its own hostname is worse than a rejection.
	// Checked last so a more specific locator or identity error is reported
	// first, rather than every line failing on the same generic rule.
	if item.Source.Name == "" {
		return nil, fail("source.name is required: name the publisher, show or channel")
	}

	return item, nil
}

// parseTombstone resolves a deletion marker. A tombstone names what to delete
// and carries no locator or metadata: a URL beside deleted:true would be
// ambiguous, so it is rejected rather than guessed at.
func parseTombstone(line int, raw rawItem, fail func(string, ...any) *ItemError) (*Item, *ItemError) {
	if raw.URL != "" || raw.File != "" {
		return nil, fail("a tombstone must not carry a url or file")
	}
	if raw.CanonicalURL != "" {
		return nil, fail("a tombstone must not carry a canonical_url")
	}
	externalID := strings.TrimSpace(raw.ExternalID)
	if externalID == "" {
		return nil, fail("a tombstone requires external_id")
	}
	provider := normaliseProvider(strings.TrimSpace(raw.Provider))
	if provider == "" {
		return nil, fail("a tombstone requires provider")
	}
	return &Item{
		Line:       line,
		Deleted:    true,
		Provider:   provider,
		ExternalID: clip(externalID, 512),
	}, nil
}

// resolveKind requires an explicit kind. There is no default: the author states
// intent and nothing infers it from an extension or a URL.
func resolveKind(raw string) (contract.Kind, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("kind is required")
	}
	for _, k := range []contract.Kind{
		contract.KindArticle, contract.KindBook, contract.KindPodcastEpisode,
		contract.KindVideo, contract.KindReport, contract.KindDocumentary,
		contract.KindOther,
	} {
		if string(k) == s {
			return k, nil
		}
	}
	return "", fmt.Errorf("unknown kind %q", s)
}

// rejectUnknownFields fails on any key outside the manifest field table, so a
// misspelled override is reported rather than ignored.
func rejectUnknownFields(text string) error {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &obj); err != nil {
		// Shape errors are reported by the typed decode that follows.
		return nil
	}
	var unknown []string
	for k := range obj {
		if !allowedFields[k] {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		sortStrings(unknown)
		return fmt.Errorf("unknown field %q", unknown[0])
	}
	return nil
}

func within(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

func boolCount(vs ...bool) int {
	n := 0
	for _, v := range vs {
		if v {
			n++
		}
	}
	return n
}

func trimAll(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = strings.TrimSpace(s)
	}
	return out
}

func sortStrings(v []string) {
	for i := 1; i < len(v); i++ {
		for j := i; j > 0 && v[j] < v[j-1]; j-- {
			v[j], v[j-1] = v[j-1], v[j]
		}
	}
}

// guessLocator extracts a best-effort locator from a line for the error
// message, so an operator can find the item even when parsing failed.
func guessLocator(text string) string {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &obj); err != nil {
		if len(text) > 60 {
			return text[:60] + "…"
		}
		return text
	}
	for _, key := range []string{"url", "file"} {
		if v, ok := obj[key]; ok {
			var s string
			if json.Unmarshal(v, &s) == nil && s != "" {
				return s
			}
		}
	}
	return ""
}
