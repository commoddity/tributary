package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/commoddity/tributary/internal/policy"
	"github.com/commoddity/tributary/internal/reading"
	"github.com/commoddity/tributary/internal/search"
)

func (h *handler) getSearch(w http.ResponseWriter, r *http.Request) {
	req, ok := h.searchFromQuery(w, r)
	if !ok {
		return
	}
	h.runSearch(r.Context(), w, req)
}

func (h *handler) postSearch(w http.ResponseWriter, r *http.Request) {
	req, ok := h.searchFromBody(w, r)
	if !ok {
		return
	}
	h.runSearch(r.Context(), w, req)
}

func (h *handler) searchFromQuery(w http.ResponseWriter, r *http.Request) (search.SearchRequest, bool) {
	q := r.URL.Query()
	for key := range q {
		if !allowedSearchKey(key) {
			h.fail(w, http.StatusBadRequest, "invalid_body", "invalid request body")
			return search.SearchRequest{}, false
		}
	}
	req := search.SearchRequest{
		Query: q.Get("q"), Kinds: append([]string{}, q["kind"]...), Topics: append([]string{}, q["topic"]...),
		Sources: append([]string{}, q["source"]...), Language: q.Get("language"), Provider: q.Get("provider"),
	}
	if _, ok := q["limit"]; ok {
		n, err := strconv.Atoi(q.Get("limit"))
		if err != nil || n < 1 || n > h.deps.Keep {
			h.fail(w, http.StatusBadRequest, "invalid_limit", "limit is out of range")
			return search.SearchRequest{}, false
		}
		req.Limit = n
	}
	ids, ok := parseIDs(q["document_id"])
	if !ok {
		h.fail(w, http.StatusBadRequest, "invalid_body", "invalid request body")
		return search.SearchRequest{}, false
	}
	req.DocumentIDs = ids
	after, ok := parseTime(q.Get("published_after"), q.Has("published_after"))
	if !ok {
		h.fail(w, http.StatusBadRequest, "invalid_body", "invalid request body")
		return search.SearchRequest{}, false
	}
	before, ok := parseTime(q.Get("published_before"), q.Has("published_before"))
	if !ok {
		h.fail(w, http.StatusBadRequest, "invalid_body", "invalid request body")
		return search.SearchRequest{}, false
	}
	req.PublishedAfter, req.PublishedBefore = after, before
	return req, true
}

