package search

import (
	"context"
	"testing"
	"time"

	"github.com/pgvector/pgvector-go"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/rerank"
)

// A fused list shorter than the floor is not sent to the reranker at all.
//
// Reranking is billed per passage twice (query x documents, then document
// tokens), so reordering a handful of rows costs money and changes nothing a
// reader notices. The skip must be a real skip: no request, no degradation
// warning, and fused order kept.
func TestRerankSkipsAShortFusedList(t *testing.T) {
	fused := shortFused(rerankMinimumCandidates - 1)
	fake := &rerank.Fake{}
	svc := &Service{
		store:   &textStub{text: "a passage"},
		options: Settings{Reranker: fake, RerankCandidates: 40, RerankTimeout: time.Second},
	}

	out, reranked, degraded, err := svc.rerankFused(context.Background(), "q", fused)
	if err != nil {
		t.Fatal(err)
	}
	if fake.Calls != 0 {
		t.Fatalf("the reranker was called %d times for a short list", fake.Calls)
	}
	if reranked || degraded {
		t.Fatalf("reranked=%v degraded=%v, want both false", reranked, degraded)
	}
	if len(out) != len(fused) {
		t.Fatalf("length %d, want %d", len(out), len(fused))
	}
	for i := range out {
		if out[i].ChunkID != fused[i].ChunkID {
			t.Fatal("the short list was reordered")
		}
	}
}

// At the floor the reranker is used, so the skip is a threshold and not an
// accidental dead path.
func TestRerankUsesTheFloorAndAbove(t *testing.T) {
	fused := shortFused(rerankMinimumCandidates)
	fake := &rerank.Fake{}
	svc := &Service{
		store:   &textStub{text: "a passage"},
		options: Settings{Reranker: fake, RerankCandidates: 40, RerankTimeout: time.Second},
	}

	if _, _, _, err := svc.rerankFused(context.Background(), "q", fused); err != nil {
		t.Fatal(err)
	}
	if fake.Calls != 1 {
		t.Fatalf("reranker calls = %d, want 1 at the floor", fake.Calls)
	}
}

func shortFused(n int) []Fused {
	out := make([]Fused, n)
	for i := range out {
		out[i] = Fused{ChunkID: int64(i + 1), Score: 1 / float64(i+1)}
	}
	return out
}

// textStub answers only the passage lookup the reranker needs.
type textStub struct {
	text string
}

func (s *textStub) ListChunkTexts(_ context.Context, ids []int64) ([]store.ChunkText, error) {
	out := make([]store.ChunkText, len(ids))
	for i, id := range ids {
		out[i] = store.ChunkText{ID: id, Text: s.text}
	}
	return out, nil
}

func (s *textStub) ActiveEmbeddingSet(context.Context) (store.EmbeddingSet, error) {
	return store.EmbeddingSet{}, nil
}
func (s *textStub) SearchBM25Filtered(context.Context, string, store.Filter, int) ([]store.CandidateRow, error) {
	return nil, nil
}
func (s *textStub) SearchCosineFiltered(context.Context, int64, pgvector.HalfVector, store.Filter, int) ([]store.CandidateRow, error) {
	return nil, nil
}
func (s *textStub) GetReadingChunk(context.Context, int64) (store.ReadingChunk, error) {
	return store.ReadingChunk{}, nil
}
func (s *textStub) ListReadingSections(context.Context, int64) ([]store.ReadingSection, error) {
	return nil, nil
}
func (s *textStub) ListReadingSegments(context.Context, int64) ([]store.ReadingSegment, error) {
	return nil, nil
}
func (s *textStub) GetDocumentMeta(context.Context, int64) (store.DocumentMeta, error) {
	return store.DocumentMeta{}, nil
}
func (s *textStub) CountDocuments(context.Context) (int64, error) { return 0, nil }
func (s *textStub) FacetTopics(context.Context) ([]store.TopicFacet, error) {
	return nil, nil
}
func (s *textStub) FacetSources(context.Context) ([]store.SourceFacet, error) {
	return nil, nil
}
func (s *textStub) FacetKinds(context.Context) ([]store.KindFacet, error) {
	return nil, nil
}
func (s *textStub) FacetMonths(context.Context) ([]store.MonthFacet, error) {
	return nil, nil
}
