package chunk

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/contract"
)

// Version is the chunker version stored with every chunk and hashed into its
// content hash. Any change to chunk boundaries or headers bumps it.
const Version = "v1"

// Config bounds chunk size.
type Config struct {
	MaxTokens int
	Window    time.Duration
}

// Chunk is one ordered piece of a document. Header is used only for
// embedding and keyword search.
type Chunk struct {
	Ordinal           int
	Header            string
	Text              string
	SearchText        string
	TokenCount        int
	ContentHash       string
	ChunkerVersion    string
	SectionPath       []string
	SectionIndex      *int
	StartChar         *int
	EndChar           *int
	StartMs           *int64
	EndMs             *int64
	SegmentStart      *int
	SegmentEnd        *int
	Words             []contract.Word
	ReproducedWork    string
	ReproducedAuthors []string
}

// Split turns a normalized document into ordered chunks. It does not validate
// or normalize; callers do both first.
func Split(doc contract.Document, cfg Config) ([]Chunk, error) {
	if cfg.MaxTokens < 300 || cfg.MaxTokens > 500 {
		return nil, errors.New("chunk: invalid max tokens")
	}
	if cfg.Window < 60*time.Second || cfg.Window > 120*time.Second {
		return nil, errors.New("chunk: invalid window")
	}
	if doc.Sections != nil && doc.Segments != nil {
		return nil, errors.New("chunk: document has both sections and segments")
	}
	if doc.Segments != nil {
		return splitSegments(doc, cfg.Window)
	}
	return splitSections(doc, cfg.MaxTokens)
}

// header joins the document fields and tail with " | ". Empty fields stay.
func header(doc contract.Document, tail string) string {
	return strings.Join([]string{
		string(doc.Kind),
		doc.Title,
		strings.Join(doc.Authors, ", "),
		doc.Source.Name,
		dateLabel(doc),
		tail,
	}, " | ")
}

func dateLabel(doc contract.Document) string {
	if doc.PublishedAt == nil {
		return ""
	}
	switch doc.DatePrecision {
	case contract.PrecisionYear:
		return doc.PublishedAt.UTC().Format("2006")
	case contract.PrecisionMonth:
		return doc.PublishedAt.UTC().Format("2006-01")
	default:
		return doc.PublishedAt.UTC().Format("2006-01-02")
	}
}

// finish sets the ordinal, text, header and the fields derived from them.
func finish(c *Chunk, ordinal int, hdr, text string) error {
	n, err := countErr(text)
	if err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(Version + "\n" + hdr + "\n" + text))
	c.Ordinal = ordinal
	c.Header = hdr
	c.Text = text
	c.SearchText = hdr + "\n" + text
	c.TokenCount = n
	c.ContentHash = hex.EncodeToString(sum[:])
	c.ChunkerVersion = Version
	return nil
}

func countErr(text string) (int, error) {
	n, err := Count(text)
	if err != nil {
		return 0, fmt.Errorf("chunk: count tokens: %w", err)
	}
	return n, nil
}
