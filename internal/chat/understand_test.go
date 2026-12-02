package chat

import (
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/commoddity/tributary/internal/model"
	"github.com/commoddity/tributary/internal/search"
)

func TestShouldSkipUnderstand(t *testing.T) {
	if !ShouldSkipUnderstand("why run") {
		t.Fatal("expected skip")
	}
	if ShouldSkipUnderstand("longer question here") {
		t.Fatal("expected call")
	}
}

func TestUnderstand_shortSkips(t *testing.T) {
	chain := &model.Chain{
		Utility: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{Text: `{"rewrites":["x"]}`}}, nil)}}},
	}
	got := Understand(context.Background(), chain, "sys", "why run", "v1", slog.Default())
	if len(got.Rewrites) != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestUnderstand_jsonSuccess(t *testing.T) {
	chain := &model.Chain{
		Utility: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: `{"rewrites":["a","b"],"filters":{"topics":["sample"]}}`, Provider: "p", Model: "m"},
		}, nil)}}},
		Recorder: &model.MemRecorder{},
	}
	got := Understand(context.Background(), chain, "sys", strings.Repeat("x", 8), "v1", slog.Default())
	if len(got.Rewrites) != 2 || got.Filters.Topics[0] != "sample" {
		t.Fatalf("%+v", got)
	}
}

func TestUnderstand_badJSON(t *testing.T) {
	chain := &model.Chain{
		Utility: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{Text: "not-json"}}, nil)}}},
	}
	got := Understand(context.Background(), chain, "sys", strings.Repeat("q", 10), "v1", slog.Default())
	if len(got.Rewrites) != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestMergeFilters(t *testing.T) {
	base := search.SearchRequest{Query: "x", Language: "en"}
	got := MergeFilters(base, UnderstandFilters{Topics: []string{"a"}})
	if got.Language != "en" || got.Topics[0] != "a" {
		t.Fatalf("%+v", got)
	}
}
