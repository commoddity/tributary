package research

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

// memPool is a suggestion store in memory, keyed by fingerprint.
type memPool struct {
	byFingerprint map[string][]string
	fingerprint   string
	// writes counts ReplaceSuggestions calls, so a test can prove generation was skipped.
	writes int
	err    error
}

func newMemPool(fingerprint string) *memPool {
	return &memPool{byFingerprint: map[string][]string{}, fingerprint: fingerprint}
}

func (m *memPool) CorpusFingerprint(context.Context) (string, error) {
	return m.fingerprint, m.err
}

func (m *memPool) ReplaceSuggestions(_ context.Context, fingerprint string, questions []string) error {
	m.writes++
	// One pool at a time, like the table: an older fingerprint is dropped.
	m.byFingerprint = map[string][]string{fingerprint: questions}
	return m.err
}

func (m *memPool) Suggestions(_ context.Context, fingerprint string) ([]string, error) {
	return m.byFingerprint[fingerprint], m.err
}

// poolOf builds a pool of n distinct questions.
func poolOf(n int) []string {
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, fmt.Sprintf("Question %d about the corpus?", i))
	}
	return out
}

func suggestionDeps(store SuggestionStore, text string) SuggestionsDeps {
	return SuggestionsDeps{
		Model:  &scriptModel{texts: []string{text}},
		Loader: prompts.Loader{},
		Store:  store,
		Facets: func(context.Context) (search.Facets, error) {
			return search.Facets{
				Counts: search.FacetCounts{Documents: 12},
				Kinds:  []search.FacetKind{{Kind: "book", Count: 10}},
				Topics: []search.FacetTopic{{Slug: "t", Name: "Land", Category: "theme", Count: 5}},
			}, nil
		},
	}
}

