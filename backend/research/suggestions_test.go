package research

import (
	"context"
	"errors"
	"fmt"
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

// pool is what the store holds for one method of the current corpus.
func (m *memPool) pool(method string) []store.Suggestion {
	return m.byFingerprint[m.fingerprint][method]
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
	got, err := GenerateSuggestions(t.Context(), deps, methodLiteratureReview, search.Facets{}, nil)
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
		if got[i].Question != want[i] {
			t.Fatalf("question %d = %q, want %q", i, got[i].Question, want[i])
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
	got, err := GenerateSuggestions(t.Context(), deps, methodLiteratureReview, search.Facets{}, nil)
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
	if _, err := GenerateSuggestions(t.Context(), deps, methodLiteratureReview, search.Facets{}, nil); err == nil {
		t.Fatal("an answer with no usable question reported success")
	}
}

func TestGenerateSuggestionsRejectsNonJSON(t *testing.T) {
	deps := suggestionDeps(newMemPool("f1"), "I am afraid I cannot help with that.")
	if _, err := GenerateSuggestions(t.Context(), deps, methodLiteratureReview, search.Facets{}, nil); err == nil {
		t.Fatal("a prose answer was accepted as a pool")
	}
}

// The prompt must describe the corpus, or the questions are about no particular library.
func TestGenerateSuggestionsDescribesTheCorpus(t *testing.T) {
	fake := &scriptModel{texts: []string{`{"questions":["Did enclosure change tenure?"]}`}}
	deps := suggestionDeps(newMemPool("f1"), "")
	deps.Model = fake
	if _, err := GenerateSuggestions(t.Context(), deps, methodLiteratureReview, search.Facets{
		Counts: search.FacetCounts{Documents: 12},
		Topics: []search.FacetTopic{{Slug: "land", Name: "Land enclosures", Category: "theme", Count: 5}},
	}, nil); err != nil {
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
	if p.writes != 3 {
		t.Fatalf("writes = %d, want one per method a corpus description can fill", p.writes)
	}

	generated, err = EnsurePool(context.Background(), deps)
	if err != nil {
		t.Fatal(err)
	}
	if generated {
		t.Fatal("a pool for this corpus was regenerated")
	}
	if p.writes != 3 {
		t.Fatalf("writes = %d after a second pass, want no new write", p.writes)
	}

	p.fingerprint = "f2"
	generated, err = EnsurePool(context.Background(), deps)
	if err != nil {
		t.Fatal(err)
	}
	if !generated || p.writes != 6 {
		t.Fatalf("generated = %v, writes = %d; want a regeneration of every fillable method", generated, p.writes)
	}
	if len(p.byFingerprint) != 1 || len(p.byFingerprint["f2"]) != 3 {
		t.Fatalf("the store holds %d pools: %v", len(p.byFingerprint), p.byFingerprint)
	}
	if len(p.byFingerprint["f2"][methodLiteratureReview]) != 1 {
		t.Fatalf("the new pool is %v, want one survey question", p.byFingerprint["f2"])
	}
}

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

func TestSuggesterReturnsEveryMethodPool(t *testing.T) {
	p := newMemPool("f1")
	compare := store.Suggestion{
		Question: "Which account leaves out the years?",
		Works:    []store.SuggestionWork{{Title: "A Work"}, {Title: "B Work"}},
	}
	p.byFingerprint["f1"] = map[string][]store.Suggestion{
		methodLiteratureReview: suggestionsOf(50),
		methodCompareSources:   {compare},
	}
	s := &Suggester{Store: p}
	got, err := s.Suggestions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got[methodLiteratureReview]) != 50 {
		t.Fatalf("the survey pool came back with %d questions", len(got[methodLiteratureReview]))
	}
	if len(got[methodCompareSources]) != 1 {
		t.Fatalf("the compare pool came back with %d questions", len(got[methodCompareSources]))
	}
	if _, ok := got[methodTimeline]; ok {
		t.Fatalf("an unwritten method is present: %v", got)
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
	if _, err := GenerateSuggestions(t.Context(), deps, methodLiteratureReview, search.Facets{}, nil); err != nil {
		t.Fatal(err)
	}
	if fake.lastReasoning != model.ReasoningEffortLow {
		t.Fatalf("reasoning effort = %q, want %q: the provider default can spend the whole budget thinking",
			fake.lastReasoning, model.ReasoningEffortLow)
	}
}

var _ model.Model = (*scriptModel)(nil)

func TestSuggestionPromptFileNamesTheSimpleRetrievalWriter(t *testing.T) {
	file, err := suggestionPromptFile(simpleRetrievalMethod)
	if err != nil {
		t.Fatalf("suggestionPromptFile: %v", err)
	}
	if file != simpleSuggestionsPrompt {
		t.Fatalf("file = %q, want %q", file, simpleSuggestionsPrompt)
	}
	if _, err := suggestionPromptFile("unknown-method"); err == nil {
		t.Fatal("an unknown method got a suggestion prompt")
	}
}

func TestGenerateSuggestionsTopsUpWithoutRephrasings(t *testing.T) {
	first := `{"questions":["How did enclosure change land tenure?"]}`
	second := `{"questions":["How did enclosure change land tenure rights?","What did the poor law do?"]}`
	fake := &scriptModel{texts: []string{first, second}, keepAllPrompts: true}
	deps := suggestionDeps(newMemPool("f1"), "")
	deps.Model = fake
	got, err := GenerateSuggestions(t.Context(), deps, methodLiteratureReview, search.Facets{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d questions %v, want the original and the one new question", len(got), got)
	}
	if got[1].Question != "What did the poor law do?" {
		t.Fatalf("second question = %q, want the rephrasing refused", got[1].Question)
	}
	if len(fake.allPrompts) < 2 || !strings.Contains(fake.allPrompts[1], "How did enclosure change land tenure?") {
		t.Fatalf("the top-up prompt did not list the existing question:\n%v", fake.allPrompts)
	}
}

func TestTheSuggestionPromptIsGuidedByTheVocabularyShape(t *testing.T) {
	fake := &scriptModel{texts: []string{`{"questions":["How did land reform reshape rural class relations?"]}`}}
	d := suggestionDeps(newMemPool("f1"), `{"questions":["How did land reform reshape rural class relations?"]}`)
	d.Model = fake
	d.Vocabulary = func(context.Context) ([]store.VocabularyCandidate, error) {
		return []store.VocabularyCandidate{
			{Slug: "land-reform", Term: "land reform", Kind: "concept"},
			{Slug: "enclosure", Term: "enclosure", Kind: "period"},
			{Slug: "rent", Term: "rent", Kind: "concept"},
		}, nil
	}
	if _, err := GenerateSuggestions(context.Background(), d, "literature-review", search.Facets{}, nil); err != nil {
		t.Fatalf("GenerateSuggestions: %v", err)
	}
	prompt := fake.last
	if !strings.Contains(prompt, "kind of argument this library holds") {
		t.Fatalf("the prompt is not guided by the vocabulary's shape:\n%s", tailOf(prompt))
	}
	if !strings.Contains(prompt, "illustration") {
		t.Fatalf("the prompt does not mark the sample terms as illustrations of the form:\n%s", tailOf(prompt))
	}
	for _, term := range []string{"land reform", "enclosure", "rent"} {
		if !strings.Contains(prompt, term) {
			t.Fatalf("the prompt does not show %q as an illustration", term)
		}
	}
}

func TestASuggestionPromptWithoutAVocabularyIsUnchanged(t *testing.T) {
	fake := &scriptModel{texts: []string{`{"questions":["How did land reform reshape rural class relations?"]}`}}
	d := suggestionDeps(newMemPool("f1"), `{"questions":["How did land reform reshape rural class relations?"]}`)
	d.Model = fake
	if _, err := GenerateSuggestions(context.Background(), d, "literature-review", search.Facets{}, nil); err != nil {
		t.Fatalf("GenerateSuggestions: %v", err)
	}
	if strings.Contains(fake.last, "kind of argument this library holds") {
		t.Fatal("a corpus with no vocabulary was told about one")
	}
}

func tailOf(s string) string {
	if len(s) <= 500 {
		return s
	}
	return "…" + s[len(s)-500:]
}
