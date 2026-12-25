package research

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
)

func TestStatusNarrationUsesUtilityModelAndCachesPerPhase(t *testing.T) {
	mdl := model.NewFake([]model.FakeStep{{
		Text:     `{"lines":["Testing the draft against its citations","Weighing the cited passages on the Red Sea","Tracing each relation to its source"]}`,
		Provider: "fake",
		Model:    "fake",
		Repeat:   true,
	}}, nil)
	svc := &Service{Model: mdl}
	job := store.ResearchJob{ID: uuid.New(), Question: "How did the Houthi movement affect Red Sea shipping?"}
	plan := &Plan{
		Concepts: []Concept{
			{ID: "c1", Term: "Houthi movement (Ansar Allah)", Kind: "actor"},
			{ID: "c2", Term: "Red Sea shipping", Kind: "concept"},
		},
		Relations: []Relation{{From: "c1", To: "c2", Relation: "threatens"}},
	}
	first := svc.prepareStatus(context.Background(), job, plan, "reviewing")
	if len(first) == 0 {
		t.Fatal("expected generated status lines")
	}
	second := svc.prepareStatus(context.Background(), job, plan, "reviewing")
	if len(second) != len(first) || second[0] != first[0] {
		t.Fatalf("cache miss: first=%v second=%v", first, second)
	}
	for _, line := range first {
		if strings.Contains(line, "(Ansar Allah)") {
			t.Errorf("status line kept the parenthetical alias: %q", line)
		}
	}
}

func TestStatusNarrationSkipsWithoutModel(t *testing.T) {
	svc := &Service{}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q"}
	if lines := svc.prepareStatus(context.Background(), job, nil, "planning"); len(lines) != 0 {
		t.Fatalf("expected no lines without a model, got %v", lines)
	}
}

func TestStatusPromptRejectsParentheticalAliasesAndFalseQuotes(t *testing.T) {
	svc := &Service{}
	prompt := svc.statusPrompt(statusRequest{phase: "reviewing", question: "Q"})
	if prompt == "" {
		t.Fatal("expected prompt body")
	}
	for _, want := range []string{"parenthetical alias", "quotation marks", "six lines"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("status prompt missing %q", want)
		}
	}
}

func TestPlanningStatusRunsFirstAsANonThinkingCall(t *testing.T) {
	mdl := &scriptModel{repeat: `{"lines":["Mapping the contradictions around Red Sea shipping","Tracing how the Houthi movement became a maritime force","Weighing what the blockade changed in global trade"]}`}
	hub := NewHub()
	ch, cancel := hub.Subscribe("11111111-1111-1111-1111-111111111111")
	defer cancel()
	svc := &Service{Model: mdl, Hub: hub}
	job := store.ResearchJob{Question: "How did the Houthi movement affect Red Sea shipping?"}
	job.ID = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	lines := svc.preparePlanningStatus(context.Background(), job)
	if len(lines) != 3 {
		t.Fatalf("lines = %v, want 3 generated lines", lines)
	}
	if !mdl.lastNoThinking {
		t.Fatal("planning status call must disable thinking")
	}
	if mdl.lastTemp == nil || *mdl.lastTemp != 0 {
		t.Fatalf("planning status temperature = %v, want 0", mdl.lastTemp)
	}
	first := <-ch
	if first.Detail["text"] != statusInitializingText || first.Detail["flavour_key"] != nil {
		t.Fatalf("first event = %v, want Initializing text with no flavour key", first.Detail)
	}
	second := <-ch
	got, _ := second.Detail["flavour"].([]string)
	if len(got) != 3 || second.Detail["flavour_key"] != "planning" {
		t.Fatalf("second event = %v, want planning flavour", second.Detail)
	}
	if second.Detail["text"] != "Working out how to answer this…" {
		t.Fatalf("second event text = %v, want the default planning text", second.Detail["text"])
	}
}

func TestPlanningStatusTextMatchesMethod(t *testing.T) {
	cases := map[string]string{
		"literature-review": "Building the in-depth research plan and sketching questions…",
		"compare-sources":   "Framing the comparison and sketching questions for each source…",
		"build-a-timeline":  "Ordering the periods and sketching timeline questions…",
		"simple-retrieval":  "Reading the question and finding the works that answer it…",
		"":                  "Working out how to answer this…",
		"other":             "Working out how to answer this…",
	}
	for method, want := range cases {
		if got := planningStatusText(method); got != want {
			t.Errorf("planningStatusText(%q) = %q, want %q", method, got, want)
		}
	}
}

