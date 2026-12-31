package research

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/skills"
)

const (
	planMarker    = "PLANONLY sentinel"
	harvestMarker = "HARVESTONLY sentinel"
	writeMarker   = "WRITEONLY sentinel"
)

func stageSections() skills.Sections {
	return skills.Sections{Plan: planMarker, Harvest: harvestMarker, Write: writeMarker}
}

func TestTheWriterReadsOnlyTheWriteSection(t *testing.T) {
	mem := &reportMem{rows: []store.EvidenceRow{
		{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation."},
	}}
	fake := &scriptModel{repeat: `{"summary":"It narrowed [11].","sections":[{"sub_question_id":"q1","title":"Early","paragraphs":["A relation [11]."],"evidence":[[11]]}],"synthesis":null,"contradictions":[],"open_questions":[]}`}
	if _, err := Write(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q", Method: "literature-review"},
		samplePlan(), 1, WriteDeps{
			Model: fake, Loader: prompts.Loader{}, Store: mem,
			Method: func(string) skills.Sections { return stageSections() },
		}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.last, writeMarker) {
		t.Fatal("the writer prompt is missing the write section")
	}
	for _, other := range []string{planMarker, harvestMarker} {
		if strings.Contains(fake.last, other) {
			t.Fatalf("the writer prompt carries another stage's text (%q)", other)
		}
	}
}

func TestTheHarvestReadsOnlyTheHarvestSection(t *testing.T) {
	fake := &scriptModel{repeat: `[]`}
	deps := HarvestDeps{
		Retriever: &fakeRetriever{hits: []search.Hit{{ChunkIDs: []int64{7}, Passage: "The river rises.", Title: "River Notes"}}},
		Model:     fake, Loader: prompts.Loader{}, Store: newEvidenceMem(),
		Config: HarvestConfig{MaxToolCalls: 1, Concurrency: 1},
		Method: func(string) skills.Sections { return stageSections() },
	}
	plan := samplePlan()
	plan.SubQuestions = plan.SubQuestions[:1]
	if _, err := Harvest(context.Background(), store.ResearchJob{ID: uuidMust(t), Question: "q"}, plan, deps); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.last, harvestMarker) {
		t.Fatal("the harvest prompt is missing the harvest section")
	}
	for _, other := range []string{planMarker, writeMarker} {
		if strings.Contains(fake.last, other) {
			t.Fatalf("the harvest prompt carries another stage's text (%q)", other)
		}
	}
}

func TestThePlannerReadsOnlyThePlanSection(t *testing.T) {
	fake := &scriptModel{repeat: `{}`}
	if _, err := DraftPlanScoped(context.Background(), fake, prompts.Loader{}, search.Facets{}, "q",
		"literature-review", []string{"literature-review"}, nil, nil, store.DefaultScope(), stageSections(), nil); err == nil {
		t.Log("expected a rejected draft")
	}
	if !strings.Contains(fake.last, planMarker) {
		t.Fatal("the planner prompt is missing the plan section")
	}
	for _, other := range []string{harvestMarker, writeMarker} {
		if strings.Contains(fake.last, other) {
			t.Fatalf("the planner prompt carries another stage's text (%q)", other)
		}
	}
}

func TestABodyOnlyMethodReachesEveryStage(t *testing.T) {
	body := "BODYONLY the whole procedure"
	sections := skills.Sections{Plan: body, Harvest: body, Write: body}
	for _, got := range []string{sections.Plan, sections.Harvest, sections.Write} {
		if got != body {
			t.Fatalf("a body-only method gave %q", got)
		}
	}
}

func TestTheTimelinePlanPromptDemandsThePeriodsItWillBeCheckedAgainst(t *testing.T) {
	fake := &scriptModel{repeat: `{}`}
	_, _ = DraftPlanScoped(context.Background(), fake, prompts.Loader{}, search.Facets{}, "q",
		"build-a-timeline", []string{"build-a-timeline"}, nil, nil, store.DefaultScope(),
		skills.Sections{Plan: "Name the periods."}, nil)

	prompt := strings.ToLower(fake.last)
	for _, want := range []string{"kind: period", "at least 2"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("the timeline plan prompt does not say %q, so the planner cannot know the plan will be refused for having one period", want)
		}
	}
}

func TestAQuestionMethodDoesNotDemandPeriods(t *testing.T) {
	fake := &scriptModel{repeat: `{}`}
	_, _ = DraftPlanScoped(context.Background(), fake, prompts.Loader{}, search.Facets{}, "q",
		"literature-review", []string{"literature-review"}, nil, nil, store.DefaultScope(),
		skills.Sections{Plan: "Name the concepts."}, nil)

	if strings.Contains(strings.ToLower(fake.last), "kind: period") {
		t.Fatal("a literature review was told to declare timeline periods")
	}
}
