package search

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pgvector/pgvector-go"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/rerank"
)

func TestApplyRerank(t *testing.T) {
	bm25 := &Rank{Rank: 1, Score: 3}
	window := []Fused{
		{ChunkID: 2, Score: 0.5},
		{ChunkID: 1, Score: 0.9, RankSources: RankSources{BM25: bm25}},
		{ChunkID: 3, Score: 0.1},
	}
	tests := []struct {
		name       string
		window     []Fused
		scored     []rerank.Scored
		wantIDs    []int64
		wantScores []float64
		wantErr    string
	}{
		{
			name:       "tie breaks by chunk id",
			window:     window,
			scored:     []rerank.Scored{{ChunkID: 2, Score: 0.4}, {ChunkID: 1, Score: 0.4}, {ChunkID: 3, Score: 0.2}},
			wantIDs:    []int64{1, 2, 3},
			wantScores: []float64{0.4, 0.4, 0.2},
		},
		{
			name:       "higher score moves first",
			window:     window,
			scored:     []rerank.Scored{{ChunkID: 1, Score: 0.1}, {ChunkID: 2, Score: 0.2}, {ChunkID: 3, Score: 0.9}},
			wantIDs:    []int64{3, 2, 1},
			wantScores: []float64{0.9, 0.2, 0.1},
		},
		{
			name:    "missing id",
			window:  window,
			scored:  []rerank.Scored{{ChunkID: 1, Score: 0.4}, {ChunkID: 2, Score: 0.4}},
			wantErr: "search: rerank index",
		},
		{
			name:    "duplicate scored id",
			window:  window,
			scored:  []rerank.Scored{{ChunkID: 1, Score: 0.4}, {ChunkID: 2, Score: 0.3}, {ChunkID: 3, Score: 0.2}, {ChunkID: 1, Score: 0.1}},
			wantErr: "search: rerank index",
		},
		{
			name:    "scored id outside the window",
			window:  window,
			scored:  []rerank.Scored{{ChunkID: 1, Score: 0.4}, {ChunkID: 2, Score: 0.3}, {ChunkID: 3, Score: 0.2}, {ChunkID: 9, Score: 0.1}},
			wantErr: "search: rerank index",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := append([]Fused(nil), tt.window...)
			got, err := applyRerank(tt.window, tt.scored)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("applyRerank error %v, want %s", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("applyRerank: %v", err)
			}
			if len(got) != len(tt.wantIDs) {
				t.Fatalf("len %d, want %d", len(got), len(tt.wantIDs))
			}
			for i := range got {
				if got[i].ChunkID != tt.wantIDs[i] || got[i].Score != tt.wantScores[i] {
					t.Fatalf("got id %d score %v, want id %d score %v", got[i].ChunkID, got[i].Score, tt.wantIDs[i], tt.wantScores[i])
				}
				if got[i].RankSources.Rerank == nil || got[i].RankSources.Rerank.Rank != i+1 || got[i].RankSources.Rerank.Score != tt.wantScores[i] {
					t.Fatalf("rank %+v, want rank %d score %v", got[i].RankSources.Rerank, i+1, tt.wantScores[i])
				}
			}
			if tt.name == "tie breaks by chunk id" && got[0].RankSources.BM25 != bm25 {
				t.Fatal("BM25 pointer changed")
			}
			if before[0].ChunkID != tt.window[0].ChunkID || before[0].Score != tt.window[0].Score {
				t.Fatal("window was mutated")
			}
		})
	}
}

