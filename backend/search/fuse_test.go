package search

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestFuse(t *testing.T) {
	tests := []struct {
		name    string
		k       int
		bm25    []Candidate
		vector  []Candidate
		wantIDs []int64
		want    []float64
		wantErr bool
	}{
		{
			name:    "bm25 rank 1 only",
			k:       60,
			bm25:    []Candidate{{ChunkID: 1}},
			wantIDs: []int64{1},
			want:    []float64{1.0 / 61},
		},
		{
			name:    "both lists rank 1",
			k:       60,
			bm25:    []Candidate{{ChunkID: 7}},
			vector:  []Candidate{{ChunkID: 7}},
			wantIDs: []int64{7},
			want:    []float64{2.0 / 61},
		},
		{
			name:    "equal scores sort lower chunk id first",
			k:       60,
			bm25:    []Candidate{{ChunkID: 20}},
			vector:  []Candidate{{ChunkID: 3}},
			wantIDs: []int64{3, 20},
			want:    []float64{1.0 / 61, 1.0 / 61},
		},
		{
			name:    "vector-only chunk is kept",
			k:       60,
			bm25:    []Candidate{{ChunkID: 1}},
			vector:  []Candidate{{ChunkID: 9}},
			wantIDs: []int64{1, 9},
			want:    []float64{1.0 / 61, 1.0 / 61},
		},
		{
			name:    "empty bm25 returns the vector list",
			k:       60,
			vector:  []Candidate{{ChunkID: 4}, {ChunkID: 5}},
			wantIDs: []int64{4, 5},
			want:    []float64{1.0 / 61, 1.0 / 62},
		},
		{name: "k below 1", k: 0, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Fuse(tt.k, tt.bm25, tt.vector)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Fuse: %v", err)
			}
			if len(got) != len(tt.wantIDs) {
				t.Fatalf("len %d, want %d", len(got), len(tt.wantIDs))
			}
			for i := range got {
				if got[i].ChunkID != tt.wantIDs[i] || got[i].Score != tt.want[i] {
					t.Fatalf("got id %d score %v, want id %d score %v", got[i].ChunkID, got[i].Score, tt.wantIDs[i], tt.want[i])
				}
			}
		})
	}
}

