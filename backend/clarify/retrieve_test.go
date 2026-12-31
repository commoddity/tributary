package clarify

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
)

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
	if err != nil || len(got.Passages) != 1 {
		t.Fatalf("len=%d err=%v", len(got.Passages), err)
	}
	if calls != 1 {
		t.Fatalf("searches = %d, want one", calls)
	}
}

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
			if len(got.Passages) != tt.wantPassages {
				t.Fatalf("passages = %d, want %d", len(got.Passages), tt.wantPassages)
			}
			for i, want := range tt.wantTexts {
				if got.Passages[i].Text != want {
					t.Fatalf("passage %d = %q, want %q", i, got.Passages[i].Text, want)
				}
			}
			clipped := map[string]bool{}
			for _, p := range got.Passages {
				if p.Truncated {
					clipped[p.Text] = true
				}
			}
			for _, want := range tt.wantClipped {
				if !clipped[want] {
					t.Fatalf("passage %q should be marked truncated", want)
				}
			}
			if got.Selection.Unit != SelectionUnitSection {
				t.Fatalf("unit = %q, want %q for a corpus answer expanded from sections",
					got.Selection.Unit, SelectionUnitSection)
			}
		})
	}
}

func TestInitialRetrieve_dedupesSection(t *testing.T) {
	fake := &search.FakeRetriever{
		SearchFn: func(_ context.Context, _ search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{
				{ChunkIDs: []int64{11}, Score: 3},
				{ChunkIDs: []int64{12}, Score: 2},
				{ChunkIDs: []int64{13}, Score: 1},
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
	if len(got.Passages) != 2 {
		t.Fatalf("passages = %d, want 2 (one per section)", len(got.Passages))
	}
	if got.Passages[0].Text != "body of First" || got.Passages[1].Text != "body of Second" {
		t.Fatalf("passages = %q, %q", got.Passages[0].Text, got.Passages[1].Text)
	}
}

func TestClarifyWithoutChunkTextsCollapsesToAFewPassages(t *testing.T) {
	const citedCount = 48
	sources := make([]report.Source, 0, citedCount)
	for i := int64(1); i <= citedCount; i++ {
		sources = append(sources, report.Source{ChunkID: i, DocumentID: 7, Title: "A Work"})
	}
	huge := bodyOfWords(200_000)
	window := bodyOfWords(4_000)
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{}}, nil
		},
		ExpandWholeFn: func(_ context.Context, id int64) (reading.Unit, int, error) {
			return reading.Unit{ChunkID: id, Text: huge}, 200_000, nil
		},
		ExpandFn: func(_ context.Context, id int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: id, Text: window, Truncated: true}, nil
		},
	}
	eng := NewEngine(fake, nil, nil, 12)
	eng.Budget = reading.Budget{Tokens: 16_000, MinPassages: 3}

	got, err := eng.Gather(t.Context(), "what does the chapter argue", sources, []int64{7})
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	if len(got.Passages) > 4 {
		t.Fatalf("passages = %d, want the four a whole-section expansion can afford", len(got.Passages))
	}
	if got.Selection.Omitted == 0 {
		t.Fatalf("selection = %+v, want the omitted count the old behaviour hid", got.Selection)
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

func bodyOfWords(n int) string {
	const filler = "alpha bravo charlie delta echo foxtrot "
	var b strings.Builder
	for b.Len() < n*6 {
		b.WriteString(filler)
	}
	return b.String()
}

func TestClarifySuppliesCitedChunksWithinBudget(t *testing.T) {
	const citedCount = 48
	texts := make(map[int64]string, citedCount)
	sources := make([]report.Source, 0, citedCount)
	for i := int64(1); i <= citedCount; i++ {
		texts[i] = bodyOfWords(200)
		sources = append(sources, report.Source{
			ChunkID: i, DocumentID: 7, Title: "A Work",
			Locator: reading.Locator{DocumentID: 7, SectionPath: []string{"One Enormous Chapter"}},
		})
	}
	huge := bodyOfWords(200_000)
	window := bodyOfWords(4_000)
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{}}, nil
		},
		ExpandWholeFn: func(_ context.Context, id int64) (reading.Unit, int, error) {
			return reading.Unit{ChunkID: id, Text: huge}, 200_000, nil
		},
		ExpandFn: func(_ context.Context, id int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: id, Text: window, Truncated: true}, nil
		},
	}
	eng := NewEngine(fake, nil, nil, 12)
	eng.Budget = reading.Budget{Tokens: 16_000, MinPassages: 3}
	eng.ForceUnit = SelectionUnitChunk
	eng.ChunkTexts = func(context.Context, []int64) (map[int64]string, error) {
		return texts, nil
	}

	got, err := eng.Gather(t.Context(), "what does the chapter argue", sources, []int64{7})
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	if len(got.Passages) != citedCount {
		t.Fatalf("passages = %d of %d cited, want all of them", len(got.Passages), citedCount)
	}
	if got.Selection.Supplied != citedCount || got.Selection.Omitted != 0 {
		t.Fatalf("selection = %+v, want %d supplied and none omitted", got.Selection, citedCount)
	}
	for _, p := range got.Passages {
		if want := texts[p.Unit.ChunkID]; p.Text != want {
			t.Fatalf("chunk %d supplied %d characters, want its own %d-character body",
				p.Unit.ChunkID, len(p.Text), len(want))
		}
	}
}