func TestSearchAppliesRerank(t *testing.T) {
	start, end := 0, 5
	rows := []store.CandidateRow{
		{ChunkID: 1, DocumentID: 10, Score: 0.9, Ordinal: 0, SectionPath: []string{"chapter"}, StartChar: &start, EndChar: &end},
		{ChunkID: 2, DocumentID: 20, Score: 0.5, Ordinal: 0, SectionPath: []string{"chapter"}, StartChar: &start, EndChar: &end},
		{ChunkID: 3, DocumentID: 20, Score: 0.4, Ordinal: 1, SectionPath: []string{"chapter"}, StartChar: &start, EndChar: &end},
	}
	texts := map[int64]string{1: "alpha", 2: "beta", 3: "gamma"}
	for i := 4; i <= rerankMinimumCandidates+2; i++ {
		id := int64(i)
		rows = append(rows, store.CandidateRow{
			ChunkID: id, DocumentID: 1000 + id, Score: 0.4 / float64(id),
			Ordinal: 0, SectionPath: []string{"filler"}, StartChar: &start, EndChar: &end,
		})
		texts[id] = "filler passage"
	}
	tests := []struct {
		name         string
		install      bool
		fake         rerank.Fake
		candidates   int
		timeout      time.Duration
		drop         int64
		wantReranked bool
		wantWarn     []string
		wantDoc      int64
		wantIDs      []int64
		wantScore    float64
		wantRank     int
		wantErr      bool
		wantCalls    int
		wantLast     []int64
		absent       int64
		logHas       string
		logNot       string
	}{
		{
			name: "scores promote the second document", install: true,
			fake:       rerank.Fake{Scores: map[int64]float64{2: 0.9, 3: 0.2, 1: 0.1}},
			candidates: 100, timeout: 3 * time.Second, wantReranked: true, wantWarn: []string{},
			wantDoc: 20, wantIDs: []int64{2, 3}, wantScore: 0.9, wantRank: 1, wantCalls: 1,
			logHas: `"reranked":true`, logNot: "ab",
		},
		{
			name: "reranker error degrades", install: true,
			fake:       rerank.Fake{Err: errors.New("rerank: status 429"), Scores: map[int64]float64{2: 0.9}},
			candidates: 100, timeout: 3 * time.Second, wantWarn: []string{rerank.Degraded},
			wantDoc: 10, wantIDs: []int64{1}, wantCalls: 1, logHas: "rerank_degraded", logNot: "ab",
		},
		{
			name: "timeout degrades", install: true,
			fake:       rerank.Fake{Wait: time.Second, Scores: map[int64]float64{2: 0.9}},
			candidates: 100, timeout: 20 * time.Millisecond, wantWarn: []string{rerank.Degraded},
			wantDoc: 10, wantIDs: []int64{1}, wantCalls: 1, logHas: "rerank_degraded", logNot: "ab",
		},
		{
			name: "nil reranker skips the call", install: false,
			candidates: 100, timeout: 3 * time.Second, wantWarn: []string{},
			wantDoc: 10, wantIDs: []int64{1}, logNot: "ab",
		},
		{
			name: "candidate cap drops the tail", install: true,
			fake:       rerank.Fake{Scores: map[int64]float64{3: 0.99, 2: 0.5, 1: 0.01}},
			candidates: 1, timeout: 3 * time.Second, wantReranked: true, wantWarn: []string{},
			wantDoc: 10, wantIDs: []int64{1}, wantCalls: 1, wantLast: []int64{1}, absent: 3,
		},
		{
			name: "missing text fails closed", install: true,
			fake: rerank.Fake{Scores: map[int64]float64{2: 0.9}}, candidates: 100, timeout: 3 * time.Second,
			drop: 1, wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			idle := &rerank.Fake{}
			fake := tt.fake
			st := &memStore{rows: rows, texts: cloneTexts(texts)}
			if tt.drop != 0 {
				delete(st.texts, tt.drop)
			}
			var installed rerank.Reranker
			if tt.install {
				installed = &fake
			}
			logs := new(bytes.Buffer)
			svc := New(st, nopEmbed{}, slog.New(logx.NewHandler(logs, slog.LevelInfo)), searchSettings(installed, tt.candidates, tt.timeout))
			got, err := svc.Search(t.Context(), SearchRequest{Query: "ab"})
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				if fake.Calls != 0 || idle.Calls != 0 {
					t.Fatalf("Calls fake %d idle %d", fake.Calls, idle.Calls)
				}
				return
			}
			if err != nil {
				t.Fatalf("Search: %v", err)
			}
			if got.Reranked != tt.wantReranked {
				t.Fatalf("Reranked %v", got.Reranked)
			}
			if got.Warnings == nil || !slices.Equal(got.Warnings, tt.wantWarn) {
				t.Fatalf("warnings %#v", got.Warnings)
			}
			if len(got.Hits) == 0 || got.Hits[0].DocumentID != tt.wantDoc || !slices.Equal(got.Hits[0].ChunkIDs, tt.wantIDs) {
				t.Fatalf("first hit %+v", got.Hits)
			}
			if tt.wantScore != 0 && (got.Hits[0].Score != tt.wantScore || got.Hits[0].RankSources.Rerank == nil || got.Hits[0].RankSources.Rerank.Rank != tt.wantRank) {
				t.Fatalf("score %v rank %+v", got.Hits[0].Score, got.Hits[0].RankSources.Rerank)
			}
			if tt.absent != 0 {
				for _, hit := range got.Hits {
					if slices.Contains(hit.ChunkIDs, tt.absent) {
						t.Fatalf("hit contains %d: %+v", tt.absent, got.Hits)
					}
				}
			}
			if fake.Calls != tt.wantCalls || idle.Calls != 0 {
				t.Fatalf("Calls fake %d idle %d", fake.Calls, idle.Calls)
			}
			if tt.wantLast != nil && !slices.Equal(fake.LastIDs, tt.wantLast) {
				t.Fatalf("LastIDs %v", fake.LastIDs)
			}
			line := logs.String()
			if tt.logHas != "" && !strings.Contains(line, tt.logHas) {
				t.Fatalf("log %s", line)
			}
			if tt.logNot != "" && strings.Contains(line, tt.logNot) {
				t.Fatalf("log contains %s: %s", tt.logNot, line)
			}
		})
	}
}

