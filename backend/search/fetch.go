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

// FetchRequest asks for one page of a document.
type FetchRequest struct {
	DocumentID     int64
	Section        []string
	SectionOrdinal *int
	Offset         int
	MaxChars       int
}

// FetchResult is one untrimmed page. Text is empty when MaxChars is 0.
type FetchResult struct {
	Document        DocumentInfo
	Section         []string
	Offset          int
	Text            string
	NextOffset      *int
	DeepLink        string
	SourceLink      string
	ParagraphStarts []int
	HeadingStarts   []int
}

// DocumentSection is one heading in a document's contents list.
type DocumentSection struct {
	Ordinal int
	Path    []string
	Title   string
}

// DocumentInfo is document metadata without passage text.
type DocumentInfo struct {
	ID            int64
	Title         string
	Kind          contract.Kind
	Authors       []string
	Source        contract.Source
	PublishedAt   *time.Time
	DatePrecision contract.DatePrecision
	Language      string
	CanonicalURL  string
	MediaURL      string
	Topics        []contract.Topic
	Sections      []DocumentSection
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
		titles, err := s.store.ListReadingSectionTitles(ctx, req.DocumentID)
		if err != nil {
			return FetchResult{}, err
		}
		info.Sections = documentSections(titles)
		return FetchResult{Document: info, Offset: req.Offset}, nil
	}
	body, section, base, secStarts, secHeadingStarts, err := s.pageSource(ctx, req, meta.ContentKind)
	if err != nil {
		return FetchResult{}, err
	}
	offset := req.Offset - base
	if offset < 0 {
		offset = 0
	}
	text, next := PageText(body, offset, req.MaxChars)
	pageStarts := pageParagraphStarts(secStarts, offset, len([]rune(text)))
	pageHeadings := pageHeadingStarts(secHeadingStarts, offset, len([]rune(text)))
	pageHeadings = filterHeadingStarts(pageStarts, pageHeadings)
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
		DeepLink: links.DeepLink, SourceLink: links.SourceLink, ParagraphStarts: pageStarts,
		HeadingStarts: pageHeadings,
	}, nil
}

func filterHeadingStarts(starts, headings []int) []int {
	if len(starts) == 0 || len(headings) == 0 {
		return nil
	}
	in := make(map[int]bool, len(starts))
	for _, n := range starts {
		in[n] = true
	}
	var out []int
	for _, n := range headings {
		if in[n] {
			out = append(out, n)
		}
	}
	return out
}

func (s *Service) pageSource(ctx context.Context, req FetchRequest, contentKind string) (string, []string, int, []int, []int, error) {
	if contentKind == "segments" {
		if req.Section != nil {
			return "", nil, 0, nil, nil, &Error{Code: CodeInvalidSection}
		}
		segments, err := s.store.ListReadingSegments(ctx, req.DocumentID)
		if err != nil {
			return "", nil, 0, nil, nil, err
		}
		parts := make([]string, len(segments))
		for i, seg := range segments {
			parts[i] = seg.Text
		}
		return strings.Join(parts, "\n\n"), nil, 0, nil, nil, nil
	}
	sections, err := s.store.ListReadingSections(ctx, req.DocumentID)
	if err != nil {
		return "", nil, 0, nil, nil, err
	}
	if req.Section == nil && req.SectionOrdinal == nil {
		parts := make([]string, len(sections))
		var starts, headings []int
		cursor := 0
		for i, sec := range sections {
			parts[i] = sec.Text
			if i > 0 {
				cursor += 2
			}
			for _, start := range sec.ParagraphStarts {
				starts = append(starts, cursor+start)
			}
			for _, h := range sec.HeadingStarts {
				headings = append(headings, cursor+h)
			}
			cursor += len([]rune(sec.Text))
		}
		return strings.Join(parts, "\n\n"), nil, 0, starts, headings, nil
	}
	for _, sec := range sections {
		if req.SectionOrdinal != nil {
			if sec.Ordinal == *req.SectionOrdinal {
				return sec.Text, append([]string{}, sec.Path...), sec.StartChar, append([]int(nil), sec.ParagraphStarts...), append([]int(nil), sec.HeadingStarts...), nil
			}
			continue
		}
		if equalPath(sec.Path, req.Section) {
			return sec.Text, append([]string{}, sec.Path...), sec.StartChar, append([]int(nil), sec.ParagraphStarts...), append([]int(nil), sec.HeadingStarts...), nil
		}
	}
	return "", nil, 0, nil, nil, ErrSectionNotFound
}

func pageHeadingStarts(starts []int, offset, pageLen int) []int {
	var out []int
	for _, start := range starts {
		if start >= offset && start < offset+pageLen {
			out = append(out, start-offset)
		}
	}
	return out
}

func pageParagraphStarts(starts []int, offset, pageLen int) []int {
	var out []int
	for _, start := range starts {
		if start >= offset && start < offset+pageLen {
			out = append(out, start-offset)
		}
	}
	if len(out) == 0 || out[0] != 0 {
		out = append([]int{0}, out...)
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

func documentSections(titles []store.ReadingSectionTitle) []DocumentSection {
	out := make([]DocumentSection, len(titles))
	for i, t := range titles {
		out[i] = DocumentSection{Ordinal: t.Ordinal, Path: append([]string{}, t.Path...), Title: t.Title}
	}
	return out
}

func documentInfo(id int64, meta store.DocumentMeta) DocumentInfo {
	return DocumentInfo{
		ID: id, Title: meta.Title, Kind: meta.Kind,
		Authors: append([]string{}, meta.Authors...), Source: meta.Source, PublishedAt: meta.PublishedAt,
		DatePrecision: meta.DatePrecision,
		Language:      textField(meta.Language), CanonicalURL: textField(meta.CanonicalURL), MediaURL: textField(meta.MediaURL),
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
