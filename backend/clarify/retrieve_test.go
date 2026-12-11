package clarify

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

// TestInitialRetrieve_oneSearch is the clarification contract: one search for the
// question, with no rewrite step and no filter overlay. The old engine searched the
// question plus up to three model rewrites; a follow-up is one question about one report.
func TestInitialRetrieve_merge(t *testing.T) {
	calls := 0
	fake := &search.FakeRetriever{SearchFn: func(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
		calls++
		return search.SearchResponse{Hits: []search.Hit{{
			ChunkIDs: []int64{1},
			Score:    1,
		}}}, nil
	}, ExpandFn: func(_ context.Context, id int64) (reading.Unit, error) {
		return reading.Unit{Text: "body"}, nil
	}}
	got, err := InitialRetrieve(context.Background(), fake, "question", search.SearchRequest{}, 2, reading.Budget{}, nil)
	if err != nil || len(got) != 1 {
		t.Fatalf("len=%d err=%v", len(got), err)
	}
	if calls != 1 {
		t.Fatalf("searches = %d, want one", calls)
	}
}

// TestInitialRetrieve_budget covers the rule that replaces a per-passage cap:
// spend is fixed, and the number of passages follows from how long the sections
// are. A short section costs little and many fit; a section too large for the
// whole allowance falls back to a marked window rather than being dropped.
func TestInitialRetrieve_budget(t *testing.T) {
	tests := []struct {
		name         string
		budget       reading.Budget
		sectionSizes map[int64]int
		wantPassages int
		wantTexts    []string
		wantClipped  []string
	}{
		{
			name:         "short sections all fit",
			budget:       reading.Budget{Tokens: 100, MinPassages: 1},
			sectionSizes: map[int64]int{1: 10, 2: 10, 3: 10, 4: 10},
			wantPassages: 4,
		},
		{
			name:         "a section over the whole budget becomes a marked window",
			budget:       reading.Budget{Tokens: 100, MinPassages: 1},
			sectionSizes: map[int64]int{1: 10, 2: 500, 3: 10},
			wantPassages: 3,
			wantTexts:    []string{"unit-1", "window-2", "unit-3"},
			wantClipped:  []string{"window-2"},
		},
		{
			name:         "the floor is taken even when the budget is spent",
			budget:       reading.Budget{Tokens: 100, MinPassages: 3},
			sectionSizes: map[int64]int{1: 90, 2: 90, 3: 90, 4: 1},
			wantPassages: 3,
		},
		{
			name:         "a zero budget leaves every section capped and taken",
			budget:       reading.Budget{},
			sectionSizes: map[int64]int{1: 10, 2: 10, 3: 10},
			wantPassages: 3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &search.FakeRetriever{
				SearchFn: func(_ context.Context, _ search.SearchRequest) (search.SearchResponse, error) {
					hits := make([]search.Hit, 0, len(tt.sectionSizes))
					for id := int64(1); id <= int64(len(tt.sectionSizes)); id++ {
						hits = append(hits, search.Hit{ChunkIDs: []int64{id}, Score: float64(100 - id)})
					}
					return search.SearchResponse{Hits: hits}, nil
				},
				ExpandWholeFn: func(_ context.Context, id int64) (reading.Unit, int, error) {
					return reading.Unit{Text: "unit-" + itoa(id)}, tt.sectionSizes[id], nil
				},
				ExpandFn: func(_ context.Context, id int64) (reading.Unit, error) {
					return reading.Unit{Text: "window-" + itoa(id)}, nil
				},
			}
			got, err := InitialRetrieve(t.Context(), fake, "question", search.SearchRequest{}, 12, tt.budget, nil)
			if err != nil {
				t.Fatalf("InitialRetrieve: %v", err)
			}
			if len(got) != tt.wantPassages {
				t.Fatalf("passages = %d, want %d", len(got), tt.wantPassages)
			}
			for i, want := range tt.wantTexts {
				if got[i].Text != want {
					t.Fatalf("passage %d = %q, want %q", i, got[i].Text, want)
				}
			}
			clipped := map[string]bool{}
			for _, p := range got {
				if p.Truncated {
					clipped[p.Text] = true
				}
			}
			for _, want := range tt.wantClipped {
				if !clipped[want] {
					t.Fatalf("passage %q should be marked truncated", want)
				}
			}
		})
	}
}

// TestInitialRetrieve_dedupesSection is the regression for one work being
// supplied twice.
//
// Two hits can land inside one section, and with a whole-section budget both
// expand to the identical text. The model then reads the same work as two
// sources and says so ("[2], duplicated as [3]"), while the citation list shows
// one work — and the second copy is paid for twice.
func TestInitialRetrieve_dedupesSection(t *testing.T) {
	fake := &search.FakeRetriever{
		SearchFn: func(_ context.Context, _ search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{
				{ChunkIDs: []int64{11}, Score: 3},
				{ChunkIDs: []int64{12}, Score: 2}, // same section as 11
				{ChunkIDs: []int64{13}, Score: 1}, // a different section
			}}, nil
		},
		ExpandWholeFn: func(_ context.Context, id int64) (reading.Unit, int, error) {
			section := "First"
			if id == 13 {
				section = "Second"
			}
			return reading.Unit{
				Text:    "body of " + section,
				Locator: reading.Locator{DocumentID: 7, SectionPath: []string{section}},
			}, 10, nil
		},
	}
	got, err := InitialRetrieve(t.Context(), fake, "question", search.SearchRequest{}, 12,
		reading.Budget{Tokens: 1000, MinPassages: 1}, nil)
	if err != nil {
		t.Fatalf("InitialRetrieve: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("passages = %d, want 2 (one per section)", len(got))
	}
	if got[0].Text != "body of First" || got[1].Text != "body of Second" {
		t.Fatalf("passages = %q, %q", got[0].Text, got[1].Text)
	}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