// TestGenerateSuggestionsDeduplicatesAndCaps is the parser's contract: a model asked for
// fifty questions will reuse one, and two suggestions differing only in trailing punctuation
// read as a mistake in the empty state.
func TestGenerateSuggestionsDeduplicatesAndCaps(t *testing.T) {
	deps := suggestionDeps(newMemPool("f1"), `{"questions":[
		"How did the enclosure movement change land tenure?",
		"  How did the enclosure movement change land tenure.  ",
		"",
		"What did the poor law do?",
		"WHAT DID THE POOR LAW DO",
		"Where did grain prices move?"
	]}`)
	got, err := GenerateSuggestions(t.Context(), deps, search.Facets{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"How did the enclosure movement change land tenure?",
		"What did the poor law do?",
		"Where did grain prices move?",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d questions %v, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("question %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestGenerateSuggestionsCapsAtThePoolSize(t *testing.T) {
	// More than the pool size, so the cap is what is being measured.
	asks := SuggestionPoolSize + 20
	questions := make([]string, 0, asks)
	for i := 0; i < asks; i++ {
		questions = append(questions, `"distinct question `+string(rune('a'+i%26))+` `+strings.Repeat("x", i)+`?"`)
	}
	deps := suggestionDeps(newMemPool("f1"), `{"questions":[`+strings.Join(questions, ",")+`]}`)
	got, err := GenerateSuggestions(t.Context(), deps, search.Facets{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != SuggestionPoolSize {
		t.Fatalf("got %d questions, want the pool size %d", len(got), SuggestionPoolSize)
	}
}

// An empty list is a real failure for generation: it means the model answered with nothing,
// which is worth retrying. The empty state's own empty result is a different case.
func TestGenerateSuggestionsRejectsAnEmptyAnswer(t *testing.T) {
	deps := suggestionDeps(newMemPool("f1"), `{"questions":["", "   "]}`)
	if _, err := GenerateSuggestions(t.Context(), deps, search.Facets{}); err == nil {
		t.Fatal("an answer with no usable question reported success")
	}
}

func TestGenerateSuggestionsRejectsNonJSON(t *testing.T) {
	deps := suggestionDeps(newMemPool("f1"), "I am afraid I cannot help with that.")
	if _, err := GenerateSuggestions(t.Context(), deps, search.Facets{}); err == nil {
		t.Fatal("a prose answer was accepted as a pool")
	}
}

// The prompt must describe the corpus, or the questions are about no particular library.
func TestGenerateSuggestionsDescribesTheCorpus(t *testing.T) {
	fake := &scriptModel{texts: []string{`{"questions":["Did enclosure change tenure?"]}`}}
	deps := suggestionDeps(newMemPool("f1"), "")
	deps.Model = fake
	if _, err := GenerateSuggestions(t.Context(), deps, search.Facets{
		Counts: search.FacetCounts{Documents: 12},
		Topics: []search.FacetTopic{{Slug: "land", Name: "Land enclosures", Category: "theme", Count: 5}},
	}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"12 works", "Land enclosures", "theme", "5"} {
		if !strings.Contains(fake.last, want) {
			t.Fatalf("the prompt does not mention %q:\n%s", want, fake.last)
		}
	}
}

// EnsurePool is what the background refresher calls: a pool for the current corpus is left
// alone, and a missing one is generated and stored.
func TestEnsurePoolGeneratesOnlyWhenTheCorpusChanged(t *testing.T) {
	store := newMemPool("f1")
	const answer = `{"questions":["Did enclosure change tenure?"]}`
	deps := suggestionDeps(store, "")
	// The model is asked twice — once per corpus state — so the script needs two answers.
	deps.Model = &scriptModel{repeat: answer}

	generated, err := EnsurePool(context.Background(), deps)
	if err != nil {
		t.Fatal(err)
	}
	if !generated {
		t.Fatal("an empty store was not filled")
	}
	if store.writes != 1 {
		t.Fatalf("writes = %d, want 1", store.writes)
	}

	// The same corpus: nothing to do, and no second model call.
	generated, err = EnsurePool(context.Background(), deps)
	if err != nil {
		t.Fatal(err)
	}
	if generated {
		t.Fatal("a pool for this corpus was regenerated")
	}
	if store.writes != 1 {
		t.Fatalf("writes = %d after a second pass, want 1", store.writes)
	}

	// The corpus changed: the stored pool no longer matches, so it is replaced.
	store.fingerprint = "f2"
	generated, err = EnsurePool(context.Background(), deps)
	if err != nil {
		t.Fatal(err)
	}
	if !generated || store.writes != 2 {
		t.Fatalf("generated = %v, writes = %d; want a regeneration", generated, store.writes)
	}
	if len(store.byFingerprint) != 1 || len(store.byFingerprint["f2"]) != 1 {
		t.Fatalf("the store holds %d pools: %v", len(store.byFingerprint), store.byFingerprint)
	}
}

// A failed generation leaves the previous pool in place: a model outage must not empty the
// empty state.
func TestEnsurePoolKeepsTheOldPoolWhenGenerationFails(t *testing.T) {
	// The store holds a pool for an older corpus and nothing for the current one, so a
	// generation is attempted and fails.
	store := newMemPool("f2")
	store.byFingerprint["f1"] = []string{"An older question?"}
	failing := suggestionDeps(store, "")
	failing.Model = &scriptModel{repeat: "not json"}
	if _, err := EnsurePool(context.Background(), failing); err == nil {
		t.Fatal("a failed generation reported success")
	}
	if len(store.byFingerprint["f1"]) != 1 {
		t.Fatalf("the stored pool was lost: %v", store.byFingerprint)
	}
	if store.writes != 0 {
		t.Fatalf("writes = %d; a failed generation must not replace the pool", store.writes)
	}
}

func TestEnsurePoolNeedsAStoreAndAFacetSource(t *testing.T) {
	if _, err := EnsurePool(context.Background(), SuggestionsDeps{}); err == nil {
		t.Fatal("a pool was generated with no store")
	}
	noFacets := suggestionDeps(newMemPool("f1"), `{"questions":["x?"]}`)
	noFacets.Facets = nil
	if _, err := EnsurePool(context.Background(), noFacets); err == nil {
		t.Fatal("a pool was generated with no corpus description")
	}
}

/**
 * Picking is a uniform sample: every question is equally likely, none repeats within one
 * pick, and a pool smaller than the pick returns all of it. The determinism matters — a
 * global random source would make this test flaky rather than wrong.
 */
func TestPickSuggestionsSamplesWithoutRepeating(t *testing.T) {
	pool := poolOf(50)
	seen := map[string]int{}
	rng := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 400; i++ {
		got := PickSuggestions(pool, SuggestionPick, rng)
		if len(got) != SuggestionPick {
			t.Fatalf("pick %d returned %d questions", i, len(got))
		}
		within := map[string]bool{}
		for _, question := range got {
			if within[question] {
				t.Fatalf("pick %d repeated %q", i, question)
			}
			within[question] = true
			seen[question]++
		}
	}
	// Every question should appear sometimes over 400 picks of 3 from 50. With a uniform
	// sampler the expected count is 24 and the chance of a zero is astronomically small, so
	// a missing one means the order slice is biased rather than unlucky.
	for _, question := range pool {
		if seen[question] == 0 {
			t.Fatalf("%q was never picked in 400 draws; the sampler is biased", question)
		}
	}
}

func TestPickSuggestionsReturnsTheWholeSmallPool(t *testing.T) {
	pool := []string{"one?", "two?"}
	got := PickSuggestions(pool, SuggestionPick, nil)
	if len(got) != 2 {
		t.Fatalf("got %v, want both questions", got)
	}
}

func TestPickSuggestionsHandlesAnEmptyPool(t *testing.T) {
	if got := PickSuggestions(nil, SuggestionPick, nil); got != nil {
		t.Fatalf("got %v, want nil", got)
	}
}

// The suggester reads the pool for the corpus as it is now, and never generates: a first
// paint must not wait for a model.
func TestSuggesterReadsTheCurrentPoolOnly(t *testing.T) {
	store := newMemPool("f1")
	store.byFingerprint["f1"] = poolOf(50)
	s := &Suggester{Store: store}
	got, err := s.Suggestions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != SuggestionPick {
		t.Fatalf("got %d questions, want %d", len(got), SuggestionPick)
	}

	// A corpus whose pool has not been written yet answers empty rather than erroring.
	store.fingerprint = "f2"
	got, err = s.Suggestions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %v for an unwritten pool, want nothing", got)
	}
}

func TestSuggesterSurvivesAMissingStore(t *testing.T) {
	got, err := (&Suggester{}).Suggestions(context.Background())
	if err != nil || got != nil {
		t.Fatalf("got %v, %v; want nothing and no error", got, err)
	}
}

func TestSuggesterReportsAStoreFailure(t *testing.T) {
	store := newMemPool("f1")
	store.err = errors.New("database is down")
	if _, err := (&Suggester{Store: store}).Suggestions(context.Background()); err == nil {
		t.Fatal("a failed read reported success")
	}
}

// The request must dial reasoning down.
//
// Measured on deepseek-flash: at the default effort a fifty-question request spent its whole
// budget thinking and the JSON never opened, so the pool was never written. This pins the
// setting, because the failure is silent — the call succeeds and returns prose.
func TestGenerateSuggestionsDialsReasoningDown(t *testing.T) {
	fake := &scriptModel{texts: []string{`{"questions":["Did enclosure change tenure?"]}`}}
	deps := suggestionDeps(newMemPool("f1"), "")
	deps.Model = fake
	if _, err := GenerateSuggestions(t.Context(), deps, search.Facets{}); err != nil {
		t.Fatal(err)
	}
	if fake.lastReasoning != model.ReasoningEffortLow {
		t.Fatalf("reasoning effort = %q, want %q: the provider default can spend the whole budget thinking",
			fake.lastReasoning, model.ReasoningEffortLow)
	}
}

var _ model.Model = (*scriptModel)(nil)
