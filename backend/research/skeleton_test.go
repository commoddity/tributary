package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/skills"
)

func skeletonAnswer(t *testing.T, alternatives ...Skeleton) string {
	t.Helper()
	raw, err := json.Marshal(struct {
		Alternatives []Skeleton `json:"alternatives"`
	}{Alternatives: alternatives})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func timelineSkeleton() Skeleton {
	return Skeleton{
		Concepts: []Concept{
			{ID: "a1", Term: "extraction", Kind: "concept", Sense: "what drains the surplus", Gloss: "drains surplus"},
			{ID: "a2", Term: "before independence", Kind: "period", Sense: "the colonial formulation", Gloss: "before"},
			{ID: "a3", Term: "after independence", Kind: "period", Sense: "the post-colonial formulation", Gloss: "after"},
		},
		Relations: []Relation{
			{From: "a1", To: "a2", Relation: "determines", Why: "Extraction is what the colonial period organises."},
		},
	}
}

func twoPeriodPlan() Plan {
	plan := samplePlan()
	plan.Method = "build-a-timeline"
	plan.Concepts = []Concept{
		{ID: "p1", Term: "period one", Kind: "period", Sense: "the first formulation", Gloss: "first"},
		{ID: "p2", Term: "period two", Kind: "period", Sense: "the second formulation", Gloss: "second"},
	}
	plan.Relations = nil
	return plan
}

func skeletonService(answers ...string) *Service {
	cat, err := skills.Load(nil)
	if err != nil {
		panic(err)
	}
	return &Service{
		Model:       &scriptModel{texts: answers},
		Loader:      prompts.Loader{},
		Methods:     &cat,
		MethodNames: []string{"compare-sources", "build-a-timeline", "literature-review"},
	}
}

func TestAlternativesAreValidatedAsThePlanTheyWouldBecome(t *testing.T) {
	svc := skeletonService(skeletonAnswer(t, timelineSkeleton()))

	got, err := svc.draftAlternatives(context.Background(), "How did it change?", twoPeriodPlan(), search.Facets{}, skills.Sections{})
	if err != nil {
		t.Fatalf("draft: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("alternatives = %d, want 1", len(got))
	}
	if len(got[0].Concepts) != 3 {
		t.Fatalf("the alternative's concepts = %+v", got[0].Concepts)
	}
}

func TestAnAlternativeThatBreaksTheMethodsRequirementIsNotOffered(t *testing.T) {
	onePeriod := timelineSkeleton()
	onePeriod.Concepts = onePeriod.Concepts[:2]
	svc := skeletonService(skeletonAnswer(t, onePeriod))

	got, err := svc.draftAlternatives(context.Background(), "How did it change?", twoPeriodPlan(), search.Facets{}, skills.Sections{})
	if err != nil {
		t.Fatalf("draft: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("a skeleton the plan validator would refuse was offered: %+v", got)
	}
}

func TestCheckingAnAlternativeDoesNotRewriteTheStoredPlansGlosses(t *testing.T) {
	longGloss := strings.Repeat("a very long role description ", 6)
	plan := twoPeriodPlan()
	plan.Concepts[0].Gloss = longGloss
	stored := plan.Concepts[0].Gloss

	bad := timelineSkeleton()
	bad.Concepts = []Concept{
		{ID: "a1", Term: "extraction", Kind: "concept", Sense: "what drains the surplus", Gloss: "drains surplus"},
		{ID: "a2", Term: "before independence", Kind: "period", Sense: "the colonial formulation", Gloss: "before"},
	}
	svc := skeletonService(skeletonAnswer(t, bad))

	if _, err := svc.draftAlternatives(context.Background(), "How did it change?", plan, search.Facets{}, skills.Sections{}); err != nil {
		t.Fatalf("draft: %v", err)
	}
	if plan.Concepts[0].Gloss != stored {
		t.Fatalf("validating an alternative clipped the stored plan's gloss: %q", plan.Concepts[0].Gloss)
	}
}
func TestAnAlternativeIdenticalToTheStoredSkeletonIsNotOffered(t *testing.T) {
	same := Skeleton{Concepts: twoPeriodPlan().Concepts}
	svc := skeletonService(skeletonAnswer(t, same))

	got, err := svc.draftAlternatives(context.Background(), "How did it change?", twoPeriodPlan(), search.Facets{}, skills.Sections{})
	if err != nil {
		t.Fatalf("draft: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("the stored skeleton was offered back as a choice: %+v", got)
	}
}

func TestAnOfferedSkeletonIsTheOneTheValidatorLeft(t *testing.T) {
	dirty := timelineSkeleton()
	dirty.Concepts = append(dirty.Concepts, Concept{ID: "a9", Term: "", Kind: "concept"})
	svc := skeletonService(skeletonAnswer(t, dirty))

	got, err := svc.draftAlternatives(context.Background(), "How did it change?", twoPeriodPlan(), search.Facets{}, skills.Sections{})
	if err != nil {
		t.Fatalf("draft: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("alternatives = %d, want 1", len(got))
	}
	for _, concept := range got[0].Concepts {
		if concept.ID == "a9" {
			t.Fatalf("the offered skeleton still carries the concept the validator drops: %+v", got[0].Concepts)
		}
	}
}

func TestAlternativesAreRefusedForAJobThatIsNotAwaitingReview(t *testing.T) {
	if err := checkAlternativesAllowed(string(Harvesting)); err == nil {
		t.Fatal("a harvesting job was offered skeleton alternatives")
	}
	if err := checkAlternativesAllowed(string(AwaitingReview)); err != nil {
		t.Fatalf("an awaiting-review job was refused: %v", err)
	}
}
