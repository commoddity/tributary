package search

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/reading"
	"github.com/commoddity/tributary/internal/store"
)

// ErrNotConfigured means search has no embedder.
var ErrNotConfigured = errors.New("search: not configured")

// ErrDocumentNotFound means the document id is not stored.
var ErrDocumentNotFound = errors.New("search: document not found")

// ErrSectionNotFound means the section path is not on the document.
var ErrSectionNotFound = errors.New("search: section not found")

// FetchRequest asks for one page of a document.
type FetchRequest struct {
	DocumentID int64
	Section    []string
	Offset     int
	MaxChars   int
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

// FetchResult is one untrimmed page. Text is empty when MaxChars is 0.
type FetchResult struct {
	Document   DocumentInfo
	Section    []string
	Offset     int
	Text       string
	NextOffset *int
	DeepLink   string
	SourceLink string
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
	body, section, err := s.pageSource(ctx, req, meta.ContentKind)
	if err != nil {
		return FetchResult{}, err
	}
	text, next := PageText(body, req.Offset, req.MaxChars)
	links := reading.Link(reading.LinkInput{
		Kind: info.Kind, Title: info.Title, CanonicalURL: info.CanonicalURL, MediaURL: info.MediaURL,
		DocumentID: info.ID, SectionPath: section, Passage: text,
		DenyHosts: s.options.DenyHosts, OmitReaderLink: s.options.OmitReaderLink,
	})
	return FetchResult{
		Document: info, Section: section, Offset: req.Offset, Text: text, NextOffset: next,
		DeepLink: links.DeepLink, SourceLink: links.SourceLink,
	}, nil
}

func (s *Service) pageSource(ctx context.Context, req FetchRequest, contentKind string) (string, []string, error) {
	if contentKind == "segments" {
		if req.Section != nil {
			return "", nil, &Error{Code: CodeInvalidSection}
		}
		segments, err := s.store.ListReadingSegments(ctx, req.DocumentID)
		if err != nil {
			return "", nil, err
		}
		parts := make([]string, len(segments))
		for i, seg := range segments {
			parts[i] = seg.Text
		}
		return strings.Join(parts, "\n\n"), nil, nil
	}
	sections, err := s.store.ListReadingSections(ctx, req.DocumentID)
	if err != nil {
		return "", nil, err
	}
	if req.Section == nil {
		parts := make([]string, len(sections))
		for i, sec := range sections {
			parts[i] = sec.Text
		}
		return strings.Join(parts, "\n\n"), nil, nil
	}
	for _, sec := range sections {
		if equalPath(sec.Path, req.Section) {
			return sec.Text, append([]string{}, sec.Path...), nil
		}
	}
	return "", nil, ErrSectionNotFound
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
