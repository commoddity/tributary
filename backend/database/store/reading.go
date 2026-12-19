package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/commoddity/tributary/backend/contract"
	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// ReadingChunk is one stored chunk plus the document fields Expand needs.
type ReadingChunk struct {
	ID                int64
	DocumentID        int64
	Ordinal           int
	Text              string
	TokenCount        int
	SectionPath       []string
	SectionIndex      *int
	StartChar         *int
	EndChar           *int
	StartMs           *int64
	EndMs             *int64
	SegmentStart      *int
	SegmentEnd        *int
	ReproducedWork    string
	ReproducedAuthors []string
	Kind              contract.Kind
	ContentKind       string
	Title             string
	Authors           []string
	PublishedAt       *time.Time
	DatePrecision     contract.DatePrecision
	CanonicalURL      string
	MediaURL          string
	SourceName        string
	SourceURL         string
	Summary           string
}

// ReadingSection is one stored section in ordinal order.
type ReadingSection struct {
	Ordinal            int
	Path               []string
	Title, Text        string
	StartChar, EndChar int
	ReproducedWork     string
	ReproducedAuthors  []string
	ParagraphStarts    []int
	HeadingStarts      []int
}

// ReadingSectionTitle is one stored section's heading without passage text.
type ReadingSectionTitle struct {
	Ordinal int
	Path    []string
	Title   string
}

// ReadingSegment is one stored transcript segment in ordinal order.
type ReadingSegment struct {
	Ordinal        int
	StartMs, EndMs int64
	Text           string
}

// ChunkText is the passage text of one chunk.
type ChunkText struct {
	ID, DocumentID    int64
	Ordinal           int
	Text              string
	ReproducedWork    string
	ReproducedAuthors []string
}

// ReadingDoc is the document metadata a deep link needs.
type ReadingDoc struct {
	Kind          contract.Kind
	Title         string
	Authors       []string
	PublishedAt   *time.Time
	DatePrecision contract.DatePrecision
	CanonicalURL  string
	MediaURL      string
	// SourceName is the publication's display name, never the provider slug.
	SourceName string
	SourceURL  string
	Summary    string
}

// GetReadingChunk loads one chunk joined to its document.
func (s *Store) GetReadingChunk(ctx context.Context, id int64) (ReadingChunk, error) {
	row, err := db.New(s.pool).GetReadingChunk(ctx, id)
	if err != nil {
		return ReadingChunk{}, fmt.Errorf("store: get reading chunk: %w", err)
	}
	return readingChunk(row), nil
}

// ListReadingSections returns a document's sections in ordinal order.
func (s *Store) ListReadingSections(ctx context.Context, documentID int64) ([]ReadingSection, error) {
	rows, err := db.New(s.pool).ListReadingSections(ctx, documentID)
	if err != nil {
		return nil, fmt.Errorf("store: list reading sections: %w", err)
	}
	out := make([]ReadingSection, len(rows))
	for i, row := range rows {
		out[i] = ReadingSection{
			Ordinal: int(row.Ordinal), Path: copyStrings(row.Path), Title: row.Title, Text: row.Text,
			StartChar: int(row.StartChar), EndChar: int(row.EndChar),
			ReproducedWork: row.ReproducedWork, ReproducedAuthors: copyStrings(row.ReproducedAuthors),
			ParagraphStarts: decodeParagraphStarts(row.ParagraphStarts),
			HeadingStarts:   decodeParagraphStarts(row.HeadingStarts),
		}
	}
	return out, nil
}

// ListReadingSectionTitles returns a document's section headings in ordinal order.
func (s *Store) ListReadingSectionTitles(ctx context.Context, documentID int64) ([]ReadingSectionTitle, error) {
	rows, err := db.New(s.pool).ListReadingSectionTitles(ctx, documentID)
	if err != nil {
		return nil, fmt.Errorf("store: list reading section titles: %w", err)
	}
	out := make([]ReadingSectionTitle, len(rows))
	for i, row := range rows {
		out[i] = ReadingSectionTitle{Ordinal: int(row.Ordinal), Path: copyStrings(row.Path), Title: row.Title}
	}
	return out, nil
}

// ListReadingSegments returns a document's segments in ordinal order.
func (s *Store) ListReadingSegments(ctx context.Context, documentID int64) ([]ReadingSegment, error) {
	rows, err := db.New(s.pool).ListReadingSegments(ctx, documentID)
	if err != nil {
		return nil, fmt.Errorf("store: list reading segments: %w", err)
	}
	out := make([]ReadingSegment, len(rows))
	for i, row := range rows {
		out[i] = ReadingSegment{Ordinal: int(row.Ordinal), StartMs: row.StartMs, EndMs: row.EndMs, Text: row.Text}
	}
	return out, nil
}

// ListChunkTexts returns passage text for the given chunk ids.
func (s *Store) ListChunkTexts(ctx context.Context, ids []int64) ([]ChunkText, error) {
	rows, err := db.New(s.pool).ListChunkTexts(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("store: list chunk texts: %w", err)
	}
	out := make([]ChunkText, len(rows))
	for i, row := range rows {
		out[i] = ChunkText{
			ID: row.ID, DocumentID: row.DocumentID, Ordinal: int(row.Ordinal), Text: row.Text,
			ReproducedWork: row.ReproducedWork, ReproducedAuthors: copyStrings(row.ReproducedAuthors),
		}
	}
	return out, nil
}

func readingChunk(row db.GetReadingChunkRow) ReadingChunk {
	return ReadingChunk{
		ID: row.ID, DocumentID: row.DocumentID, Ordinal: int(row.Ordinal), Text: row.Text,
		TokenCount: int(row.TokenCount), SectionPath: copyStrings(row.SectionPath),
		SectionIndex: int4Ptr(row.SectionIndex), StartChar: int4Ptr(row.StartChar), EndChar: int4Ptr(row.EndChar),
		StartMs: int8Ptr(row.StartMs), EndMs: int8Ptr(row.EndMs),
		SegmentStart: int4Ptr(row.SegmentStart), SegmentEnd: int4Ptr(row.SegmentEnd),
		ReproducedWork: row.ReproducedWork, ReproducedAuthors: copyStrings(row.ReproducedAuthors),
		Kind: contract.Kind(row.Kind), ContentKind: row.ContentKind, Title: row.Title,
		Authors: append([]string{}, row.Authors...), PublishedAt: timestamptzPtr(row.PublishedAt), DatePrecision: contract.DatePrecision(row.DatePrecision),
		CanonicalURL: textString(row.CanonicalUrl), MediaURL: textString(row.MediaUrl),
		SourceName: textString(row.SourceName), SourceURL: textString(row.SourceUrl),
		Summary: textString(row.Summary),
	}
}

func copyStrings(v []string) []string {
	if v == nil {
		return nil
	}
	return append([]string{}, v...)
}

func decodeParagraphStarts(raw []byte) []int {
	if len(raw) == 0 {
		return nil
	}
	var out []int
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

func encodeParagraphStarts(starts []int) []byte {
	if len(starts) == 0 {
		return nil
	}
	b, err := json.Marshal(starts)
	if err != nil {
		return nil
	}
	return b
}

func textString(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}
