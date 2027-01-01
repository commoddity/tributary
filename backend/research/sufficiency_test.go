package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

func suffHits() []search.Hit {
	return []search.Hit{
		{ChunkIDs: []int64{7}, DocumentID: 1, Title: "River Notes", Passage: "The river rises in spring."},
		{ChunkIDs: []int64{8}, DocumentID: 2, Title: "Other", Passage: "The flood follows the thaw."},
	}
}

func oneSubQuestionPlan() Plan {
	plan := samplePlan()
	plan.SubQuestions = plan.SubQuestions[:1]
	return plan
}

func TestParseReadAnswerAcceptsLegacyArrayAndObject(t *testing.T) {
	legacy := `[{"chunk_id":7,"quote":"rises in spring","note":"seasonal"}]`
	items, sufficient, reason, err := parseReadAnswer(legacy)
	if err != nil {
		t.Fatalf("legacy parse: %v", err)
	}
	if len(items) != 1 || items[0].ChunkID != 7 {
		t.Fatalf("legacy items = %+v", items)
	}
	if sufficient != nil || reason != "" {
		t.Fatalf("legacy sufficient = %v reason = %q, want absent", sufficient, reason)
	}

	object := `{"kept":[{"chunk_id":7,"quote":"rises in spring","note":"seasonal"}],"sufficient":false,"reason":"only one passage"}`
	items, sufficient, reason, err = parseReadAnswer(object)
	if err != nil {
		t.Fatalf("object parse: %v", err)
	}
	if len(items) != 1 || items[0].ChunkID != 7 {
		t.Fatalf("object items = %+v", items)
	}
	if sufficient == nil || *sufficient {
		t.Fatalf("object sufficient = %v, want false", sufficient)
	}
	if reason != "only one passage" {
		t.Fatalf("object reason = %q", reason)
	}
}

func TestNamedGroupReportedSpeechIsInsufficient(t *testing.T) {
	sub := SubQuestion{
		ID:   "q1",
		Text: "What did the Fabian Circle hold about the river's ownership?",
	}
	items := []evidenceItem{
		{ChunkID: 7, Quote: "The scholar reports that the Fabian Circle believed the river belonged to the public."},
		{ChunkID: 8, Quote: "According to a contemporary summary, the Fabian Circle argued that the river should stay public."},
	}
	sufficient, reason := sufficiencyFor(sub, items, len(items), nil, []string{"Other Author"})
	if sufficient {
		t.Fatal("reported speech only made a named-group sub-question sufficient")
	}
	if reason != "reported_speech_only" {
		t.Fatalf("reason = %q, want reported_speech_only", reason)
	}
}

func TestSubQuestionWithEnoughDistinctQuotesIsSufficient(t *testing.T) {
	sub := SubQuestion{ID: "q1", Text: "How did the river change after the thaw?"}
	items := []evidenceItem{
		{ChunkID: 7, Quote: "The river rose in spring."},
		{ChunkID: 8, Quote: "The flood followed the thaw."},
	}
	sufficient, reason := sufficiencyFor(sub, items, len(items), nil, nil)
	if !sufficient {
		t.Fatalf("two distinct quotes = insufficient (reason %q)", reason)
	}
	one := items[:1]
	sufficient, reason = sufficiencyFor(sub, one, len(one), nil, nil)
	if sufficient || reason != "thin" {
		t.Fatalf("one quote = sufficient %v reason %q, want thin insufficient", sufficient, reason)
	}
	modelSaysFalse := false
	sufficient, _ = sufficiencyFor(sub, items, len(items), &modelSaysFalse, nil)
	if sufficient {
		t.Fatal("model sufficient=false overruled")
	}
}

