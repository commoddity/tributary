package research

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

type answerModel struct {
	answers []model.GenerateResponse
	reqs    []model.GenerateRequest
}

func (m *answerModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	m.reqs = append(m.reqs, req)
	if len(m.reqs) <= len(m.answers) {
		return m.answers[len(m.reqs)-1], nil
	}
	return model.GenerateResponse{Text: "[]", FinishReason: "stop", Provider: "fake", Model: "fake"}, nil
}

func (m *answerModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

var salvagedAnswer = model.GenerateResponse{
	Text:         `[{"chunk_id": 31090, "quote": "The best of liberalism, arising from the nineteenth century, understood that capitalism g`,
	FinishReason: "length", Provider: "fake", Model: "fake",
	Usage: model.Usage{OutputTokens: 50, ReasoningTokens: 6_420},
}

func harvestOneTurn(t *testing.T, m model.Model, hits []search.Hit) (int, *evidenceMem) {
	t.Helper()
	mem := newEvidenceMem()
	deps := HarvestDeps{
		Retriever: &fakeRetriever{hits: hits}, Model: m, Loader: prompts.Loader{}, Store: mem,
	}
	plan := samplePlan()
	kept, _, err := harvestOne(context.Background(),
		store.ResearchJob{ID: uuidMust(t), Question: "q"}, plan, plan.SubQuestions[0],
		"", nil, deps, HarvestConfig{MaxToolCalls: 1, Concurrency: 1})
	if err != nil {
		t.Fatalf("harvest: %v", err)
	}
	return kept, mem
}

func twoHits() []search.Hit {
	return []search.Hit{
		{ChunkIDs: []int64{31090}, DocumentID: 1, Title: "The Liberal Tradition",
			Passage: "The best of liberalism, arising from the nineteenth century, understood that capitalism generates its own limits."},
		{ChunkIDs: []int64{31091}, DocumentID: 1, Title: "The Liberal Tradition",
			Passage: "Its legitimacy was never secured by argument alone."},
	}
}

func TestATruncatedShortlistStillReadsThePassageItNamed(t *testing.T) {
	fake := &answerModel{answers: []model.GenerateResponse{
		salvagedAnswer,
		{Text: `[{"chunk_id":31090,"quote":"understood that capitalism","note":"its self-limiting claim"}]`, FinishReason: "stop"},
	}}
	kept, mem := harvestOneTurn(t, fake, twoHits())
	if len(fake.reqs) != 2 {
		t.Fatalf("calls = %d, want the shortlist and one read: a cut-off answer that named a "+
			"passage must not fall back to the top hits or spend a retry", len(fake.reqs))
	}
	read := fake.reqs[1].Messages[0].Content
	if !strings.Contains(read, "[chunk 31090]") {
		t.Fatalf("the read did not carry the passage the truncated answer named:\n%s", read)
	}
	if strings.Contains(read, "[chunk 31091]") {
		t.Fatal("the read carried a passage the truncated answer did not name")
	}
	if kept != 1 || len(mem.saved) != 1 || mem.saved[0].ChunkID != 31090 {
		t.Fatalf("kept %d with %d rows saved; the salvaged passage did not reach the evidence table",
			kept, len(mem.saved))
	}
}

func TestTheShortlistAsksForShallowReasoningWithinItsBudget(t *testing.T) {
	fake := &answerModel{answers: []model.GenerateResponse{{Text: `[31090]`, FinishReason: "stop"}}}
	harvestOneTurn(t, fake, twoHits())
	req := fake.reqs[0]
	if req.ReasoningEffort != model.ReasoningEffortLow {
		t.Fatalf("the shortlist asked for reasoning %q; at %d output tokens the measured call "+
			"spent 6,420 thinking and had 50 left for the answer",
			req.ReasoningEffort, req.MaxTokens)
	}
	if !req.NoThinking {
		t.Fatal("the shortlist is an extractive call and must disable thinking")
	}
	if req.Temperature == nil || *req.Temperature != 0 {
		t.Fatalf("the shortlist temperature = %v, want 0", req.Temperature)
	}
	if want := shortlistTokens(len(req.Messages[0].Content)); req.MaxTokens != want {
		t.Fatalf("the shortlist used %d tokens, want the %d tokens its prompt sizes", req.MaxTokens, want)
	}
	if !req.AllowShort {
		t.Fatal("an empty shortlist is a valid answer for this call")
	}
}

func TestTheShortlistRetryRepeatsTheBudgetRatherThanDoublingIt(t *testing.T) {
	fake := &answerModel{answers: []model.GenerateResponse{
		{Text: "", FinishReason: "length", Usage: model.Usage{ReasoningTokens: 6_470}},
		{Text: `[31090]`, FinishReason: "stop"},
	}}
	harvestOneTurn(t, fake, twoHits())
	if len(fake.reqs) < 2 {
		t.Fatalf("calls = %d, want a retry for an answer consumed entirely by reasoning", len(fake.reqs))
	}
	if fake.reqs[1].MaxTokens != fake.reqs[0].MaxTokens {
		t.Fatalf("the retry asked for %d tokens against %d; with effort pinned low a larger "+
			"budget buys more thinking, not more answer",
			fake.reqs[1].MaxTokens, fake.reqs[0].MaxTokens)
	}
	if fake.reqs[1].ReasoningEffort != model.ReasoningEffortLow {
		t.Fatalf("the retry asked for reasoning %q", fake.reqs[1].ReasoningEffort)
	}
}

func TestACompleteShortlistParsesAsBefore(t *testing.T) {
	fake := &answerModel{answers: []model.GenerateResponse{{Text: `[31090, 31091]`, FinishReason: "stop"}}}
	harvestOneTurn(t, fake, twoHits())
	if len(fake.reqs) != 2 {
		t.Fatalf("calls = %d, want the shortlist and one read", len(fake.reqs))
	}
	read := fake.reqs[1].Messages[0].Content
	for _, want := range []string{"[chunk 31090]", "[chunk 31091]"} {
		if !strings.Contains(read, want) {
			t.Fatalf("the read is missing %s:\n%s", want, read)
		}
	}
}

func TestParseChunkIDsRecoversTheLoggedAnswer(t *testing.T) {
	logged := `[{"chunk_id": 31090, "quote": "The best of liberalism, arising from the nineteenth century, understood that capitalism g`
	visible := map[int64]search.Hit{31090: {ChunkIDs: []int64{31090}, Title: "The Liberal Tradition"}}
	got := parseChunkIDs(logged, visible)
	if len(got) != 1 || got[0].ChunkIDs[0] != 31090 {
		t.Fatalf("got %+v, want the one passage the answer named", got)
	}
}

func TestChunkIDsInReadsOnlyCompleteIDs(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want []int64
	}{
		{"a number cut mid-digit", `[31090, 310`, []int64{31090}},
		{"a number followed by a stray letter", `[3109x`, nil},
		{"numbers separated by nothing legal", `[31090 31091]`, []int64{31090}},
		{"an id nested in a value object", `[{"chunk_id": 7, "quote": "x", "meta": {"chunk_id": 8}}]`, []int64{7}},
		{"an array inside the array", `[[7], 8]`, []int64{8}},
		{"an object with no id", `[{"quote": "no id"}, 8]`, []int64{8}},
		{"a quoted id", `["7", 8]`, []int64{8}},
		{"no array at all", `nothing here`, nil},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := chunkIDsIn(tt.raw); !slices.Equal(got, tt.want) {
				t.Fatalf("chunkIDsIn(%q) = %v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}

func TestParseChunkIDsKeepsOnlyIDsTheSearchReturned(t *testing.T) {
	visible := map[int64]search.Hit{
		7: {ChunkIDs: []int64{7}, Title: "Seven"}, 8: {ChunkIDs: []int64{8}, Title: "Eight"},
		31: {ChunkIDs: []int64{31}, Title: "Thirty-one"}, 31090: {ChunkIDs: []int64{31090}},
		3109: {ChunkIDs: []int64{3109}},
	}
	cases := []struct {
		name string
		raw  string
		want []int64
	}{
		{"a complete array", `[7, 8]`, []int64{7, 8}},
		{"an id the search never returned", `[999, 7]`, []int64{7}},
		{"a salvaged prefix", `[{"chunk_id": 7, "quote": "cut off here`, []int64{7}},
		{"a salvaged prefix naming an absent id", `[{"chunk_id": 999, "quo`, nil},
		{"a partial id at the cut", `[31090, 3109`, []int64{31090}},
		{"the empty answer", `[]`, nil},
		{"prose with no array", `none of these passages bear on the sub-question`, nil},
		{"a malformed object before a good id", `[{"quote": "no id here"}, 8]`, []int64{8}},
		{"trailing prose after the array", `[7] — the rest do not bear on it`, []int64{7}},
		{"more than one read can take", `[7, 8, 31, 31090, 3109]`, []int64{7, 8, 31, 31090}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := parseChunkIDs(tt.raw, visible)
			ids := make([]int64, 0, len(got))
			for _, hit := range got {
				ids = append(ids, hit.ChunkIDs[0])
			}
			if !slices.Equal(ids, tt.want) {
				t.Fatalf("parseChunkIDs(%q) = %v, want %v", tt.raw, ids, tt.want)
			}
		})
	}
}