func TestSearchLimit(t *testing.T) {
	start, end := 0, 5
	rows := []store.CandidateRow{
		{ChunkID: 1, DocumentID: 10, Score: 0.9, Ordinal: 0, SectionPath: []string{"chapter"}, StartChar: &start, EndChar: &end},
		{ChunkID: 2, DocumentID: 20, Score: 0.5, Ordinal: 0, SectionPath: []string{"chapter"}, StartChar: &start, EndChar: &end},
		{ChunkID: 3, DocumentID: 20, Score: 0.4, Ordinal: 1, SectionPath: []string{"chapter"}, StartChar: &start, EndChar: &end},
	}
	texts := map[int64]string{1: "alpha", 2: "beta", 3: "gamma"}
	published := time.Date(1921, 1, 1, 0, 0, 0, 0, time.UTC)
	authors := []string{"Henrique Coelho Netto"}
	st := &memStore{rows: rows, texts: texts, authors: authors, published: published}
	settings := searchSettings(nil, 100, 3*time.Second)

	t.Run("limit cuts the diversified hits", func(t *testing.T) {
		svc := New(st, nopEmbed{}, nil, settings)
		got, err := svc.Search(t.Context(), SearchRequest{Query: "ab", Limit: 1})
		if err != nil {
			t.Fatalf("Search: %v", err)
		}
		if len(got.Hits) != 1 {
			t.Fatalf("hits %d", len(got.Hits))
		}
		hit := got.Hits[0]
		if got.TookMS < 0 {
			t.Fatalf("TookMS %d", got.TookMS)
		}
		if hit.Title != "Sample" || hit.Passage != "alpha" || !hit.PublishedAt.Equal(published) || !slices.Equal(hit.Authors, authors) {
			t.Fatalf("hit title %q passage %q authors %v published %s", hit.Title, hit.Passage, hit.Authors, hit.PublishedAt)
		}
	})

	t.Run("limit above keep rejects before embed", func(t *testing.T) {
		embedder := &countEmbed{}
		svc := New(st, embedder, nil, settings)
		_, err := svc.Search(t.Context(), SearchRequest{Query: "abc", Limit: 13})
		var se *Error
		if !errors.As(err, &se) || se.Code != CodeInvalidLimit {
			t.Fatalf("err %v", err)
		}
		if embedder.calls != 0 {
			t.Fatalf("embed calls %d", embedder.calls)
		}
	})
}

