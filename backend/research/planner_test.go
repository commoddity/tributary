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
	}, "How did the term change?", "literature-review", []string{"literature-review"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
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
	fake := &scriptModel{}
	_, err := DraftPlan(context.Background(), fake, prompts.Loader{}, search.Facets{}, "q", "nope", []string{"literature-review"}, nil, nil)
	if err == nil || fake.calls != 0 {
		t.Fatalf("err=%v calls=%d", err, fake.calls)
	}
}

// TestDraftPlanNamesTheReadersPinnedWorks proves the pinned works reach the prompt.
func TestDraftPlanNamesTheReadersPinnedWorks(t *testing.T) {
	good, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptModel{texts: []string{string(good)}}
	if _, err := DraftPlan(context.Background(), fake, prompts.Loader{}, search.Facets{},
		"Widen this", "literature-review", []string{"literature-review"},
		[]string{"A Work The Reader Pinned"}, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.last, "A Work The Reader Pinned") {
		t.Fatalf("the pinned work never reached the prompt:\n%s", fake.last)
	}
	if !strings.Contains(fake.last, "must name them") {
		t.Fatalf("the prompt did not say the works are required:\n%s", fake.last)
	}
}

func TestDraftPlanPromptBoundsHowManyWorksALineNames(t *testing.T) {
	good, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	works := []string{"Capital - Volume I", "Capitalism is illegal", "Capitalist Rulers in Canada"}
	fake := &scriptModel{texts: []string{string(good)}}
	if _, err := DraftPlan(context.Background(), fake, prompts.Loader{}, search.Facets{
		Kinds: []search.FacetKind{{Kind: "book", Count: 3}, {Kind: "article", Count: 2}},
	}, "How does coercion work?", "literature-review", []string{"literature-review"}, works, nil); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"- book: 3",
		"- article: 2",
		"at most one",
		"by count and kind",
		"cannot tell where the title ends and the question begins",
		"the line must still say what to find out about them",
		"This does not license several titles in one sub-question",
	} {
		if !strings.Contains(fake.last, want) {
			t.Fatalf("the prompt omitted %q:\n%s", want, fake.last)
		}
	}
	lastTitle := strings.LastIndex(fake.last, works[len(works)-1])
	if rule := strings.Index(fake.last, "This does not license"); lastTitle < 0 || rule < lastTitle {
		t.Fatalf("the rule did not follow the focus works it constrains:\n%s", fake.last)
	}
}

// TestDraftPlanCarriesTheReportItContinues covers the measured failure: the
// planner saw "these restrictions" with no antecedent and planned three
// sub-questions about sanctions instead of counter-terror law.
func TestDraftPlanCarriesTheReportItContinues(t *testing.T) {
	good, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	parent := &Continuation{
		Question: "How is the term introduced, and what later formulation revises it?",
		Summary:  "The term is introduced as the product of labour and later revised.",
		Works:    []string{"A Work On Value"},
	}
	fake := &scriptModel{texts: []string{string(good)}}
	if _, err := DraftPlan(context.Background(), fake, prompts.Loader{}, search.Facets{},
		"Please address these open questions: - Where is the later formulation introduced?",
		"literature-review", []string{"literature-review"}, nil, parent); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"This turn continues a finished report",
		"later formulation",
		"A Work On Value",
		"without the earlier report",
	} {
		if !strings.Contains(fake.last, want) {
			t.Fatalf("the prompt omitted %q:\n%s", want, fake.last)
		}
	}
}

// TestDraftPlanHasNoContinuationBlockForAFirstQuestion keeps the parent section
// out of a first question's prompt, where it would invent a report to continue.
func TestDraftPlanHasNoContinuationBlockForAFirstQuestion(t *testing.T) {
	good, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptModel{texts: []string{string(good)}}
	if _, err := DraftPlan(context.Background(), fake, prompts.Loader{}, search.Facets{},
		"How did the term change?", "literature-review", []string{"literature-review"}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fake.last, "This turn continues") {
		t.Fatalf("a first question's prompt claimed to continue a report:\n%s", fake.last)
	}
}

type scriptModel struct {
	texts    []string
	repeat   string
	err      error
	calls    int
	sawTopic bool
	last     string
	// lastReasoning is the reasoning effort of the most recent request, so a test can
	// assert a call asked for deliberation to be dialled down.
	lastReasoning  model.ReasoningEffort
	lastNoThinking bool
	// thinkingOnCalls counts requests that left thinking enabled, so a test can
	// assert a whole stage never thinks rather than only its final call.
	thinkingOnCalls int
	lastTemp        *float64
	keepAllPrompts  bool
	allPrompts      []string
	lastAllowShort  bool
}

func (s *scriptModel) Generate(_ context.Context, req model.GenerateRequest) (model.GenerateResponse, error) {
	s.calls++
	if s.err != nil {
		return model.GenerateResponse{}, s.err
	}
	s.lastReasoning = req.ReasoningEffort
	s.lastNoThinking = req.NoThinking
	if !req.NoThinking {
		s.thinkingOnCalls++
	}
	s.lastTemp = req.Temperature
	s.lastAllowShort = req.AllowShort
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
