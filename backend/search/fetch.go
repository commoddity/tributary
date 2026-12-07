package search

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/reading"
)

// ErrNotConfigured means search has no embedder.
var ErrNotConfigured = errors.New("search: not configured")

// ErrDocumentNotFound means the document id is not stored.
var ErrDocumentNotFound = errors.New("search: document not found")

// ErrSectionNotFound means the section path is not on the document.
var ErrSectionNotFound = errors.New("search: section not found")

// FetchRequest asks for one page of a document.
//
// Offset is always a document-absolute character position, never a position
// within Section. Callers get it from a locator, which carries document
// coordinates, and they pass both fields together whenever they are narrowing to
// a section around a known point. Treating it as section-relative made the two
// incompatible: a caller sending section + offset was indexing a 97,000-character
// section with a 139,000-character document offset, so the page came back empty
// and the reader showed no passage at all.
type FetchRequest struct {
	DocumentID int64
	Section    []string
	Offset     int
	MaxChars   int
}

// FetchResult is one untrimmed page. Text is empty when MaxChars is 0.
//
// Offset echoes the document-absolute position the page actually started at,
// so a caller paging with NextOffset never has to know whether the server had to
// rebase it.
type FetchResult struct {
	Document   DocumentInfo
	Section    []string
	Offset     int
	Text       string
	NextOffset *int
	DeepLink   string
	SourceLink string
}

// DocumentInfo is document metadata without passage text.
type DocumentInfo struct {
	ID           int64
	Title        string
	Kind         contract.Kind
	Authors      []string
	Source       contract.Source
	PublishedAt  time.Time
	Language     string
	CanonicalURL string
	MediaURL     string
	Topics       []contract.Topic
}

// Fetch loads document metadata and, when MaxChars is positive, one untrimmed page.
func (s *Service) Fetch(ctx context.Context, req FetchRequest) (FetchResult, error) {
	meta, err := s.store.GetDocumentMeta(ctx, req.DocumentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FetchResult{}, ErrDocumentNotFound
		}
		return FetchResult{}, err
	}
	info := documentInfo(req.DocumentID, meta)
	if req.MaxChars == 0 {
		return FetchResult{Document: info, Offset: req.Offset}, nil
	}
	body, section, base, err := s.pageSource(ctx, req, meta.ContentKind)
	if err != nil {
		return FetchResult{}, err
	}
	// A section page starts at the section's own first character, but Offset is
	// document-absolute. Rebasing here is what keeps the two coordinates
	// compatible; without it a locator offset lands past the end of a section
	// that begins part-way through the document.
	offset := req.Offset - base
	if offset < 0 {
		offset = 0
	}
	text, next := PageText(body, offset, req.MaxChars)
	links := reading.Link(reading.LinkInput{
		Kind: info.Kind, Title: info.Title, CanonicalURL: info.CanonicalURL, MediaURL: info.MediaURL,
		DocumentID: info.ID, SectionPath: section, Passage: text,
		DenyHosts: s.options.DenyHosts, OmitReaderLink: s.options.OmitReaderLink,
	})
	if next != nil {
		rebased := *next + base
		next = &rebased
	}
	return FetchResult{
		Document: info, Section: section, Offset: offset + base, Text: text, NextOffset: next,
		DeepLink: links.DeepLink, SourceLink: links.SourceLink,
	}, nil
}

// pageSource returns the text to page over, the section path it belongs to, and
// the document-absolute character position that text starts at.
//
// Only a single-section page has a non-zero base. A whole-document read starts at
// zero by definition, and a transcript's segments are paged by their joined text
// rather than by document offsets.
func (s *Service) pageSource(ctx context.Context, req FetchRequest, contentKind string) (string, []string, int, error) {
	if contentKind == "segments" {
		if req.Section != nil {
			return "", nil, 0, &Error{Code: CodeInvalidSection}
		}
		segments, err := s.store.ListReadingSegments(ctx, req.DocumentID)
		if err != nil {
			return "", nil, 0, err
		}
		parts := make([]string, len(segments))
		for i, seg := range segments {
			parts[i] = seg.Text
		}
		return strings.Join(parts, "\n\n"), nil, 0, nil
	}
	sections, err := s.store.ListReadingSections(ctx, req.DocumentID)
	if err != nil {
		return "", nil, 0, err
	}
	if req.Section == nil {
		parts := make([]string, len(sections))
		for i, sec := range sections {
			parts[i] = sec.Text
		}
		return strings.Join(parts, "\n\n"), nil, 0, nil
	}
	for _, sec := range sections {
		if equalPath(sec.Path, req.Section) {
			return sec.Text, append([]string{}, sec.Path...), sec.StartChar, nil
		}
	}
	return "", nil, 0, ErrSectionNotFound
}

func documentInfo(id int64, meta store.DocumentMeta) DocumentInfo {
	return DocumentInfo{
		ID: id, Title: meta.Title, Kind: meta.Kind,
		Authors: append([]string{}, meta.Authors...), Source: meta.Source, PublishedAt: meta.PublishedAt,
		Language: textField(meta.Language), CanonicalURL: textField(meta.CanonicalURL), MediaURL: textField(meta.MediaURL),
		Topics: append([]contract.Topic{}, meta.Topics...),
	}
}

func textField(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func equalPath(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
