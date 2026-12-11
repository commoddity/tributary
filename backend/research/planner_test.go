package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

func TestDraftPlanRetriesOnce(t *testing.T) {
	good, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptModel{texts: []string{"{}", string(good)}}
	plan, err := DraftPlan(context.Background(), fake, prompts.Loader{}, search.Facets{
		Topics: []search.FacetTopic{{Name: "Rivers"}},
	}, "How did the term change?", "literature-review", []string{"literature-review"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The version comes from the prompt's metadata, so assert that relationship
	// rather than a literal that has to be edited on every prompt revision.
	wantVersion, err := prompts.Loader{}.Version(planPromptFile)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Version != wantVersion || plan.Method != "literature-review" || len(plan.SubQuestions) != 3 {
		t.Fatalf("plan %+v, want version %q from the prompt", plan, wantVersion)
	}
	if fake.calls != 2 {
		t.Fatalf("calls %d, want 2", fake.calls)
	}
	if !fake.sawTopic {
		t.Fatal("prompt omitted the facet name")
	}
}

func TestDraftPlanDoesNotSearch(t *testing.T) {
	// DraftPlan's signature takes facets, not a retriever. A search would
	// have to be added as a parameter. This test locks the call count of the
	// model and that an unknown method never reaches it.
	fake := &scriptModel{}
	_, err := DraftPlan(context.Background(), fake, prompts.Loader{}, search.Facets{}, "q", "nope", []string{"literature-review"}, nil)
	if err == nil || fake.calls != 0 {
		t.Fatalf("err=%v calls=%d", err, fake.calls)
	}
}

// TestDraftPlanNamesTheReadersPinnedWorks proves the pinned works reach the prompt.
//
// The merge in planStep guarantees the stored plan names them, but a planner that was
// never told would draft sub-questions about a different set of works, and the merge
// would only bolt the titles on to an argument that does not use them.
func TestDraftPlanNamesTheReadersPinnedWorks(t *testing.T) {
	good, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptModel{texts: []string{string(good)}}
	if _, err := DraftPlan(context.Background(), fake, prompts.Loader{}, search.Facets{},
		"Widen this", "literature-review", []string{"literature-review"},
		[]string{"A Work The Reader Pinned"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.last, "A Work The Reader Pinned") {
		t.Fatalf("the pinned work never reached the prompt:\n%s", fake.last)
	}
	if !strings.Contains(fake.last, "must name them") {
		t.Fatalf("the prompt did not say the works are required:\n%s", fake.last)
	}
}

type scriptModel struct {
	texts    []string
	repeat   string
	calls    int
	sawTopic bool
	last     string
	// lastReasoning is the reasoning effort of the most recent request, so a test can
	// assert a call asked for deliberation to be dialled down.
	lastReasoning model.ReasoningEffort
	// keepAllPrompts records every prompt, so a test can assert that a turn
	// which happens later still carries the same context.
	keepAllPrompts bool
	allPrompts     []string
}

func (s *scriptModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	s.calls++
	s.lastReasoning = req.ReasoningEffort
	if len(req.Messages) > 0 {
		s.last = req.Messages[0].Content
		if s.keepAllPrompts {
			s.allPrompts = append(s.allPrompts, req.Messages[0].Content)
		}
	}
	if len(req.Messages) > 0 && strings.Contains(req.Messages[0].Content, "Rivers") {
		s.sawTopic = true
	}
	if s.repeat != "" {
		return model.GenerateResponse{Text: s.repeat, Provider: "fake", Model: "fake"}, nil
	}
	text := ""
	if s.calls <= len(s.texts) {
		text = s.texts[s.calls-1]
	}
	return model.GenerateResponse{Text: text, Provider: "fake", Model: "fake"}, nil
}

func (s *scriptModel) Stream(context.Context, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}
