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

func syntheticVocabularyCandidates() []store.VocabularyCandidate {
	return []store.VocabularyCandidate{
		{
			Slug: "zephyr", Term: "Zephyr", Kind: "concept",
			Senses: []store.VocabularySense{
				{Label: "gentle breeze", Gloss: "mild wind", Sense: "a mild westward wind", Period: "ancient"},
				{Label: "swift wind", Gloss: "strong gust", Sense: "a strong cold crosswind", Disambiguation: "not the mild sense"},
			},
			Relations: []store.VocabularyRelation{
				{From: "zephyr", Predicate: "mediates", To: "halcyon", Why: "the wind marks the quiet era"},
			},
		},
	}
}

func TestVocabularyBlockIsEmptyWithNoCandidates(t *testing.T) {
	if got := VocabularyBlock(nil); got != "" {
		t.Fatalf("empty candidates produced a block: %q", got)
	}
}

func TestVocabularyBlockCarriesSensesPeriodsAndCandidateRule(t *testing.T) {
	block := VocabularyBlock(syntheticVocabularyCandidates())
	for _, want := range []string{"Zephyr", "concept", "gentle breeze", "swift wind", "ancient", "not the mild sense", "mediates", "halcyon", "candidates, not findings", "beneficiary cohort", "reported view"} {
		if !strings.Contains(block, want) {
			t.Fatalf("block missing %q:\n%s", want, block)
		}
	}
}

