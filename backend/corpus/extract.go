package corpus

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/commoddity/tributary/backend/contract"
)

// Section is one block of a document body. The contract's Section is the same
// shape; this alias keeps adapter code readable.
type Section = contract.Section

// Segment is one timed span. Adapters that cannot produce timings never fill it.
type Segment = contract.Segment

// Body is an extracted document body: ordered sections or timed segments,
// never both, matching the contract's content rule.
type Body struct {
	Sections []Section
	Segments []Segment
	// Meta carries what the artifact itself states, such as the EPUB OPF
	// dc:date. Empty fields mean the artifact stated nothing.
	Meta ArtifactMeta
	// Warnings reports recoverable defects such as an unresolved TOC fragment.
	Warnings []string
}

// ArtifactMeta is metadata read directly from the source file rather than the
// manifest. PublishedAt is the raw stated string, kept as written so its
// precision survives.
type ArtifactMeta struct {
	PublishedAt string
	Shape       Shape
}

// Shape names a book's extraction shape when the spine declares no chapters.
type Shape string

// Extraction shapes.
const (
	ShapeChapters    Shape = "chapters"
	ShapePagePerFile Shape = "page-per-file"
)

// itemMediaIsBookFile reports whether a book item's locator names an EPUB or
// PDF, which is what makes the redirect-following download safe to use.
func itemMediaIsBookFile(item Item) bool {
	ext := strings.ToLower(filepath.Ext(pathOf(item)))
	return ext == ".epub" || ext == ".pdf"
}

// Text returns the whole body as plain text, sections first then segments. It
// is for search-side checks and tests, never for logging.
func (b Body) Text() string {
	var sb strings.Builder
	for _, s := range b.Sections {
		sb.WriteString(s.Text)
		sb.WriteByte('\n')
	}
	for _, s := range b.Segments {
		sb.WriteString(s.Text)
		sb.WriteByte('\n')
	}
	return sb.String()
}

// IsEmpty reports whether the body has no content at all. A scanned PDF
// produces an empty body rather than an error at this layer; the caller decides
// whether that is a failure.
func (b Body) IsEmpty() bool {
	if len(b.Sections) > 0 {
		for _, s := range b.Sections {
			if strings.TrimSpace(s.Text) != "" {
				return false
			}
		}
	}
	for _, s := range b.Segments {
		if strings.TrimSpace(s.Text) != "" {
			return false
		}
	}
	return true
}

// ScannedPDFError reports a PDF with no text layer. It is distinct from a parse
// failure: the file is readable, it simply carries no text to extract.
type ScannedPDFError struct {
	Item string
}

func (e *ScannedPDFError) Error() string {
	return fmt.Sprintf("pdf has no text layer (scanned or outlined text): %s", e.Item)
}

// Options carries what an adapter may need that is not on the item.
type Options struct {
	// Fetch is the guarded fetcher. Nil means a file-only run: a url locator
	// is an error rather than an implicit network call.
	Fetch *Fetcher
	// MaxBytes bounds an extracted body.
	MaxBytes int64
	// HTMLStrategies overrides the ladder for HTML pages. Nil uses
	// DefaultHTMLStrategies; a test supplies one rung to isolate a strategy.
	HTMLStrategies []HTMLStrategy
	// Gate judges a candidate body. Zero value uses DefaultBodyGate.
	Gate BodyGate
}

const defaultMaxBytes = 64 << 20

func (o Options) maxBytes() int64 {
	if o.MaxBytes > 0 {
		return o.MaxBytes
	}
	return defaultMaxBytes
}

// Extract turns a resolved item into a document body, choosing an adapter by
// locator kind and content, never by host name.
func Extract(ctx context.Context, item Item, opts Options) (Body, error) {
	ref := item.File
	if item.Locator == LocatorURL {
		if opts.Fetch == nil {
			return Body{}, fmt.Errorf("fetch a url item (%s) without a fetcher", item.URL)
		}
		ref = item.URL
	}

	switch adapterFor(item) {
	case adapterHTML:
		return extractHTML(ctx, item, ref, opts)
	case adapterEPUB:
		return extractEPUB(ctx, item, ref, opts)
	case adapterPDF:
		return extractPDF(ctx, item, ref, opts)
	case adapterText:
		return extractText(ctx, item, ref, opts)
	default:
		if !KindSupported(item.Kind) {
			return Body{}, fmt.Errorf("%w (%s)", UnsupportedKindError(item.Kind), itemRef(item))
		}
		return Body{}, fmt.Errorf("no extractor for kind %q at %s", item.Kind, display(ref))
	}
}

type adapter int

const (
	adapterNone adapter = iota
	adapterHTML
	adapterEPUB
	adapterPDF
	adapterText
)

func adapterFor(item Item) adapter {
	switch item.Kind {
	case contract.KindBook:
		switch strings.ToLower(filepath.Ext(pathOf(item))) {
		case ".epub":
			return adapterEPUB
		case ".pdf":
			return adapterPDF
		}
		return adapterNone
	case contract.KindOther:
		return adapterText
	case contract.KindArticle:
		if strings.EqualFold(filepath.Ext(pathOf(item)), ".pdf") {
			return adapterPDF
		}
		return adapterHTML
	}
	return adapterNone
}

func pathOf(item Item) string {
	if item.Locator == LocatorFile {
		return item.File
	}
	return item.URL
}

func display(ref string) string {
	if ref == "" {
		return "(no locator)"
	}
	return filepath.Base(ref)
}
