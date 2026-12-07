package chat

import (
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/search"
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
			{Text: `{"rewrites":["money form value","structural crisis capital"],"filters":{"topics":["sample"]}}`, Provider: "p", Model: "m"},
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

// The utility model writes filter values from the question's wording, not from
// the corpus's controlled vocabulary. A measured run answered with
// {"topics":["media framing","Cuba"]}: those are plausible subjects but not
// slugs, and passing them through made search return invalid_topic, which failed
// the whole answer. A model-authored filter must never be able to do that.
func TestMergeFiltersDropsUnusableValues(t *testing.T) {
	base := search.SearchRequest{Query: "x"}
	cases := []struct {
		name string
		in   UnderstandFilters
		want search.SearchRequest
	}{
		{
			name: "topic with a space is normalised to a slug",
			in:   UnderstandFilters{Topics: []string{"media framing"}},
			want: search.SearchRequest{Query: "x", Topics: []string{"media-framing"}},
		},
		{
			name: "already-valid slug is kept as written",
			in:   UnderstandFilters{Topics: []string{"deep-water"}},
			want: search.SearchRequest{Query: "x", Topics: []string{"deep-water"}},
		},
		{
			name: "duplicate topics collapse",
			in:   UnderstandFilters{Topics: []string{"Cuba", "cuba"}},
			want: search.SearchRequest{Query: "x", Topics: []string{"cuba"}},
		},
		{
			name: "a value that cannot be a slug is dropped, not passed on",
			in:   UnderstandFilters{Topics: []string{"???"}},
			want: search.SearchRequest{Query: "x"},
		},
		{
			name: "unknown kind is dropped",
			in:   UnderstandFilters{Kinds: []string{"news"}},
			want: search.SearchRequest{Query: "x"},
		},
		{
			name: "known kind is kept",
			in:   UnderstandFilters{Kinds: []string{"article"}},
			want: search.SearchRequest{Query: "x", Kinds: []string{"article"}},
		},
		{
			name: "unusable language is dropped",
			in:   UnderstandFilters{Language: "not a language!"},
			want: search.SearchRequest{Query: "x"},
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := MergeFilters(base, tt.in)
			if len(got.Topics) != len(tt.want.Topics) {
				t.Fatalf("topics = %v, want %v", got.Topics, tt.want.Topics)
			}
			for i := range got.Topics {
				if got.Topics[i] != tt.want.Topics[i] {
					t.Fatalf("topics = %v, want %v", got.Topics, tt.want.Topics)
				}
			}
			if len(got.Kinds) != len(tt.want.Kinds) {
				t.Fatalf("kinds = %v, want %v", got.Kinds, tt.want.Kinds)
			}
			if got.Language != tt.want.Language {
				t.Fatalf("language = %q, want %q", got.Language, tt.want.Language)
			}
			// The result must pass the same validation search applies.
			if _, err := search.Validate(got, 2000); err != nil {
				t.Fatalf("merged filters fail validation: %v", err)
			}
		})
	}
}
