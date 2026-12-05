package mcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/mcp"
	"github.com/commoddity/tributary/internal/policy"
	"github.com/commoddity/tributary/internal/reading"
	"github.com/commoddity/tributary/internal/search"
)

const (
	instructions = "Search the corpus, then fetch a document by its id to read a page. Call expand with a chunk_id to read the surrounding section. Cite the title and the url returned by the tool. Verbatim text follows the server display policy and may be shorter than the stored passage."
	deepLink     = "https://example.test/a#:~:text=word,word"
)

func TestTools(t *testing.T) {
	versions := sdkmcp.SupportedProtocolVersions()
	if !contains(versions, "2026-07-28") || !contains(versions, "2025-11-25") {
		t.Fatalf("protocol versions %v", versions)
	}
	sc := &script{passage: words(61), page: words(61), expandText: words(61), canonical: "https://example.test/a", expandCanonical: "https://example.test/a"}
	quotes := dial(t, sc, policy.Settings{FullText: policy.QuotesOnly, QuoteWords: 60})
	all := dial(t, sc, policy.Settings{FullText: policy.All, QuoteWords: 60})
	external := dial(t, sc, policy.Settings{FullText: policy.NoExternalOriginal, QuoteWords: 60})

	init := quotes.InitializeResult()
	if init.ServerInfo == nil || init.ServerInfo.Name != "tributary" || init.Instructions != instructions {
		t.Fatalf("initialize %#v", init)
	}
	listed, err := quotes.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	wantTools := map[string]string{
		"search":      "Search passages by a natural-language query and optional filters.",
		"fetch":       "Read one page of a document by id.",
		"expand":      "Read the section or window that contains a chunk.",
		"list_facets": "List topics, sources, kinds, and publication months.",
	}
	if len(listed.Tools) != len(wantTools) {
		t.Fatalf("tools %#v", listed.Tools)
	}
	for _, tool := range listed.Tools {
		desc, ok := wantTools[tool.Name]
		if !ok || tool.Description != desc || tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Fatalf("tool %#v", tool)
		}
	}

	before := sc.searchN
	res := call(t, quotes, "search", map[string]any{"query": "pigeons"})
	if res.IsError || sc.searchN != before+1 || sc.last.Query != "pigeons" {
		t.Fatalf("search err=%v calls=%d query=%q text=%s", res.IsError, sc.searchN, sc.last.Query, textOf(t, res))
	}
	var hit searchWire
	decode(t, res, &hit)
	if len(hit.Results) != 1 || hit.Results[0].ID != "7" || hit.Results[0].ChunkID != 3 || hit.Results[0].URL != deepLink || policy.CountWords(hit.Results[0].Snippet) > 60 || hit.Warnings == nil || len(hit.Warnings) != 0 {
		t.Fatalf("hit %#v", hit)
	}
	if rawField(t, res, "warnings") != "[]" {
		t.Fatalf("warnings %s", rawField(t, res, "warnings"))
	}

	res = call(t, quotes, "search", map[string]any{"query": "pigeons", "kinds": []any{"nope"}})
	if !res.IsError || textOf(t, res) != "kind is invalid" {
		t.Fatalf("kind %#v %s", res.IsError, textOf(t, res))
	}
	before = sc.searchN
	res = call(t, quotes, "search", map[string]any{"query": "pigeons", "limit": 13})
	if !res.IsError || textOf(t, res) != "limit is out of range" || sc.searchN != before {
		t.Fatalf("limit calls=%d text=%s", sc.searchN, textOf(t, res))
	}
	res = call(t, quotes, "search", map[string]any{"query": strings.Repeat("a", 2001)})
	if !res.IsError || textOf(t, res) != "query is too long" {
		t.Fatalf("long query %s", textOf(t, res))
	}
	beforeCalled := sc.called
	res = call(t, quotes, "search", map[string]any{"query": "pigeons", "extra": true})
	if !res.IsError || sc.called != beforeCalled {
		t.Fatalf("extra called=%d err=%v", sc.called, res.IsError)
	}

	res = call(t, quotes, "fetch", map[string]any{"id": "7", "max_chars": 4000})
	var page fetchWire
	decode(t, res, &page)
	if res.IsError || policy.CountWords(page.Text) != 60 || !page.Metadata.Truncated || page.NextOffset != nil {
		t.Fatalf("quotes fetch %#v text=%q err=%v", page, page.Text, res.IsError)
	}
	res = call(t, all, "fetch", map[string]any{"id": "7", "max_chars": 4000})
	decode(t, res, &page)
	if res.IsError || policy.CountWords(page.Text) != 61 || page.Metadata.Truncated {
		t.Fatalf("all fetch words=%d truncated=%v", policy.CountWords(page.Text), page.Metadata.Truncated)
	}
	sc.canonical = "https://example.test/a"
	res = call(t, external, "fetch", map[string]any{"id": "7", "max_chars": 4000})
	decode(t, res, &page)
	if policy.CountWords(page.Text) != 60 || !page.Metadata.Truncated {
		t.Fatalf("external quote words=%d truncated=%v", policy.CountWords(page.Text), page.Metadata.Truncated)
	}
	sc.canonical = ""
	res = call(t, external, "fetch", map[string]any{"id": "7", "max_chars": 4000})
	decode(t, res, &page)
	if policy.CountWords(page.Text) != 61 || page.Metadata.Truncated {
		t.Fatalf("external full words=%d truncated=%v", policy.CountWords(page.Text), page.Metadata.Truncated)
	}
	before = sc.fetchN
	res = call(t, quotes, "fetch", map[string]any{"id": "7", "offset": -1})
	if !res.IsError || textOf(t, res) != "offset is invalid" || sc.fetchN != before {
		t.Fatalf("offset calls=%d text=%s", sc.fetchN, textOf(t, res))
	}
	res = call(t, quotes, "fetch", map[string]any{"id": "7", "max_chars": 0})
	if !res.IsError || textOf(t, res) != "max_chars is out of range" || sc.fetchN != before {
		t.Fatalf("max_chars calls=%d text=%s", sc.fetchN, textOf(t, res))
	}

	sc.page = "abcdefghij"
	var joined string
	offsets := []*int{nil, intPtr(4), intPtr(8)}
	wantNext := []*int{intPtr(4), intPtr(8), nil}
	for i := 0; i < 3; i++ {
		args := map[string]any{"id": "7", "max_chars": 4}
		if offsets[i] != nil {
			args["offset"] = *offsets[i]
		}
		res = call(t, quotes, "fetch", args)
		page = fetchWire{}
		decode(t, res, &page)
		if res.IsError || policy.CountWords(page.Text) > 60 || !sameInt(page.NextOffset, wantNext[i]) {
			t.Fatalf("page %d %#v", i, page)
		}
		joined += page.Text
	}
	if joined != "abcdefghij" {
		t.Fatalf("joined %q", joined)
	}

	assertExpand := func(cs *sdkmcp.ClientSession, n int, truncated bool) {
		t.Helper()
		res := call(t, cs, "expand", map[string]any{"chunk_id": 5})
		var unit expandWire
		decode(t, res, &unit)
		if res.IsError || policy.CountWords(unit.Text) != n || unit.Truncated != truncated || unit.ChunkID != 5 {
			t.Fatalf("expand words=%d truncated=%v %#v err=%v", policy.CountWords(unit.Text), unit.Truncated, unit, res.IsError)
		}
	}
	assertExpand(quotes, 60, true)
	assertExpand(all, 61, false)
	sc.expandCanonical = "https://example.test/a"
	assertExpand(external, 60, true)
	sc.expandCanonical = ""
	assertExpand(external, 61, false)
	before = sc.expandN
	res = call(t, quotes, "expand", map[string]any{"chunk_id": 0})
	if !res.IsError || textOf(t, res) != "chunk id is invalid" || sc.expandN != before {
		t.Fatalf("chunk id calls=%d text=%s", sc.expandN, textOf(t, res))
	}
	res = call(t, quotes, "expand", map[string]any{"chunk_id": 99})
	if !res.IsError || textOf(t, res) != "chunk not found" {
		t.Fatalf("missing chunk %s", textOf(t, res))
	}

	sc.facets = search.Facets{}
	res = call(t, quotes, "list_facets", map[string]any{})
	for _, key := range []string{"topics", "sources", "kinds", "dates"} {
		if rawField(t, res, key) != "[]" {
			t.Fatalf("%s %s", key, rawField(t, res, key))
		}
	}
	sc.facets = search.Facets{
		Topics: []search.FacetTopic{{Slug: "fiction", Name: "Fiction", Category: "genre", Count: 2}},
		Dates:  []search.FacetMonth{{Month: "1912-01", Count: 1}},
	}
	res = call(t, quotes, "list_facets", map[string]any{})
	var facets facetsWire
	decode(t, res, &facets)
	if len(facets.Topics) != 1 || facets.Topics[0].Slug != "fiction" || len(facets.Dates) != 1 || facets.Dates[0].Month != "1912-01" {
		t.Fatalf("facets %#v", facets)
	}

	none := dial(t, nil, policy.Settings{FullText: policy.QuotesOnly, QuoteWords: 60})
	res = call(t, none, "search", map[string]any{"query": "pigeons"})
	if !res.IsError || textOf(t, res) != "search is not configured" {
		t.Fatalf("nil retriever %s", textOf(t, res))
	}
}

