package chat

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/model"
	"github.com/commoddity/tributary/internal/reading"
	"github.com/commoddity/tributary/internal/search"
)

func TestEngine_citedAnswer(t *testing.T) {
	text := `Alpha bravo delta. See [1] "Alpha bravo delta."`
	runEngineTest(t, text, func(events []Event) {
		if last(events).Type != EventDone {
			t.Fatalf("events=%+v", events)
		}
		var cites int
		for _, e := range events {
			if e.Type == EventCitation {
				cites++
			}
		}
		if cites != 1 {
			t.Fatalf("cites=%d", cites)
		}
	})
}

func TestEngine_providerFallback(t *testing.T) {
	rec := &model.MemRecorder{}
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{{
				ChunkIDs: []int64{10}, Score: 1, DocumentID: 1, Title: "Doc",
				Kind: contract.KindArticle, Source: "src",
			}}}, nil
		},
		ExpandFn: func(context.Context, int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: 10, Text: "Alpha bravo delta."}, nil
		},
	}
	chat := &model.Chain{
		Utility: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: `{"rewrites":[]}`},
		}, rec)}}},
		Chat: []model.Hop{
			{Provider: "a", Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{Err: fmt.Errorf("502")}}, nil)}},
			{Provider: "b", Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{
				Text: `Answer [1] "Alpha bravo delta."`, Provider: "b", Model: "m",
			}}, nil)}},
		},
		Recorder: rec,
	}
	eng := NewEngine(fake, chat, nil, 4)
	var warned bool
	if err := eng.Answer(context.Background(), "question long enough", search.SearchRequest{}, func(e Event) error {
		if e.Type == EventWarning && e.Message == "provider_fallback" {
			warned = true
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !warned {
		t.Fatal("missing provider_fallback warning")
	}
}

func TestEngine_notCovered(t *testing.T) {
	runEngineTest(t, `Wrong [1] "no match here."`, func(events []Event) {
		var body strings.Builder
		var cites int
		for _, e := range events {
			if e.Type == EventToken {
				body.WriteString(e.Text)
			}
			if e.Type == EventCitation {
				cites++
			}
		}
		if cites != 0 {
			t.Fatalf("cites=%d", cites)
		}
		if !strings.Contains(body.String(), NotCoveredAnswer) {
			t.Fatalf("body=%q", body.String())
		}
	})
}

func TestEngine_toolExpandThenAnswer(t *testing.T) {
	rec := &model.MemRecorder{}
	var expanded bool
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{{
				ChunkIDs: []int64{10}, Score: 1, DocumentID: 1, Title: "Doc",
				Kind: contract.KindArticle, Source: "src",
			}}}, nil
		},
		ExpandFn: func(_ context.Context, id int64) (reading.Unit, error) {
			expanded = true
			return reading.Unit{ChunkID: id, Text: "Alpha bravo delta."}, nil
		},
	}
	chat := &model.Chain{
		Utility: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: `{"rewrites":[]}`},
		}, rec)}}},
		Chat: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{ToolCalls: []model.ToolCall{{Name: model.ToolExpand, Arguments: `{"chunk_id":10}`}}},
			{Text: `Answer [1] "Alpha bravo delta."`, Provider: "p", Model: "m"},
		}, rec)}}},
		Recorder: rec,
	}
	eng := NewEngine(fake, chat, nil, 4)
	var readPhase bool
	if err := eng.Answer(context.Background(), "question long enough", search.SearchRequest{}, func(e Event) error {
		if e.Type == EventStatus && e.Phase == StatusReading {
			readPhase = true
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !expanded || !readPhase {
		t.Fatalf("expanded=%v readPhase=%v", expanded, readPhase)
	}
}

func TestEngine_shortSkipsUnderstand(t *testing.T) {
	rec := &model.MemRecorder{}
	fake := &search.FakeRetriever{SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
		return search.SearchResponse{Hits: []search.Hit{{ChunkIDs: []int64{1}, Score: 1, DocumentID: 1, Title: "T"}}}, nil
	}, ExpandFn: func(context.Context, int64) (reading.Unit, error) {
		return reading.Unit{ChunkID: 1, Text: "Alpha bravo delta."}, nil
	}}
	utility := model.NewFake([]model.FakeStep{{Text: `{"rewrites":["should-not-use"]}`}}, rec)
	chat := model.NewFake([]model.FakeStep{{Text: `Answer [1] "Alpha bravo delta."`, Provider: "p", Model: "m"}}, rec)
	eng := NewEngine(fake, &model.Chain{
		Utility:  []model.Hop{{Caller: model.FakeCaller{Fake: utility}}},
		Chat:     []model.Hop{{Caller: model.FakeCaller{Fake: chat}}},
		Recorder: rec,
	}, nil, 4)
	_ = eng.Answer(context.Background(), "why run", search.SearchRequest{}, func(Event) error { return nil })
	for _, r := range rec.Records {
		if r.Role == model.RoleUtility {
			t.Fatal("utility called")
		}
	}
}

// TestEngine_retriesUnfilteredWhenFiltersFindNothing is the regression for a
// false abstention.
//
// The understand step can emit a filter that excludes every document — a kind or
// topic that does not exist in this corpus. Search then returns nothing, the
// engine abstains, and the reader is told the corpus does not cover a question it
// covers well. A model filter is an optimisation, so an empty filtered result
// retries once without it.
func TestEngine_retriesUnfilteredWhenFiltersFindNothing(t *testing.T) {
	var filtered, unfiltered int
	fake := &search.FakeRetriever{
		SearchFn: func(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
			if len(req.Kinds) > 0 || len(req.Topics) > 0 {
				filtered++
				return search.SearchResponse{}, nil
			}
			unfiltered++
			return search.SearchResponse{Hits: []search.Hit{{
				ChunkIDs: []int64{10}, Score: 1, DocumentID: 1, Title: "Doc",
				Kind: contract.KindArticle, Source: "src",
			}}}, nil
		},
		ExpandFn: func(context.Context, int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: 10, Text: "Alpha bravo delta."}, nil
		},
	}
	rec := &model.MemRecorder{}
	chain := &model.Chain{
		Utility: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: `{"rewrites":[],"filters":{"kinds":["book"]}}`},
		}, rec)}}},
		Chat: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{
			Text: `Alpha bravo delta is the claim [1].`, Provider: "p", Model: "m",
		}}, rec)}}},
		Recorder: rec,
	}
	eng := NewEngine(fake, chain, nil, 12)
	var got []Event
	err := eng.Answer(t.Context(), "a question long enough to run understand", search.SearchRequest{},
		func(ev Event) error { got = append(got, ev); return nil })
	if err != nil {
		t.Fatalf("Answer: %v", err)
	}
	if filtered == 0 {
		t.Fatal("the filtered search never ran, so the retry was not exercised")
	}
	if unfiltered == 0 {
		t.Fatal("an empty filtered result must retry unfiltered")
	}
	if last(got).Type != EventDone {
		t.Fatalf("no done event: %+v", got)
	}
}

func runEngineTest(t *testing.T, answer string, check func([]Event)) {
	t.Helper()
	rec := &model.MemRecorder{}
	fake := &search.FakeRetriever{
		SearchFn: func(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{{
				ChunkIDs: []int64{10}, Score: 1, DocumentID: 1, Title: "Doc",
				Kind: contract.KindArticle, Source: "src",
			}}}, nil
		},
		ExpandFn: func(context.Context, int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: 10, Text: "Alpha bravo delta."}, nil
		},
	}
	chat := &model.Chain{
		Utility: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: `{"rewrites":[]}`},
		}, rec)}}},
		Chat: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: answer, Provider: "prov", Model: "mod"},
		}, rec)}}},
		Recorder: rec,
	}
	eng := NewEngine(fake, chat, nil, 4)
	var evs []Event
	if err := eng.Answer(context.Background(), "question long enough", search.SearchRequest{}, func(e Event) error {
		evs = append(evs, e)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	check(evs)
	if len(rec.Records) == 0 {
		t.Fatal("no usage")
	}
}

func last(events []Event) Event {
	if len(events) == 0 {
		return Event{}
	}
	return events[len(events)-1]
}
