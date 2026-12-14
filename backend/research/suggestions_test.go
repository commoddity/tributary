package research

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
)

// memPool is a suggestion store in memory, keyed by fingerprint then method.
type memPool struct {
	byFingerprint map[string]map[string][]store.Suggestion
	fingerprint   string
	// writes counts ReplaceSuggestions calls, so a test can prove generation was skipped.
	writes int
	err    error
}

func newMemPool(fingerprint string) *memPool {
	return &memPool{byFingerprint: map[string]map[string][]store.Suggestion{}, fingerprint: fingerprint}
}

func (m *memPool) CorpusFingerprint(context.Context) (string, error) {
	return m.fingerprint, m.err
}

func (m *memPool) ReplaceSuggestions(_ context.Context, fingerprint, method string, questions []store.Suggestion) error {
	m.writes++
	if m.err != nil {
		return m.err
	}
	if _, ok := m.byFingerprint[fingerprint]; !ok {
		m.byFingerprint = map[string]map[string][]store.Suggestion{}
	}
	if m.byFingerprint[fingerprint] == nil {
		m.byFingerprint[fingerprint] = map[string][]store.Suggestion{}
	}
	m.byFingerprint[fingerprint][method] = questions
	return nil
}

func (m *memPool) Suggestions(_ context.Context, fingerprint string) (map[string][]store.Suggestion, error) {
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

func suggestionsOf(n int) []store.Suggestion {
	out := make([]store.Suggestion, 0, n)
	for _, question := range poolOf(n) {
		out = append(out, store.Suggestion{Question: question})
	}
	return out
}

func suggestionDeps(p SuggestionStore, text string) SuggestionsDeps {
	return SuggestionsDeps{
		Model:  &scriptModel{texts: []string{text}},
		Loader: prompts.Loader{},
		Store:  p,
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
	p := newMemPool("f1")
	const answer = `{"questions":["Did enclosure change tenure?"]}`
	deps := suggestionDeps(p, "")
	deps.Model = &scriptModel{repeat: answer}

	generated, err := EnsurePool(context.Background(), deps)
	if err != nil {
		t.Fatal(err)
	}
	if !generated {
		t.Fatal("an empty store was not filled")
	}
	if p.writes != 1 {
		t.Fatalf("writes = %d, want 1", p.writes)
	}

	generated, err = EnsurePool(context.Background(), deps)
	if err != nil {
		t.Fatal(err)
	}
	if generated {
		t.Fatal("a pool for this corpus was regenerated")
	}
	if p.writes != 1 {
		t.Fatalf("writes = %d after a second pass, want 1", p.writes)
	}

	p.fingerprint = "f2"
	generated, err = EnsurePool(context.Background(), deps)
	if err != nil {
		t.Fatal(err)
	}
	if !generated || p.writes != 2 {
		t.Fatalf("generated = %v, writes = %d; want a regeneration", generated, p.writes)
	}
	if len(p.byFingerprint) != 1 || len(p.byFingerprint["f2"]) != 1 {
		t.Fatalf("the store holds %d pools: %v", len(p.byFingerprint), p.byFingerprint)
	}
	if len(p.byFingerprint["f2"][methodLiteratureReview]) != 1 {
		t.Fatalf("the new pool is %v, want one survey question", p.byFingerprint["f2"])
	}
}

// A failed generation leaves the previous pool in place: a model outage must not empty the
// empty state.
func TestEnsurePoolKeepsTheOldPoolWhenGenerationFails(t *testing.T) {
	p := newMemPool("f2")
	p.byFingerprint["f1"] = map[string][]store.Suggestion{
		methodLiteratureReview: {{Question: "An older question?"}},
	}
	failing := suggestionDeps(p, "")
	failing.Model = &scriptModel{repeat: "not json"}
	if _, err := EnsurePool(context.Background(), failing); err == nil {
		t.Fatal("a failed generation reported success")
	}
	if len(p.byFingerprint["f1"]) != 1 {
		t.Fatalf("the stored pool was lost: %v", p.byFingerprint)
	}
	if p.writes != 0 {
		t.Fatalf("writes = %d; a failed generation must not replace the pool", p.writes)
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

func TestSuggesterReadsTheCurrentPoolOnly(t *testing.T) {
	p := newMemPool("f1")
	p.byFingerprint["f1"] = map[string][]store.Suggestion{methodLiteratureReview: suggestionsOf(50)}
	s := &Suggester{Store: p}
	got, err := s.Suggestions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != SuggestionPick {
		t.Fatalf("got %d questions, want %d", len(got), SuggestionPick)
	}

	p.fingerprint = "f2"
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
	p := newMemPool("f1")
	p.err = errors.New("database is down")
	if _, err := (&Suggester{Store: p}).Suggestions(context.Background()); err == nil {
		t.Fatal("a failed read reported success")
	}
}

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