type countEmbed struct{ calls int }

func (e *countEmbed) EmbedQuery(context.Context, string) ([]float32, error) {
	e.calls++
	return nil, errors.New("search: embed called")
}

func searchSettings(r rerank.Reranker, n int, timeout time.Duration) Settings {
	return Settings{
		BM25Limit: 100, VectorLimit: 100, RRFK: 60, Keep: 12,
		MaxPerDocument: 3, MaxPerSource: 4, MaxQueryBytes: 2000,
		RerankCandidates: n, RerankTimeout: timeout, Reranker: r,
	}
}

func cloneTexts(in map[int64]string) map[int64]string {
	out := make(map[int64]string, len(in))
	for id, text := range in {
		out[id] = text
	}
	return out
}

type nopEmbed struct{}

func (nopEmbed) EmbedQuery(context.Context, string) ([]float32, error) {
	return nil, errors.New("search: embed called")
}

type memStore struct {
	rows       []store.CandidateRow
	texts      map[int64]string
	authors    []string
	published  time.Time
	journalism int64
}

func (m *memStore) ActiveEmbeddingSet(context.Context) (store.EmbeddingSet, error) {
	return store.EmbeddingSet{}, nil
}

func (m *memStore) SearchBM25Filtered(context.Context, string, store.Filter, int) ([]store.CandidateRow, error) {
	return append([]store.CandidateRow(nil), m.rows...), nil
}

func (m *memStore) SearchCosineFiltered(context.Context, int64, pgvector.HalfVector, store.Filter, int) ([]store.CandidateRow, error) {
	return nil, errors.New("search: cosine called")
}

func (m *memStore) GetReadingChunk(_ context.Context, id int64) (store.ReadingChunk, error) {
	start, end := 0, 5
	return store.ReadingChunk{
		ID: id, Text: m.texts[id], Kind: contract.KindBook, Title: "Sample", ContentKind: "sections",
		Authors: m.authors, PublishedAt: &m.published,
		SectionPath: []string{"chapter"}, StartChar: &start, EndChar: &end,
	}, nil
}

func (m *memStore) ListReadingSections(context.Context, int64) ([]store.ReadingSection, error) {
	return nil, nil
}

func (m *memStore) ListReadingSectionTitles(context.Context, int64) ([]store.ReadingSectionTitle, error) {
	return nil, nil
}

func (m *memStore) ListReadingSegments(context.Context, int64) ([]store.ReadingSegment, error) {
	return nil, nil
}

func (m *memStore) GetDocumentMeta(context.Context, int64) (store.DocumentMeta, error) {
	return store.DocumentMeta{}, nil
}

func (m *memStore) CountDocuments(context.Context) (int64, error) { return 0, nil }

func (m *memStore) FacetTopics(context.Context) ([]store.TopicFacet, error) { return nil, nil }

func (m *memStore) FacetSources(context.Context) ([]store.SourceFacet, error) {
	return nil, nil
}

func (m *memStore) FacetKinds(context.Context) ([]store.KindFacet, error) { return nil, nil }

func TestFacetsCountJournalism(t *testing.T) {
	st := &memStore{journalism: 4}
	got, err := New(st, nil, nil, Settings{}).ListFacets(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.Counts.Journalism != 4 {
		t.Fatalf("journalism = %d, want 4", got.Counts.Journalism)
	}
}

func (m *memStore) FacetMonths(context.Context) ([]store.MonthFacet, error) { return nil, nil }

func (m *memStore) CountJournalismDocuments(context.Context) (int64, error) { return m.journalism, nil }

func (m *memStore) ListChunkTexts(_ context.Context, ids []int64) ([]store.ChunkText, error) {
	out := make([]store.ChunkText, 0, len(ids))
	for _, id := range ids {
		text, ok := m.texts[id]
		if !ok {
			continue
		}
		out = append(out, store.ChunkText{ID: id, Text: text})
	}
	return out, nil
}