func TestThinFirstTurnAllowsOneExtraTurnWithinMaxToolCalls(t *testing.T) {
	retriever := &fakeRetriever{hits: suffHits()}
	model := &scriptModel{texts: []string{
		`[7]`,
		`{"kept":[{"chunk_id":7,"quote":"The river rises in spring.","note":"seasonal"}],"sufficient":false,"reason":"one passage"}`,
		`[8]`,
		`{"kept":[{"chunk_id":8,"quote":"The flood follows the thaw.","note":"the extra turn"}],"sufficient":true,"reason":"two passages"}`,
	}}
	mem := newEvidenceMem()
	deps := HarvestDeps{
		Retriever: retriever, Model: model, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 2, Concurrency: 1},
	}
	result, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, oneSubQuestionPlan(), deps)
	if err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	if result.Evidence != 2 {
		t.Fatalf("evidence = %d, want both turns kept", result.Evidence)
	}
	if len(result.Thin) != 0 {
		t.Fatalf("thin = %v, want none after the extra turn answered", result.Thin)
	}
}

func TestExtraTurnNeverExceedsMaxToolCalls(t *testing.T) {
	retriever := &fakeRetriever{hits: suffHits()}
	model := &scriptModel{texts: []string{
		`[7]`,
		`{"kept":[{"chunk_id":7,"quote":"The river rises in spring.","note":"seasonal"}],"sufficient":false,"reason":"thin"}`,
		`[8]`,
		`{"kept":[{"chunk_id":8,"quote":"The flood follows the thaw.","note":"still thin"}],"sufficient":false,"reason":"thin"}`,
	}}
	mem := newEvidenceMem()
	deps := HarvestDeps{
		Retriever: retriever, Model: model, Loader: prompts.Loader{}, Store: mem,
		Config: HarvestConfig{MaxToolCalls: 2, Concurrency: 1},
	}
	if _, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, oneSubQuestionPlan(), deps); err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	if retriever.calls != 2 {
		t.Fatalf("searches = %d, want 2 (both turns used, none past MaxToolCalls)", retriever.calls)
	}
	if model.calls != 4 {
		t.Fatalf("model calls = %d, want 4 (shortlist and read for each of the two turns)", model.calls)
	}
}

func TestSufficiencyTraceAndProgressRecordDecision(t *testing.T) {
	sink, trace := newTraceSink()
	retriever := &fakeRetriever{hits: suffHits()}
	model := &scriptModel{texts: []string{
		`[7]`,
		`{"kept":[{"chunk_id":7,"quote":"The river rises in spring.","note":"seasonal"}],"sufficient":false,"reason":"one passage"}`,
	}}
	mem := newEvidenceMem()
	var events []map[string]any
	deps := HarvestDeps{
		Retriever: retriever, Model: model, Loader: prompts.Loader{}, Store: mem, Trace: trace,
		Emit: func(_ string, detail map[string]any) {
			if detail != nil {
				events = append(events, detail)
			}
		},
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
	}
	job := store.ResearchJob{ID: uuidMust(t), Question: "q"}
	if _, err := Harvest(context.Background(), job, oneSubQuestionPlan(), deps); err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	if _, ok := sink.first("sufficiency"); !ok {
		t.Fatalf("trace kinds = %v, want a sufficiency event", sink.kinds())
	}
	var sawDecision bool
	for _, ev := range events {
		if ev["phase"] == "sufficiency" {
			raw, _ := json.Marshal(ev)
			if !containsAll(string(raw), "sufficient", "reason", "kept") {
				t.Fatalf("sufficiency progress event lacks fields: %s", raw)
			}
			sawDecision = true
		}
	}
	if !sawDecision {
		t.Fatalf("no sufficiency progress event; events = %v", events)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(s, part) {
			return false
		}
	}
	return true
}

var _ = uuid.MustParse

func TestTheModelVerdictIsThreeState(t *testing.T) {
	yes, no := true, false
	tests := []struct {
		name string
		in   *bool
		want string
	}{
		{name: "the model said sufficient", in: &yes, want: "yes"},
		{name: "the model said insufficient", in: &no, want: "no"},
		{name: "the model said nothing", in: nil, want: "unstated"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modelVerdict(tt.in); got != tt.want {
				t.Fatalf("modelVerdict = %q, want %q", got, tt.want)
			}
		})
	}
}