func TestDraftPlanScopedSeedsVocabAndKeepsEmptyPromptUnchanged(t *testing.T) {
	good, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	empty := &scriptModel{texts: []string{string(good)}}
	if _, err := DraftPlanScoped(context.Background(), empty, prompts.Loader{}, search.Facets{}, "How did the term change?",
		"literature-review", []string{"literature-review"}, nil, nil, store.DefaultScope(), stageSections(), nil); err != nil {
		t.Fatal(err)
	}
	zero := &scriptModel{texts: []string{string(good)}}
	if _, err := DraftPlanScoped(context.Background(), zero, prompts.Loader{}, search.Facets{}, "How did the term change?",
		"literature-review", []string{"literature-review"}, nil, nil, store.DefaultScope(), stageSections(), []store.VocabularyCandidate{}); err != nil {
		t.Fatal(err)
	}
	if empty.last != zero.last {
		t.Fatalf("empty vocabulary changed the prompt:\n--- nil ---\n%s\n--- empty ---\n%s", empty.last, zero.last)
	}
	if strings.Contains(empty.last, "Vocabulary candidates") {
		t.Fatal("no candidates but the vocabulary block was appended")
	}

	seeded := &scriptModel{texts: []string{string(good)}}
	if _, err := DraftPlanScoped(context.Background(), seeded, prompts.Loader{}, search.Facets{}, "How did the term change?",
		"literature-review", []string{"literature-review"}, nil, nil, store.DefaultScope(), stageSections(), syntheticVocabularyCandidates()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(seeded.last, "Vocabulary candidates") || !strings.Contains(seeded.last, "Zephyr") {
		t.Fatalf("vocabulary candidates did not reach the prompt:\n%s", seeded.last)
	}
}

func TestSenseSplitFromVocabularySurvivesNormalize(t *testing.T) {
	plan := samplePlan()
	plan.Concepts = []Concept{
		{ID: "c1", Term: "Zephyr", Kind: "concept", Sense: "a mild westward wind", Gloss: "mild wind"},
		{ID: "c2", Term: "Zephyr", Kind: "concept", Sense: "a strong cold crosswind", Gloss: "strong gust"},
	}
	plan.Relations = nil
	normalized, err := Normalize(plan, []string{"literature-review"})
	if err != nil {
		t.Fatalf("sense split rejected: %v", err)
	}
	if len(normalized.Concepts) != 2 {
		t.Fatalf("sense split collapsed to %d concepts, want 2", len(normalized.Concepts))
	}
	for _, c := range normalized.Concepts {
		if c.Term != "Zephyr" {
			t.Fatalf("concept term changed: %+v", c)
		}
	}
}

type fakeVocabularyMatcher struct {
	candidates []store.VocabularyCandidate
	question   string
}

func (f *fakeVocabularyMatcher) MatchVocabulary(_ context.Context, question string, _ int) ([]store.VocabularyCandidate, error) {
	f.question = question
	return f.candidates, nil
}

func TestPlanStepInjectsVocabularyOnlyWhenEnabled(t *testing.T) {
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	matcher := &fakeVocabularyMatcher{candidates: syntheticVocabularyCandidates()}
	sink, trace := newTraceSink()
	svc := &Service{
		Engine:            engine(newMem(), nil),
		Model:             &scriptModel{texts: []string{string(raw), string(raw)}},
		Loader:            prompts.Loader{},
		MethodNames:       []string{"literature-review"},
		Facets:            search.Facets{},
		Vocabulary:        matcher,
		VocabularyEnabled: true,
		Trace:             trace,
	}
	job := store.ResearchJob{ID: uuid.New(), Owner: "owner", Question: "What did Zephyr mean?", State: string(Planning), Method: "literature-review"}
	if _, err := svc.planStep(context.Background(), job); err != nil {
		t.Fatalf("planStep: %v", err)
	}
	if matcher.question != job.Question {
		t.Fatalf("matcher got %q, want %q", matcher.question, job.Question)
	}
	if _, ok := sink.first("vocabulary"); !ok {
		t.Fatalf("vocabulary trace event not recorded: %v", sink.kinds())
	}

	disabledMatcher := &fakeVocabularyMatcher{candidates: syntheticVocabularyCandidates()}
	svc.Vocabulary = disabledMatcher
	svc.VocabularyEnabled = false
	if _, err := svc.planStep(context.Background(), job); err != nil {
		t.Fatalf("planStep disabled: %v", err)
	}
	if disabledMatcher.question != "" {
		t.Fatal("matcher called while vocabulary disabled")
	}
}

func TestSyntheticVocabularyEndToEndImportPlanPrompt(t *testing.T) {
	doc := store.VocabularyDocument{
		Terms: []store.VocabularyTerm{
			{
				Slug: "zephyr", Term: "Zephyr", Kind: "concept",
				Senses: []store.VocabularySense{
					{Label: "gentle breeze", Gloss: "mild wind", Sense: "a mild westward wind", Period: "ancient"},
					{Label: "swift wind", Gloss: "strong gust", Sense: "a strong cold crosswind"},
				},
			},
		},
		Relations: []store.VocabularyRelation{
			{From: "zephyr", Predicate: "mediates", To: "halcyon", Why: "the wind marks the quiet era"},
		},
	}
	seededPlan := samplePlan()
	seededPlan.Concepts = []Concept{
		{ID: "c1", Term: "Zephyr", Kind: "concept", Sense: "a mild westward wind", Gloss: "mild wind"},
		{ID: "c2", Term: "Zephyr", Kind: "concept", Sense: "a strong cold crosswind", Gloss: "strong gust"},
	}
	seededPlan.Relations = nil
	raw, err := json.Marshal(seededPlan)
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptModel{texts: []string{string(raw)}}
	plan, err := DraftPlanScoped(context.Background(), fake, prompts.Loader{}, search.Facets{}, "What did Zephyr mean?",
		"literature-review", []string{"literature-review"}, nil, nil, store.DefaultScope(), stageSections(), doc.Candidates())
	if err != nil {
		t.Fatalf("draft plan: %v", err)
	}
	if !strings.Contains(fake.last, "Vocabulary candidates") || !strings.Contains(fake.last, "Zephyr") || !strings.Contains(fake.last, "gentle breeze") || !strings.Contains(fake.last, "swift wind") {
		t.Fatalf("vocabulary did not reach the prompt:\n%s", fake.last)
	}
	if len(plan.Concepts) != 2 {
		t.Fatalf("sense split produced %d concepts, want 2", len(plan.Concepts))
	}
}