func dial(t *testing.T, ret search.Retriever, pol policy.Settings) *sdkmcp.ClientSession {
	t.Helper()
	srv := mcp.NewServer(mcp.Options{
		Retriever: ret, Policy: pol, Keep: 12, Name: "tributary", Instructions: instructions,
	})
	ctx := t.Context()
	serverT, clientT := sdkmcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, serverT, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test", Version: "v0.0.0"}, nil)
	cs, err := client.Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func call(t *testing.T, cs *sdkmcp.ClientSession, name string, args map[string]any) *sdkmcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(t.Context(), &sdkmcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func textOf(t *testing.T, res *sdkmcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) == 0 {
		t.Fatal("no content")
	}
	text, ok := res.Content[0].(*sdkmcp.TextContent)
	if !ok {
		t.Fatalf("content %T", res.Content[0])
	}
	return text.Text
}

func decode(t *testing.T, res *sdkmcp.CallToolResult, dst any) {
	t.Helper()
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, dst); err != nil {
		t.Fatalf("decode %s: %v", b, err)
	}
}

func rawField(t *testing.T, res *sdkmcp.CallToolResult, key string) string {
	t.Helper()
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	return string(raw[key])
}

func words(n int) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = "word"
	}
	return strings.Join(parts, " ")
}

func intPtr(n int) *int { return &n }