func TestAlnumCount(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{in: "a-b", want: 2},
		{in: "ab1", want: 3},
		{in: "a b!", want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := AlnumCount(tt.in); got != tt.want {
				t.Fatalf("AlnumCount(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	after := time.Date(2020, 2, 1, 0, 0, 0, 0, time.UTC)
	before := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	topics := make([]string, 33)
	for i := range topics {
		topics[i] = strings.Repeat("a", i+1)
	}
	tests := []struct {
		name string
		req  SearchRequest
		max  int
	}{
		{name: "empty query", req: SearchRequest{Query: "   "}, max: 2000},
		{name: "query over max", req: SearchRequest{Query: strings.Repeat("a", 2001)}, max: 2000},
		{name: "kind nope", req: SearchRequest{Query: "birds", Kinds: []string{"nope"}}, max: 2000},
		{name: "topic bad", req: SearchRequest{Query: "birds", Topics: []string{"Bad"}}, max: 2000},
		{name: "duplicate topic", req: SearchRequest{Query: "birds", Topics: []string{"essay", "essay"}}, max: 2000},
		{name: "too many topics", req: SearchRequest{Query: "birds", Topics: topics}, max: 2000},
		{name: "inverted dates", req: SearchRequest{Query: "birds", PublishedAfter: &after, PublishedBefore: &before}, max: 2000},
		{name: "document id 0", req: SearchRequest{Query: "birds", DocumentIDs: []int64{0}}, max: 2000},
		{name: "excluded document id 0", req: SearchRequest{Query: "birds", ExcludeDocumentIDs: []int64{0}}, max: 2000},
		{name: "too many excluded document ids", req: SearchRequest{Query: "birds", ExcludeDocumentIDs: make([]int64, 101)}, max: 2000},
		{name: "bad language", req: SearchRequest{Query: "birds", Language: "not-a-language"}, max: 2000},
		{name: "empty source", req: SearchRequest{Query: "birds", Sources: []string{""}}, max: 2000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Validate(tt.req, tt.max)
			if err == nil {
				t.Fatal("expected error")
			}
			var se *Error
			if !errors.As(err, &se) {
				t.Fatalf("error %T is not *Error", err)
			}
		})
	}
}

func TestDiversify(t *testing.T) {
	t.Run("document cap", func(t *testing.T) {
		in := []Fused{
			fusedChunk(1, 10, 4, 0, "p", "s"),
			fusedChunk(2, 10, 3, 2, "p", "s"),
			fusedChunk(3, 10, 2, 4, "p", "s"),
			fusedChunk(4, 10, 1, 6, "p", "s"),
		}
		got := Diversify(in, 12, 3, 4)
		if len(got) != 3 {
			t.Fatalf("len %d, want 3", len(got))
		}
	})
	t.Run("source cap", func(t *testing.T) {
		in := []Fused{
			fusedChunk(1, 1, 5, 0, "p", "src"),
			fusedChunk(2, 2, 4, 0, "p", "src"),
			fusedChunk(3, 3, 3, 0, "p", "src"),
			fusedChunk(4, 4, 2, 0, "p", "src"),
			fusedChunk(5, 5, 1, 0, "p", "src"),
		}
		got := Diversify(in, 12, 3, 4)
		if len(got) != 4 {
			t.Fatalf("len %d, want 4", len(got))
		}
	})
	t.Run("adjacent merge", func(t *testing.T) {
		start0, end0 := 0, 10
		start1, end1 := 10, 25
		hi := fusedChunk(2, 9, 0.9, 1, "p", "s")
		hi.StartChar, hi.EndChar = &start1, &end1
		hi.SectionPath = []string{"B"}
		lo := fusedChunk(1, 9, 0.2, 0, "p", "s")
		lo.StartChar, lo.EndChar = &start0, &end0
		lo.SectionPath = []string{"A"}
		mid := fusedChunk(3, 8, 0.5, 0, "q", "other")
		got := Diversify([]Fused{lo, mid, hi}, 12, 3, 4)
		if len(got) != 2 {
			t.Fatalf("len %d, want 2", len(got))
		}
		if got[0].DocumentID != 8 || got[1].DocumentID != 9 {
			t.Fatalf("order %+v", got)
		}
		hit := got[1]
		if hit.Score != 0.9 || len(hit.ChunkIDs) != 2 || hit.ChunkIDs[0] != 1 || hit.ChunkIDs[1] != 2 {
			t.Fatalf("hit %+v", hit)
		}
		if hit.StartChar == nil || *hit.StartChar != 0 || hit.EndChar == nil || *hit.EndChar != 25 {
			t.Fatalf("locator start/end %+v %+v", hit.StartChar, hit.EndChar)
		}
		if len(hit.SectionPath) != 1 || hit.SectionPath[0] != "A" {
			t.Fatalf("section path %v", hit.SectionPath)
		}
		if hit.RankSources.Rerank != nil || hit.Warnings == nil || len(hit.Warnings) != 0 {
			t.Fatalf("rerank %v warnings %#v", hit.RankSources.Rerank, hit.Warnings)
		}
	})
	t.Run("merged hit keeps winner rerank", func(t *testing.T) {
		earlier := fusedChunk(1, 9, 0.2, 0, "p", "s")
		later := fusedChunk(2, 9, 0.9, 1, "p", "s")
		later.RankSources.Rerank = &Rank{Rank: 1, Score: 0.9}
		got := Diversify([]Fused{earlier, later}, 12, 3, 4)
		if len(got) != 1 || got[0].RankSources.Rerank != later.RankSources.Rerank {
			t.Fatalf("rerank %+v, want %+v", got, later.RankSources.Rerank)
		}
	})
	t.Run("nonadjacent stay split", func(t *testing.T) {
		a := fusedChunk(1, 9, 0.4, 0, "p", "s")
		b := fusedChunk(2, 9, 0.3, 2, "p", "s")
		got := Diversify([]Fused{a, b}, 12, 3, 4)
		if len(got) != 2 {
			t.Fatalf("len %d, want 2", len(got))
		}
	})
	t.Run("order follows input", func(t *testing.T) {
		in := []Fused{
			fusedChunk(30, 30, 3, 0, "p", "a"),
			fusedChunk(10, 10, 2, 0, "p", "b"),
			fusedChunk(20, 20, 1, 0, "p", "c"),
		}
		got := Diversify(in, 12, 3, 4)
		want := []int64{30, 10, 20}
		if len(got) != len(want) {
			t.Fatalf("len %d", len(got))
		}
		for i := range got {
			if got[i].ChunkIDs[0] != want[i] {
				t.Fatalf("order %v", got)
			}
		}
	})
}

func fusedChunk(id, doc int64, score float64, ordinal int, provider, source string) Fused {
	return Fused{
		ChunkID: id, DocumentID: doc, Score: score, Ordinal: ordinal,
		Provider: provider, Source: source,
	}
}