func (h *handler) searchFromBody(w http.ResponseWriter, r *http.Request) (search.SearchRequest, bool) {
	if ct := r.Header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "application/json") {
		h.fail(w, http.StatusBadRequest, "invalid_body", "invalid request body")
		return search.SearchRequest{}, false
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxSearchBody))
	if err != nil {
		h.fail(w, http.StatusRequestEntityTooLarge, "too_large", "request body too large")
		return search.SearchRequest{}, false
	}
	var body struct {
		Q               string     `json:"q"`
		Limit           int        `json:"limit"`
		Kinds           []string   `json:"kinds"`
		Topics          []string   `json:"topics"`
		Sources         []string   `json:"sources"`
		DocumentIDs     []int64    `json:"document_ids"`
		Language        string     `json:"language"`
		Provider        string     `json:"provider"`
		PublishedAfter  *time.Time `json:"published_after"`
		PublishedBefore *time.Time `json:"published_before"`
		// SkipRerank measures the reranker's own contribution: the same query
		// runs twice, once through the reranker and once on fused order, and
		// the two orderings are compared. It is a diagnostic, not a user
		// preference — a caller cannot ask for a cheaper answer.
		SkipRerank bool `json:"skip_rerank"`
		// ProseOnly excludes index, contents and bibliography sections. Useful to
		// a caller that wants passages a person could cite.
		ProseOnly bool `json:"prose_only"`
		// UnlimitedPerDocument lifts the per-document cap for this request, for a
		// caller asking about one long work. Diagnostic and research-facing: a
		// public search wants diversity across documents, not depth within one.
		UnlimitedPerDocument bool `json:"unlimited_per_document"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		h.fail(w, http.StatusBadRequest, "invalid_body", "invalid request body")
		return search.SearchRequest{}, false
	}
	if body.Limit != 0 && (body.Limit < 1 || body.Limit > h.deps.Keep) {
		// A request that lifts the per-document cap may ask for a wider window,
		// because that is what reading one long work needs. The ceiling still
		// applies to everyone else.
		if !body.UnlimitedPerDocument || body.Limit < 1 || body.Limit > maxUnlimitedLimit {
			h.fail(w, http.StatusBadRequest, "invalid_limit", "limit is out of range")
			return search.SearchRequest{}, false
		}
	}
	req := search.SearchRequest{
		Query: body.Q, Limit: body.Limit, Kinds: body.Kinds, Topics: body.Topics, Sources: body.Sources,
		DocumentIDs: body.DocumentIDs, Language: body.Language, Provider: body.Provider,
		PublishedAfter: body.PublishedAfter, PublishedBefore: body.PublishedBefore,
		SkipRerank: body.SkipRerank, ProseOnly: body.ProseOnly,
	}
	if body.UnlimitedPerDocument {
		req.MaxPerDocument = search.MaxPerDocumentUnlimited
	}
	return req, true
}

// maxUnlimitedLimit bounds a search that lifted its per-document cap.
const maxUnlimitedLimit = 60

func (h *handler) runSearch(ctx context.Context, w http.ResponseWriter, req search.SearchRequest) {
	if h.deps.Retriever == nil {
		h.fail(w, http.StatusServiceUnavailable, "not_configured", "search is not configured")
		return
	}
	resp, err := h.deps.Retriever.Search(ctx, req)
	if err != nil {
		h.writeSearchErr(w, err)
		return
	}
	out, err := h.searchJSON(resp)
	if err != nil {
		h.fail(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handler) searchJSON(resp search.SearchResponse) (searchResponse, error) {
	results := make([]searchHit, 0, len(resp.Hits))
	for _, hit := range resp.Hits {
		if len(hit.ChunkIDs) == 0 {
			return searchResponse{}, io.ErrUnexpectedEOF
		}
		shown, err := policy.Present(h.deps.Policy, policy.Passage{
			Text: hit.Passage, CanonicalURL: hit.CanonicalURL, DeepLink: hit.DeepLink,
		})
		if err != nil {
			return searchResponse{}, err
		}
		path := hit.Locator.SectionPath
		if path == nil {
			path = []string{}
		}
		results = append(results, searchHit{
			ChunkID: hit.ChunkIDs[0], DocumentID: hit.DocumentID, Title: hit.Title, Kind: string(hit.Kind),
			Source: hit.Source, Authors: orEmpty(hit.Authors), PublishedAt: hit.PublishedAt,
			Snippet: shown.Body(), Locator: reading.Locator{
				DocumentID: hit.Locator.DocumentID, SectionPath: path,
				StartMs: hit.Locator.StartMs, EndMs: hit.Locator.EndMs,
				StartChar: hit.Locator.StartChar, EndChar: hit.Locator.EndChar,
			},
			DeepLink: shown.DeepLink(), SourceLink: hit.SourceLink,
			Score: hit.Score, RankSources: ranksOf(hit.RankSources),
		})
	}
	warnings := resp.Warnings
	if warnings == nil {
		warnings = []string{}
	}
	return searchResponse{
		Results: results, Warnings: warnings,
		Meta: searchMeta{TookMS: resp.TookMS, Reranked: resp.Reranked},
	}, nil
}

type searchResponse struct {
	Results  []searchHit `json:"results"`
	Warnings []string    `json:"warnings"`
	Meta     searchMeta  `json:"meta"`
}

type searchMeta struct {
	TookMS   int64 `json:"took_ms"`
	Reranked bool  `json:"reranked"`
}

type searchHit struct {
	ChunkID     int64           `json:"chunk_id"`
	DocumentID  int64           `json:"document_id"`
	Title       string          `json:"title"`
	Kind        string          `json:"kind"`
	Source      string          `json:"source"`
	Authors     []string        `json:"authors"`
	PublishedAt time.Time       `json:"published_at"`
	Snippet     string          `json:"snippet"`
	Locator     reading.Locator `json:"locator"`
	DeepLink    string          `json:"deep_link"`
	SourceLink  string          `json:"source_link,omitempty"`
	Score       float64         `json:"score"`
	RankSources rankSourcesJSON `json:"rank_sources"`
}

type rankSourcesJSON struct {
	BM25   *rankJSON `json:"bm25"`
	Vector *rankJSON `json:"vector"`
	Rerank *rankJSON `json:"rerank"`
}

type rankJSON struct {
	Rank  int     `json:"rank"`
	Score float64 `json:"score"`
}

func ranksOf(in search.RankSources) rankSourcesJSON {
	return rankSourcesJSON{BM25: rankOf(in.BM25), Vector: rankOf(in.Vector), Rerank: rankOf(in.Rerank)}
}

func rankOf(in *search.Rank) *rankJSON {
	if in == nil {
		return nil
	}
	return &rankJSON{Rank: in.Rank, Score: in.Score}
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func allowedSearchKey(key string) bool {
	switch key {
	case "q", "limit", "kind", "topic", "source", "document_id", "language", "provider", "published_after", "published_before":
		return true
	default:
		return false
	}
}

func parseIDs(raw []string) ([]int64, bool) {
	if len(raw) == 0 {
		return nil, true
	}
	out := make([]int64, len(raw))
	for i, s := range raw {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, false
		}
		out[i] = n
	}
	return out, true
}

func parseTime(raw string, present bool) (*time.Time, bool) {
	if !present || raw == "" {
		return nil, !present || raw == ""
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, false
	}
	utc := t.UTC()
	return &utc, true
}