func TestPlanningStatusPromptAsksForQuestionSpecificLines(t *testing.T) {
	svc := &Service{}
	prompt := svc.statusPromptFrom(statusPlanningPromptFile, statusRequest{
		phase:    "planning",
		question: "Why did the port strike spread?",
		method:   "build-a-timeline",
		scope: store.JobScope{
			Kinds:    []string{"book", "article"},
			NewsMode: store.NewsExclude,
		},
		focusWorks: []string{"The Ports of the Red Sea"},
		focusOnly:  true,
	})
	for _, want := range []string{
		"Why did the port strike spread?",
		"six lines",
		"Method: build-a-timeline",
		"Scope: kinds book, article; no journalism",
		"Focus works: The Ports of the Red Sea",
		"Focus only",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("planning status prompt missing %q", want)
		}
	}
	if strings.Contains(prompt, "four to six lines") {
		t.Error("planning status prompt still asks for four to six lines")
	}
	if strings.Contains(strings.ToLower(prompt), "or a subject") {
		t.Error("planning status prompt forbids repeating the question's subject")
	}
}

func TestParseStatusLinesDropsDuplicates(t *testing.T) {
	lines := parseStatusLines(`{"lines":["Tracing the port strike","tracing the port strike","Weighing the shutdown","Tracing the port strike"]}`)
	if len(lines) != 2 {
		t.Fatalf("lines = %v, want two unique lines", lines)
	}
}

func TestParseStatusLinesKeepsQuestionSpecificPlanningLines(t *testing.T) {
	raw := `{"lines":[` +
		`"Weighing whether Belt and Road terms bind recipient governments",` +
		`"Separating official BRI aims from the debts recipients describe",` +
		`"Tracing how policy-bank lending shapes the repayment burden",` +
		`"Splitting the inquiry into official aims, instruments, and recipient accounts",` +
		`"Keeping the literature review inside the books and articles the corpus holds",` +
		`"Asking which passages would show how recipients describe the terms"` +
		`]}`
	lines := parseStatusLines(raw)
	if len(lines) != 6 {
		t.Fatalf("lines = %v, want six question-specific lines", lines)
	}
}

func TestParseStatusLinesReadsAJSONArrayAndPlainGerundLines(t *testing.T) {
	arrayLines := parseStatusLines(`["Weighing the port strike","Tracing how the shutdown spread"]`)
	if len(arrayLines) != 2 || arrayLines[0] != "Weighing the port strike" {
		t.Fatalf("array lines = %v", arrayLines)
	}
	plain := parseStatusLines("Weighing the port strike\nTracing how the shutdown spread\nTesting who carried the losses")
	if len(plain) != 3 || plain[2] != "Testing who carried the losses" {
		t.Fatalf("plain lines = %v", plain)
	}
}

func TestPlanningStatusRetriesWhenTheFirstAnswerDoesNotParse(t *testing.T) {
	mdl := &scriptModel{texts: []string{
		"I cannot fit those constraints.",
		`{"lines":["Weighing whether the port strike can spread","Tracing how the shutdown reached the hinterland","Splitting the question into cause, spread, and consequence","Keeping the timeline inside the works the corpus holds","Asking which passages would settle why the strike spread","Naming the harbour records that would confirm the sequence"]}`,
	}}
	svc := &Service{Model: mdl}
	lines := svc.PlanningStatus(t.Context(), "Why did the port strike spread?", PlanningStatusContext{Method: "build-a-timeline"})
	if len(lines) != 6 {
		t.Fatalf("lines = %v, want six generated lines after retry", lines)
	}
	if mdl.calls != 2 {
		t.Fatalf("calls = %d, want 2", mdl.calls)
	}
}

func TestPlanningStatusReturnsNoPlaceholderWhenGenerationFails(t *testing.T) {
	mdl := &scriptModel{repeat: "not json"}
	svc := &Service{Model: mdl}
	lines := svc.PlanningStatus(t.Context(), "Why did the port strike spread?", PlanningStatusContext{})
	if len(lines) != 0 {
		t.Fatalf("lines = %v, want no placeholder lines", lines)
	}
}
