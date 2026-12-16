package mcp

import (
	"context"
	"errors"
	"strconv"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

const (
	defaultMaxChars = 4000
	maxMaxChars     = 20_000
)

type searchIn struct {
	Query           string   `json:"query" jsonschema:"natural-language query"`
	Limit           *int     `json:"limit,omitempty" jsonschema:"maximum hits, from 1 to the configured keep"`
	Kinds           []string `json:"kinds,omitempty"`
	Topics          []string `json:"topics,omitempty"`
	Sources         []string `json:"sources,omitempty"`
	DocumentIDs     []int64  `json:"document_ids,omitempty"`
	Language        string   `json:"language,omitempty"`
	Provider        string   `json:"provider,omitempty"`
	PublishedAfter  string   `json:"published_after,omitempty" jsonschema:"RFC3339 timestamp"`
	PublishedBefore string   `json:"published_before,omitempty" jsonschema:"RFC3339 timestamp"`
}

type searchOut struct {
	Results  []searchHit `json:"results"`
	Warnings []string    `json:"warnings"`
}

type searchHit struct {
	ID      string          `json:"id"`
	ChunkID int64           `json:"chunk_id"`
	Title   string          `json:"title"`
	URL     string          `json:"url"`
	Snippet string          `json:"snippet"`
	Locator reading.Locator `json:"locator"`
	Score   float64         `json:"score"`
	Kind    string          `json:"kind"`
	Source  string          `json:"source"`
	Date    string          `json:"date,omitempty"`
}

type fetchIn struct {
	ID       string `json:"id"`
	Offset   *int   `json:"offset,omitempty"`
	MaxChars *int   `json:"max_chars,omitempty"`
}

type fetchOut struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Text       string    `json:"text"`
	URL        string    `json:"url"`
	Metadata   fetchMeta `json:"metadata"`
	NextOffset *int      `json:"next_offset,omitempty"`
}

type fetchMeta struct {
	Kind         string       `json:"kind"`
	Authors      []string     `json:"authors"`
	Source       fetchSource  `json:"source"`
	PublishedAt  string       `json:"published_at,omitempty"`
	Language     string       `json:"language"`
	CanonicalURL string       `json:"canonical_url"`
	MediaURL     string       `json:"media_url"`
	Topics       []fetchTopic `json:"topics"`
	Offset       int          `json:"offset"`
	Truncated    bool         `json:"truncated"`
}

type fetchSource struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type fetchTopic struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

type expandIn struct {
	ChunkID int64 `json:"chunk_id"`
}

type expandOut struct {
	ChunkID   int64           `json:"chunk_id"`
	Title     string          `json:"title"`
	Kind      string          `json:"kind"`
	Text      string          `json:"text"`
	Locator   reading.Locator `json:"locator"`
	DeepLink  string          `json:"deep_link"`
	Truncated bool            `json:"truncated"`
}

type facetsIn struct{}

type facetsOut struct {
	Topics  []topicCount  `json:"topics"`
	Sources []sourceCount `json:"sources"`
	Kinds   []kindCount   `json:"kinds"`
	Dates   []monthCount  `json:"dates"`
	Counts  countsOut     `json:"counts"`
}

type topicCount struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Count    int64  `json:"count"`
}

type sourceCount struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type kindCount struct {
	Kind  string `json:"kind"`
	Count int64  `json:"count"`
}

type monthCount struct {
	Month string `json:"month"`
	Count int64  `json:"count"`
}

type countsOut struct {
	Documents int64 `json:"documents"`
}

