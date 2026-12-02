package chat

import (
	"context"
	"testing"

	"github.com/commoddity/tributary/internal/api"
	"github.com/commoddity/tributary/internal/reading"
	"github.com/commoddity/tributary/internal/search"
)

func TestInitialRetrieve_merge(t *testing.T) {
	seq := 0
	fake := &api.FakeRetriever{SearchFn: func(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
		seq++
		return search.SearchResponse{Hits: []search.Hit{{
			ChunkIDs: []int64{int64(seq)},
			Score:    float64(seq),
		}}}, nil
	}, ExpandFn: func(_ context.Context, id int64) (reading.Unit, error) {
		return reading.Unit{Text: "body"}, nil
	}}
	got, err := InitialRetrieve(context.Background(), fake, "question", []string{"a", "b"}, search.SearchRequest{}, 2)
	if err != nil || len(got) != 2 {
		t.Fatalf("len=%d err=%v", len(got), err)
	}
}

func TestToolBudget_cap(t *testing.T) {
	b := ToolBudget{Max: 4}
	for range 5 {
		if b.Allowed() {
			b.Mark()
		}
	}
	if b.Used != 4 {
		t.Fatalf("used=%d", b.Used)
	}
}