func TestClarifyKeepsTheNamedCitedPassagesAndReportsTheRestOmitted(t *testing.T) {
	const citedCount = 60
	texts := make(map[int64]string, citedCount)
	sources := make([]report.Source, 0, citedCount)
	for i := int64(1); i <= citedCount; i++ {
		body := bodyOfWords(400)
		if i == 55 || i == 58 {
			body += " the syndicalist federation question"
		}
		texts[i] = body
		sources = append(sources, report.Source{
			ChunkID: i, DocumentID: 7, Title: "A Work",
			Locator: reading.Locator{DocumentID: 7, SectionPath: []string{"One Enormous Chapter"}},
		})
	}
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{}}, nil
		},
	}
	eng := NewEngine(fake, nil, nil, 12)
	eng.Budget = reading.Budget{Tokens: 16_000, MinPassages: 3}
	eng.ForceUnit = SelectionUnitChunk
	eng.ChunkTexts = func(context.Context, []int64) (map[int64]string, error) {
		return texts, nil
	}

	got, err := eng.Gather(t.Context(), "what did the syndicalist federation argue", sources, []int64{7})
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	if got.Selection.ReportCited != citedCount {
		t.Fatalf("report_cited = %d, want %d", got.Selection.ReportCited, citedCount)
	}
	if got.Selection.Omitted == 0 {
		t.Fatalf("selection = %+v, want the passages over the budget counted as omitted", got.Selection)
	}
	if got.Selection.ReportSupplied != len(got.Passages) {
		t.Fatalf("report_supplied = %d, want %d supplied passages", got.Selection.ReportSupplied, len(got.Passages))
	}
	supplied := make(map[int64]bool, len(got.Passages))
	for _, p := range got.Passages {
		supplied[p.Unit.ChunkID] = true
	}
	for _, id := range []int64{55, 58} {
		if !supplied[id] {
			t.Fatalf("chunk %d names the question's terms but was not supplied", id)
		}
	}
	if got.Selection.Unit != SelectionUnitChunk {
		t.Fatalf("unit = %q, want %q", got.Selection.Unit, SelectionUnitChunk)
	}
}

func TestClarifyForcedSectionUnitExpandsTheCitedChunk(t *testing.T) {
	const citedCount = 12
	texts := make(map[int64]string, citedCount)
	sources := make([]report.Source, 0, citedCount)
	for i := int64(1); i <= citedCount; i++ {
		texts[i] = bodyOfWords(200)
		sources = append(sources, report.Source{
			ChunkID: i, DocumentID: 7, Title: "A Work",
			Locator: reading.Locator{DocumentID: 7, SectionPath: []string{"Chapter One"}},
		})
	}
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{}}, nil
		},
		ExpandWholeFn: func(_ context.Context, id int64) (reading.Unit, int, error) {
			return reading.Unit{ChunkID: id, Text: "whole section " + itoa(id)}, 10, nil
		},
	}
	eng := NewEngine(fake, nil, nil, 12)
	eng.Budget = reading.Budget{Tokens: 16_000, MinPassages: 3}
	eng.ForceUnit = SelectionUnitSection
	eng.ChunkTexts = func(context.Context, []int64) (map[int64]string, error) {
		return texts, nil
	}

	got, err := eng.Gather(t.Context(), "what does the chapter argue", sources, []int64{7})
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	if got.Selection.Unit != SelectionUnitSection {
		t.Fatalf("unit = %q, want %q when the operator forces the section arm",
			got.Selection.Unit, SelectionUnitSection)
	}
	if len(got.Passages) == 0 {
		t.Fatal("no passages supplied")
	}
	if body := texts[got.Passages[0].Unit.ChunkID]; got.Passages[0].Text == body {
		t.Fatal("the forced section arm supplied the chunk body, so the two arms are the same")
	}
}

func TestARecordFollowUpReadsTheParentSectionByDefault(t *testing.T) {
	const citedCount = 4
	texts := make(map[int64]string, citedCount)
	sources := make([]report.Source, 0, citedCount)
	for i := int64(1); i <= citedCount; i++ {
		texts[i] = bodyOfWords(80)
		sources = append(sources, report.Source{
			ChunkID: i, DocumentID: 7, Title: "A Work",
			Locator: reading.Locator{DocumentID: 7, SectionPath: []string{"Chapter One"}},
		})
	}
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{}}, nil
		},
		ExpandWholeFn: func(_ context.Context, id int64) (reading.Unit, int, error) {
			return reading.Unit{ChunkID: id, Text: "whole chapter " + itoa(id)}, 10, nil
		},
	}
	eng := NewEngine(fake, nil, nil, 12)
	eng.Budget = reading.Budget{Tokens: 200_000, MinPassages: 3}
	eng.ChunkTexts = func(context.Context, []int64) (map[int64]string, error) {
		return texts, nil
	}

	got, err := eng.Gather(t.Context(), "what does the chapter argue", sources, []int64{7})
	if err != nil {
		t.Fatalf("Gather: %v", err)
	}
	if got.Selection.Unit != SelectionUnitSection {
		t.Fatalf("unit = %q, want %q: a record follow-up reads the parent section", got.Selection.Unit, SelectionUnitSection)
	}
	if len(got.Passages) == 0 {
		t.Fatal("no passages supplied")
	}
	if body := texts[got.Passages[0].Unit.ChunkID]; got.Passages[0].Text == body {
		t.Fatal("the default supplied the chunk body, so the measured section arm is not the default")
	}
}
