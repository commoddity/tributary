package research

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
)

func TestAFirstQuestionCarriesItsFocusWorks(t *testing.T) {
	mem := newMem()
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	asked := &scriptModel{texts: []string{string(raw)}, keepAllPrompts: true}
	writer := &fakeTurns{conv: uuid.New(), attached: true}
	svc := &Service{
		Engine:        engine(mem, nil),
		Model:         asked,
		MethodNames:   []string{"literature-review"},
		Conversations: writer,
	}
	works := []string{
		"Stalin: History and Critique of a Black Legend",
		"Gleichschaltung in Nazi Germany",
	}
	if _, err := svc.StartScoped(context.Background(), "owner", nil, true, "How do the two differ?", "", works, false, store.DefaultScope()); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(asked.last, works[0]) {
		t.Fatalf("the planning prompt never named the pinned work:\n%s", asked.last)
	}
	if !strings.Contains(asked.last, works[1]) {
		t.Fatalf("the planning prompt named only one of the two pinned works:\n%s", asked.last)
	}

	var stored store.ResearchJob
	for _, job := range mem.jobs {
		stored = *job
	}
	if len(stored.FocusWorks) != 2 || stored.FocusWorks[0] != works[0] {
		t.Fatalf("the job stored focus works %v, want %v", stored.FocusWorks, works)
	}

	payload := writer.turns[0].Payload.(planPayload)
	if len(payload.Works) == 0 {
		t.Fatal("the plan turn reports no focus works, which is what the card renders")
	}
}

type confiningStore struct {
	mem     *memStore
	focusOn bool
}

func (c *confiningStore) ListResearchJobs(context.Context, string, int) ([]store.ResearchSummary, error) {
	return nil, nil
}

func (c *confiningStore) UpdateResearchPlan(_ context.Context, _ uuid.UUID, _ int, _ []byte, _ string) (store.ResearchJob, error) {
	return store.ResearchJob{}, nil
}

func (c *confiningStore) SetResearchFocusOnly(_ context.Context, _ uuid.UUID, focusOnly bool) error {
	c.focusOn = focusOnly
	return nil
}

func TestAFirstQuestionCarriesItsFocusOnly(t *testing.T) {
	mem := newMem()
	raw, err := json.Marshal(samplePlan())
	if err != nil {
		t.Fatal(err)
	}
	confining := &confiningStore{mem: mem}
	svc := &Service{
		Engine:        engine(mem, nil),
		Model:         &scriptModel{texts: []string{string(raw)}},
		MethodNames:   []string{"literature-review"},
		Conversations: &fakeTurns{conv: uuid.New(), attached: true},
		Store:         confining,
	}
	works := []string{"A Study of Uneven Growth", "Economic Development"}
	if _, err := svc.StartScoped(context.Background(), "owner", nil, true, "How do they differ?", "literature-review", works, true, store.DefaultScope()); err != nil {
		t.Fatal(err)
	}
	if !confining.focusOn {
		t.Fatal("a first question dropped the reader's choice to confine the search")
	}
}

func TestMergeFocusWorksStopsAtTheSourceCap(t *testing.T) {
	plan := samplePlan()
	plan.Concepts = []Concept{
		{ID: "c1", Term: "a first idea", Kind: "concept", Gloss: "the idea", Sense: "what it argues"},
	}
	works := make([]string, 0, maxSources+2)
	for i := 0; i < maxSources+2; i++ {
		works = append(works, fmt.Sprintf("Work %d", i))
	}
	got := mergeFocusWorks(plan, works)

	sources := 0
	for _, concept := range got.Concepts {
		if isSourceKind(concept.Kind) {
			sources++
		}
	}
	if sources != maxSources {
		t.Fatalf("sources = %d, want the cap %d", sources, maxSources)
	}
	if err := Validate(got, []string{"literature-review"}); err != nil {
		t.Fatalf("the capped plan is invalid: %v", err)
	}
	if got.Concepts[len(got.Concepts)-1].Term != fmt.Sprintf("Work %d", maxSources-1) {
		t.Fatalf("kept %q, want the first %d works", got.Concepts[len(got.Concepts)-1].Term, maxSources)
	}
}

// TestMergeFocusWorksMarksAWorkTheModelNamed keeps the merge idempotent: a planner
// that already named the pinned work must not produce it twice, which would be two
// sources for one text and a plan the validator refuses. The flag still has to be
// set, because it is what makes the work searched beside the corpus; a pin that lost
// it was resolved to a document id and then never read.
func TestMergeFocusWorksMarksAWorkTheModelNamed(t *testing.T) {
	plan := samplePlan()
	plan.Concepts = []Concept{
		{ID: "w1", Term: "The Named Work", Kind: "work"},
	}
	got := mergeFocusWorks(plan, []string{"the named work"})
	if len(got.Concepts) != 1 {
		t.Fatalf("concepts = %+v, want the one the model named", got.Concepts)
	}
	if !got.Concepts[0].AddedByReader {
		t.Fatal("a work the reader pinned lost its origin because the model echoed it")
	}
	if err := Validate(got, []string{"literature-review"}); err != nil {
		t.Fatalf("the merged plan is invalid: %v", err)
	}
}

func TestMergeFocusWorksPromotesAPinnedActorToWork(t *testing.T) {
	plan := samplePlan()
	plan.Concepts = []Concept{
		{ID: "a1", Term: "Ruth First", Kind: "actor"},
	}
	got := mergeFocusWorks(plan, []string{"Ruth First"})
	if len(got.Concepts) != 1 {
		t.Fatalf("concepts = %+v, want the one concept promoted", got.Concepts)
	}
	if got.Concepts[0].Kind != "work" || !got.Concepts[0].AddedByReader {
		t.Fatalf("concept = %+v, want kind work with AddedByReader", got.Concepts[0])
	}
	if err := Validate(got, []string{"literature-review"}); err != nil {
		t.Fatalf("the merged plan is invalid: %v", err)
	}
}