func (s *svc) search(ctx context.Context, _ *sdkmcp.CallToolRequest, in searchIn) (*sdkmcp.CallToolResult, searchOut, error) {
	after, err := parseDate(in.PublishedAfter)
	if err != nil {
		return nil, searchOut{}, s.toolErr("search", "invalid_dates", "dates are invalid")
	}
	before, err := parseDate(in.PublishedBefore)
	if err != nil {
		return nil, searchOut{}, s.toolErr("search", "invalid_dates", "dates are invalid")
	}
	limit := 0
	if in.Limit != nil {
		if *in.Limit < 1 || *in.Limit > s.keep {
			return nil, searchOut{}, s.toolErr("search", "invalid_limit", "limit is out of range")
		}
		limit = *in.Limit
	}
	if s.ret == nil {
		return nil, searchOut{}, s.toolErr("search", "not_configured", "search is not configured")
	}
	resp, err := s.ret.Search(ctx, search.SearchRequest{
		Query: in.Query, Limit: limit, Kinds: in.Kinds, Topics: in.Topics, Sources: in.Sources,
		DocumentIDs: in.DocumentIDs, Language: in.Language, Provider: in.Provider,
		PublishedAfter: after, PublishedBefore: before,
	})
	if err != nil {
		return nil, searchOut{}, s.mapErr("search", err)
	}
	results := make([]searchHit, 0, len(resp.Hits))
	for _, hit := range resp.Hits {
		if len(hit.ChunkIDs) == 0 {
			return nil, searchOut{}, s.toolErr("search", "empty_chunk_ids", "internal error")
		}
		shown, err := policy.Present(s.pol, policy.Passage{
			Text: hit.Passage, CanonicalURL: hit.CanonicalURL, DeepLink: hit.DeepLink,
		})
		if err != nil {
			return nil, searchOut{}, s.mapErr("search", err)
		}
		item := searchHit{
			ID: strconv.FormatInt(hit.DocumentID, 10), ChunkID: hit.ChunkIDs[0], Title: hit.Title,
			URL: shown.DeepLink(), Snippet: shown.Body(), Locator: locatorOf(hit.Locator),
			Score: hit.Score, Kind: string(hit.Kind), Source: hit.Source,
		}
		if hit.PublishedAt != nil && !hit.PublishedAt.IsZero() {
			item.Date = hit.PublishedAt.UTC().Format(time.RFC3339)
		}
		results = append(results, item)
	}
	warnings := resp.Warnings
	if warnings == nil {
		warnings = []string{}
	}
	return nil, searchOut{Results: results, Warnings: warnings}, nil
}

func (s *svc) fetch(ctx context.Context, _ *sdkmcp.CallToolRequest, in fetchIn) (*sdkmcp.CallToolResult, fetchOut, error) {
	id, err := documentID(in.ID)
	if err != nil {
		return nil, fetchOut{}, s.toolErr("fetch", "invalid_document_id", "document id is invalid")
	}
	offset := 0
	if in.Offset != nil {
		if *in.Offset < 0 {
			return nil, fetchOut{}, s.toolErr("fetch", "invalid_offset", "offset is invalid")
		}
		offset = *in.Offset
	}
	maxChars := defaultMaxChars
	if in.MaxChars != nil {
		if *in.MaxChars < 1 || *in.MaxChars > maxMaxChars {
			return nil, fetchOut{}, s.toolErr("fetch", "invalid_max_chars", "max_chars is out of range")
		}
		maxChars = *in.MaxChars
	}
	if s.ret == nil {
		return nil, fetchOut{}, s.toolErr("fetch", "not_configured", "search is not configured")
	}
	got, err := s.ret.Fetch(ctx, search.FetchRequest{DocumentID: id, Offset: offset, MaxChars: maxChars})
	if err != nil {
		return nil, fetchOut{}, s.mapErr("fetch", err)
	}
	shown, err := policy.Present(s.pol, policy.Passage{
		Text: got.Text, CanonicalURL: got.Document.CanonicalURL, DeepLink: got.DeepLink,
	})
	if err != nil {
		return nil, fetchOut{}, s.mapErr("fetch", err)
	}
	doc := got.Document
	authors := append([]string{}, doc.Authors...)
	if authors == nil {
		authors = []string{}
	}
	topics := make([]fetchTopic, 0, len(doc.Topics))
	for _, topic := range doc.Topics {
		topics = append(topics, fetchTopic{Slug: topic.Slug, Name: topic.Name, Category: topic.Category})
	}
	meta := fetchMeta{
		Kind: string(doc.Kind), Authors: authors,
		Source:   fetchSource{ID: doc.Source.ID, Name: doc.Source.Name, URL: doc.Source.URL},
		Language: doc.Language, CanonicalURL: doc.CanonicalURL, MediaURL: doc.MediaURL,
		Topics: topics, Offset: got.Offset, Truncated: shown.Truncated(),
	}
	if doc.PublishedAt != nil && !doc.PublishedAt.IsZero() {
		meta.PublishedAt = doc.PublishedAt.UTC().Format(time.RFC3339)
	}
	return nil, fetchOut{
		ID: in.ID, Title: doc.Title, Text: shown.Body(), URL: shown.DeepLink(),
		Metadata: meta, NextOffset: got.NextOffset,
	}, nil
}