func sameInt(a, b *int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

type searchWire struct {
	Results []struct {
		ID      string `json:"id"`
		ChunkID int64  `json:"chunk_id"`
		Title   string `json:"title"`
		URL     string `json:"url"`
		Snippet string `json:"snippet"`
	} `json:"results"`
	Warnings []string `json:"warnings"`
	ID       string   `json:"id"`
	ChunkID  int64    `json:"chunk_id"`
	URL      string   `json:"url"`
	Snippet  string   `json:"snippet"`
}

type fetchWire struct {
	Text     string `json:"text"`
	Metadata struct {
		Truncated bool `json:"truncated"`
	} `json:"metadata"`
	NextOffset *int `json:"next_offset"`
}

type expandWire struct {
	ChunkID   int64  `json:"chunk_id"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
}

type facetsWire struct {
	Topics []struct {
		Slug string `json:"slug"`
	} `json:"topics"`
	Dates []struct {
		Month string `json:"month"`
	} `json:"dates"`
}

type script struct {
	called, searchN, fetchN, expandN int
	last                             search.SearchRequest
	passage, page, canonical         string
	expandText, expandCanonical      string
	facets                           search.Facets
}

func (s *script) Search(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	s.called++
	s.searchN++
	s.last = req
	if _, err := search.Validate(req, 2000); err != nil {
		return search.SearchResponse{}, err
	}
	return search.SearchResponse{Hits: []search.Hit{{
		ChunkIDs: []int64{3}, DocumentID: 7, Title: "The Pigeons", Source: "pg",
		Kind: contract.KindArticle, Passage: s.passage, DeepLink: deepLink,
		CanonicalURL: "https://example.test/a", Score: 1, Locator: reading.Locator{DocumentID: 7},
	}}}, nil
}

func (s *script) Fetch(_ context.Context, req search.FetchRequest) (search.FetchResult, error) {
	s.called++
	s.fetchN++
	text, next := search.PageText(s.page, req.Offset, req.MaxChars)
	return search.FetchResult{
		Document: search.DocumentInfo{
			ID: req.DocumentID, Title: "Page", Kind: contract.KindBook,
			Source:       contract.Source{ID: "s", Name: "Src", URL: "https://example.test/s"},
			CanonicalURL: s.canonical,
		},
		Offset: req.Offset, Text: text, NextOffset: next, DeepLink: deepLink,
	}, nil
}

func (s *script) Expand(_ context.Context, chunkID int64) (reading.Unit, error) {
	s.called++
	s.expandN++
	if chunkID == 99 {
		return reading.Unit{}, reading.ErrNotFound
	}
	return reading.Unit{
		ChunkID: chunkID, Kind: contract.KindArticle, Title: "Unit", Text: s.expandText,
		CanonicalURL: s.expandCanonical, DeepLink: deepLink, Locator: reading.Locator{DocumentID: 7},
	}, nil
}

func (s *script) ExpandWhole(ctx context.Context, chunkID int64) (reading.Unit, int, error) {
	unit, err := s.Expand(ctx, chunkID)
	if err != nil {
		return reading.Unit{}, 0, err
	}
	n, cerr := reading.CountTokens(unit.Text)
	if cerr != nil {
		return reading.Unit{}, 0, cerr
	}
	return unit, n, nil
}

func (s *script) ListFacets(context.Context) (search.Facets, error) {
	s.called++
	return s.facets, nil
}