func (s *svc) expand(ctx context.Context, _ *sdkmcp.CallToolRequest, in expandIn) (*sdkmcp.CallToolResult, expandOut, error) {
	if in.ChunkID <= 0 {
		return nil, expandOut{}, s.toolErr("expand", "invalid_chunk_id", "chunk id is invalid")
	}
	if s.ret == nil {
		return nil, expandOut{}, s.toolErr("expand", "not_configured", "search is not configured")
	}
	unit, err := s.ret.Expand(ctx, in.ChunkID)
	if err != nil {
		return nil, expandOut{}, s.mapErr("expand", err)
	}
	shown, err := policy.Present(s.pol, policy.Passage{
		Text: unit.Text, CanonicalURL: unit.CanonicalURL, DeepLink: unit.DeepLink,
	})
	if err != nil {
		return nil, expandOut{}, s.mapErr("expand", err)
	}
	return nil, expandOut{
		ChunkID: unit.ChunkID, Title: unit.Title, Kind: string(unit.Kind), Text: shown.Body(),
		Locator: locatorOf(unit.Locator), DeepLink: shown.DeepLink(), Truncated: shown.Truncated(),
	}, nil
}

func (s *svc) facets(ctx context.Context, _ *sdkmcp.CallToolRequest, _ facetsIn) (*sdkmcp.CallToolResult, facetsOut, error) {
	if s.ret == nil {
		return nil, facetsOut{}, s.toolErr("list_facets", "not_configured", "search is not configured")
	}
	got, err := s.ret.ListFacets(ctx)
	if err != nil {
		return nil, facetsOut{}, s.mapErr("list_facets", err)
	}
	topics := make([]topicCount, 0, len(got.Topics))
	for _, topic := range got.Topics {
		topics = append(topics, topicCount{Slug: topic.Slug, Name: topic.Name, Category: topic.Category, Count: topic.Count})
	}
	sources := make([]sourceCount, 0, len(got.Sources))
	for _, source := range got.Sources {
		sources = append(sources, sourceCount{ID: source.ID, Name: source.Name, Count: source.Count})
	}
	kinds := make([]kindCount, 0, len(got.Kinds))
	for _, kind := range got.Kinds {
		kinds = append(kinds, kindCount{Kind: kind.Kind, Count: kind.Count})
	}
	dates := make([]monthCount, 0, len(got.Dates))
	for _, month := range got.Dates {
		dates = append(dates, monthCount{Month: month.Month, Count: month.Count})
	}
	return nil, facetsOut{Topics: topics, Sources: sources, Kinds: kinds, Dates: dates, Counts: countsOut{Documents: got.Counts.Documents}}, nil
}

func (s *svc) mapErr(operation string, err error) error {
	var se *search.Error
	switch {
	case errors.As(err, &se):
		return s.toolErr(operation, string(se.Code), searchMessage(se.Code))
	case errors.Is(err, search.ErrNotConfigured):
		return s.toolErr(operation, "not_configured", "embeddings are not configured")
	case errors.Is(err, search.ErrDocumentNotFound):
		return s.toolErr(operation, "not_found", "document not found")
	case errors.Is(err, reading.ErrNotFound):
		return s.toolErr(operation, "not_found", "chunk not found")
	default:
		return s.toolErr(operation, "internal", "internal error")
	}
}

func (s *svc) toolErr(operation, class, text string) error {
	s.log.Info(operation, "outcome", "failure", "operation", operation, "error_class", class)
	return errors.New(text)
}

func searchMessage(code search.Code) string {
	switch code {
	case search.CodeEmptyQuery:
		return "query is empty"
	case search.CodeQueryTooLong:
		return "query is too long"
	case search.CodeInvalidKind:
		return "kind is invalid"
	case search.CodeInvalidTopic:
		return "topic is invalid"
	case search.CodeInvalidSource:
		return "source is invalid"
	case search.CodeInvalidLanguage:
		return "language is invalid"
	case search.CodeInvalidProvider:
		return "provider is invalid"
	case search.CodeInvalidDocumentID:
		return "document id is invalid"
	case search.CodeInvalidDates:
		return "dates are invalid"
	case search.CodeInvalidLimit:
		return "limit is out of range"
	case search.CodeInvalidSection:
		return "section is invalid"
	default:
		return "invalid request"
	}
}

func documentID(id string) (int64, error) {
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil || n <= 0 || id != strconv.FormatInt(n, 10) {
		return 0, errors.New("document id is invalid")
	}
	return n, nil
}

func parseDate(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, err
	}
	utc := parsed.UTC()
	return &utc, nil
}

func locatorOf(in reading.Locator) reading.Locator {
	path := in.SectionPath
	if path == nil {
		path = []string{}
	}
	return reading.Locator{
		DocumentID: in.DocumentID, SectionPath: path,
		StartMs: in.StartMs, EndMs: in.EndMs, StartChar: in.StartChar, EndChar: in.EndChar,
		ReproducedWork: in.ReproducedWork, ReproducedAuthors: append([]string(nil), in.ReproducedAuthors...),
	}
}
