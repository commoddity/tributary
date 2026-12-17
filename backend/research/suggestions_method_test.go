package research

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/search"
)

func compareCatalogue() []search.Work {
	return []search.Work{
		{Title: "The Social Cancer", Authors: []string{"J. Rizal"}, Year: 1912, Kind: "book"},
		{Title: "The Underdogs", Authors: []string{"M. Azuela"}, Year: 1915, Kind: "book"},
		{Title: "Sadhana", Authors: []string{"R. Tagore"}, Year: 1916, Kind: "article"},
		{Title: "The Philippines a Century Hence: A Forecast", Authors: []string{"J. Rizal"}, Year: 1889, Kind: "article"},
		{Title: "What Is Property?", Authors: []string{"P. Proudhon"}, Year: 1840, Kind: "book"},
		{Title: "Nationalism", Authors: []string{"R. Tagore"}, Year: 1917, Kind: "article"},
	}
}

func compareAnswer(claim, question string, works ...string) string {
	quoted := make([]string, 0, len(works))
	for _, work := range works {
		quoted = append(quoted, `"`+work+`"`)
	}
	return `{"questions":[{"question":"` + question + `","claim":"` + claim + `","works":[` +
		strings.Join(quoted, ",") + `]}]}`
}

// aGeneralQuestion names no work, as the card requires now that the pair travels beside it.
const aGeneralQuestion = "Is the fault in the crisis or in the response that met it?"

const aClaim = "Whether a crisis causes a policy or follows from it."

func compareDeps(answer string) SuggestionsDeps {
	deps := suggestionDeps(newMemPool("f1"), answer)
	deps.Works = func(context.Context) ([]search.Work, error) { return compareCatalogue(), nil }
	return deps
}

func TestMentionsAWorkMatchesAWriterAsAWholeWord(t *testing.T) {
	works := []search.Work{{Title: "The Quiet Century", Authors: []string{"A. Lenning"}}}
	if !mentionsAWork("What did Lenning argue about the long peace?", works) {
		t.Fatal("a writer's name inside the question went unnoticed")
	}
	if mentionsAWork("How did Lenningism spread across the provinces?", works) {
		t.Fatal("a surname inside an adjective was read as a mention")
	}
}

func TestGenerateSuggestionsDropsAComparisonWhoseQuestionNamesAWork(t *testing.T) {
	deps := compareDeps(compareAnswer(aClaim,
		"What does The Underdogs assume about the reform that the other account denies?",
		"The Social Cancer", "The Underdogs"))
	if _, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, compareCatalogue()); err == nil {
		t.Fatal("a question with a title inside it was accepted")
	}
}

func TestGenerateSuggestionsDropsAQuestionNamingTheWriterInsteadOfTheWork(t *testing.T) {
	deps := compareDeps(compareAnswer(aClaim,
		"How did J. Rizal and M. Azuela each explain a crisis of production?",
		"The Social Cancer", "The Underdogs"))
	if _, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, compareCatalogue()); err == nil {
		t.Fatal("a question naming writers was accepted")
	}
}

func TestGenerateSuggestionsDropsAComparisonNamingAnUnknownWork(t *testing.T) {
	deps := compareDeps(compareAnswer(aClaim, aGeneralQuestion, "The Social Cancer", "A Book Nobody Holds"))
	if _, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, compareCatalogue()); err == nil {
		t.Fatal("a comparison naming a work the corpus lacks was accepted")
	}
}

func TestGenerateSuggestionsDropsAComparisonNamingOneWork(t *testing.T) {
	deps := compareDeps(compareAnswer(aClaim, "What does the one book argue?", "The Social Cancer"))
	if _, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, compareCatalogue()); err == nil {
		t.Fatal("a single-work question was accepted as a comparison")
	}
}

func TestGenerateSuggestionsKeepsTheCorpusSpellingOfEachWork(t *testing.T) {
	deps := compareDeps(compareAnswer(aClaim, aGeneralQuestion, "the social cancer", "THE UNDERDOGS"))
	got, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, compareCatalogue())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d examples, want one", len(got))
	}
	if got[0].Works[0].Title != "The Social Cancer" || got[0].Works[1].Title != "The Underdogs" {
		t.Fatalf("works = %v, want the catalogue's own spelling", got[0].Works)
	}
}

func TestGenerateSuggestionsKeepsTheClaimBesideTheQuestion(t *testing.T) {
	deps := compareDeps(compareAnswer(aClaim, aGeneralQuestion, "The Social Cancer", "The Underdogs"))
	got, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, compareCatalogue())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Claim != aClaim {
		t.Fatalf("claim = %q, want the one the writer stated", got[0].Claim)
	}
}

func TestGenerateSuggestionsAcceptsATitleTheOldRulesRefused(t *testing.T) {
	cases := []struct {
		name  string
		works []string
	}{
		{name: "a subtitle", works: []string{"What Is Property?", "The Philippines a Century Hence: A Forecast"}},
		{name: "a question", works: []string{"The Social Cancer", "What Is Property?"}},
		{name: "one word", works: []string{"The Social Cancer", "Nationalism"}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			deps := compareDeps(compareAnswer(aClaim, aGeneralQuestion, tt.works...))
			got, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, compareCatalogue())
			if err != nil {
				t.Fatalf("a pair of %v was refused: %v", tt.works, err)
			}
			if len(got) != 1 {
				t.Fatalf("got %d examples, want one", len(got))
			}
		})
	}
}

func TestGenerateSuggestionsAcceptsFewerThanThePoolCeiling(t *testing.T) {
	deps := compareDeps(compareAnswer(aClaim, aGeneralQuestion, "The Social Cancer", "The Underdogs"))
	got, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, compareCatalogue())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d examples, want the one the model wrote: a short pool is not an error", len(got))
	}
}

func TestGenerateSuggestionsDropsAPairItMustNotCompare(t *testing.T) {
	deps := compareDeps(compareAnswer(aClaim, aGeneralQuestion, "The Social Cancer", "Nationalism"))
	works := []search.Work{
		{Title: "The Social Cancer", Authors: []string{"J. Rizal"}, Year: 1912, Kind: "book"},
		{Title: "Nationalism", Authors: []string{"J. Rizal"}, Year: 1917, Kind: "article"},
	}
	if _, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, works); err == nil {
		t.Fatal("a pair sharing an author was accepted")
	}
}

func TestGenerateSuggestionsCapsNamingForTheSurveyAlone(t *testing.T) {
	facets := search.Facets{Authors: []search.FacetAuthor{{Name: "A. Writer"}}}
	questions := make([]string, 0, maxNamingWriter+5)
	for i := 0; i < maxNamingWriter+5; i++ {
		questions = append(questions, `"What did A. Writer argue about subject `+string(rune('a'+i))+`?"`)
	}
	answer := `{"questions":[` + strings.Join(questions, ",") + `]}`

	survey := suggestionDeps(newMemPool("f1"), answer)
	got, err := GenerateSuggestions(t.Context(), survey, methodLiteratureReview, facets, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != maxNamingWriter {
		t.Fatalf("the survey kept %d naming questions, want the cap of %d", len(got), maxNamingWriter)
	}

	timeline := suggestionDeps(newMemPool("f1"), answer)
	kept, err := GenerateSuggestions(t.Context(), timeline, methodTimeline, facets, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != maxNamingWriter+5 {
		t.Fatalf("the timeline kept %d questions, want all %d: its prompt sets its own limits",
			len(kept), maxNamingWriter+5)
	}
}

func TestGenerateSuggestionsAsksThePromptWrittenForTheMethod(t *testing.T) {
	cases := []struct {
		method string
		want   string
		answer string
	}{
		{
			method: methodLiteratureReview,
			want:   "rationed",
			answer: `{"questions":["A question about a change?"]}`,
		},
		{
			method: methodCompareSources,
			want:   "claim",
			answer: compareAnswer(aClaim, aGeneralQuestion, "The Social Cancer", "The Underdogs"),
		},
		{
			method: methodTimeline,
			want:   "period in its own words",
			answer: `{"questions":["A question about a change?"]}`,
		},
	}
	for _, tt := range cases {
		t.Run(tt.method, func(t *testing.T) {
			fake := &scriptModel{texts: []string{tt.answer}}
			deps := suggestionDeps(newMemPool("f1"), "")
			deps.Model = fake
			deps.Works = func(context.Context) ([]search.Work, error) { return compareCatalogue(), nil }
			if _, err := GenerateSuggestions(t.Context(), deps, tt.method, search.Facets{}, compareCatalogue()); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(fake.last, tt.want) {
				t.Fatalf("the prompt for %s does not say %q:\n%s", tt.method, tt.want, fake.last)
			}
		})
	}
}

func TestGenerateSuggestionsNamesTheWorksItMayUseForAComparison(t *testing.T) {
	fake := &scriptModel{texts: []string{compareAnswer(aClaim, aGeneralQuestion, "The Social Cancer", "The Underdogs")}}
	deps := suggestionDeps(newMemPool("f1"), "")
	deps.Model = fake
	deps.Works = func(context.Context) ([]search.Work, error) { return compareCatalogue(), nil }
	if _, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, compareCatalogue()); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"The Social Cancer", "The Underdogs", "J. Rizal", "1912", "book"} {
		if !strings.Contains(fake.last, want) {
			t.Fatalf("the catalogue the prompt carried omits %q:\n%s", want, fake.last)
		}
	}
	if !strings.Contains(fake.last, "A Forecast") {
		t.Fatalf("a long subtitle-bearing title is usable now, and the prompt omits it:\n%s", fake.last)
	}
}

func TestGenerateSuggestionsRefusesAMethodWithNoPrompt(t *testing.T) {
	deps := suggestionDeps(newMemPool("f1"), `{"questions":["x?"]}`)
	if _, err := GenerateSuggestions(t.Context(), deps, "an-operator-method", search.Facets{}, nil); err == nil {
		t.Fatal("a method with no prompt was generated")
	}
}

func TestEnsurePoolFillsOnlyTheMethodsThatAreMissing(t *testing.T) {
	p := newMemPool("f1")
	const answer = `{"questions":["Did enclosure change tenure?"]}`
	deps := suggestionDeps(p, "")
	deps.Model = &scriptModel{repeat: answer}
	deps.Works = func(context.Context) ([]search.Work, error) { return nil, nil }

	if generated, err := EnsurePool(context.Background(), deps); err != nil || !generated {
		t.Fatalf("generated = %v, err = %v; want the empty store filled", generated, err)
	}
	if len(p.pool(methodLiteratureReview)) == 0 || len(p.pool(methodTimeline)) == 0 {
		t.Fatalf("the pools a missing corpus description did not block are absent: %v", p.byFingerprint)
	}
	if len(p.pool(methodCompareSources)) != 0 {
		t.Fatalf("a compare pool was written with no catalogue to pair works from: %v", p.pool(methodCompareSources))
	}

	writes := p.writes
	deps.Works = func(context.Context) ([]search.Work, error) { return compareCatalogue(), nil }
	deps.Model = &scriptModel{repeat: compareAnswer(aClaim, aGeneralQuestion, "The Social Cancer", "The Underdogs")}
	if generated, err := EnsurePool(context.Background(), deps); err != nil || !generated {
		t.Fatalf("generated = %v, err = %v; want the compare pool filled", generated, err)
	}
	if p.writes != writes+1 {
		t.Fatalf("writes = %d, want one more: only the missing method may be generated", p.writes-writes)
	}
	if len(p.pool(methodCompareSources)) != 1 {
		t.Fatalf("compare pool holds %d examples, want one", len(p.pool(methodCompareSources)))
	}
}

func TestEnsurePoolKeepsTheMethodsThatSucceeded(t *testing.T) {
	p := newMemPool("f1")
	deps := suggestionDeps(p, "")
	deps.Works = func(context.Context) ([]search.Work, error) { return compareCatalogue(), nil }
	deps.Model = &scriptModel{repeat: `{"questions":["Did enclosure change tenure?"]}`}

	generated, err := EnsurePool(context.Background(), deps)
	if err != nil {
		t.Fatalf("a method that answered nothing usable failed the whole pass: %v", err)
	}
	if !generated {
		t.Fatal("no pool was written")
	}
	if len(p.pool(methodLiteratureReview)) != 1 || len(p.pool(methodTimeline)) != 1 {
		t.Fatalf("a method that answered was lost: %v", p.byFingerprint)
	}
}

func TestGenerateSuggestionsDropsAQuestionThatWouldBeClamped(t *testing.T) {
	long := aGeneralQuestion + strings.Repeat(" and what did each make of the years that followed", 3)
	if len([]rune(long)) <= maxBubbleRunes {
		t.Fatalf("the fixture is %d runes, short enough to survive", len([]rune(long)))
	}
	deps := compareDeps(compareAnswer(aClaim, long, "The Social Cancer", "The Underdogs"))
	if _, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, compareCatalogue()); err == nil {
		t.Fatal("a question longer than the bubble holds was accepted")
	}
}

func TestGenerateSuggestionsDescribesEachWorkByItsSummary(t *testing.T) {
	works := []search.Work{
		{Title: "The Social Cancer", Authors: []string{"J. Rizal"}, Year: 1912, Kind: "book", Summary: "A novel of colonial abuse and its reckoning."},
		{Title: "The Underdogs", Authors: []string{"M. Azuela"}, Year: 1915, Kind: "book", Summary: "A soldier's account of a revolution that outlived its cause."},
	}
	fake := &scriptModel{texts: []string{compareAnswer(aClaim, aGeneralQuestion, "The Social Cancer", "The Underdogs")}}
	deps := suggestionDeps(newMemPool("f1"), "")
	deps.Model = fake
	deps.Works = func(context.Context) ([]search.Work, error) { return works, nil }
	if _, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, works); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"A novel of colonial abuse", "outlived its cause"} {
		if !strings.Contains(fake.last, want) {
			t.Fatalf("the catalogue the prompt received does not carry %q:\n%s", want, fake.last)
		}
	}
}

func TestGenerateSuggestionsRetriesACallThatAnsweredNothing(t *testing.T) {
	deps := compareDeps("")
	deps.Model = &scriptModel{texts: []string{"", compareAnswer(aClaim, aGeneralQuestion, "The Social Cancer", "The Underdogs")}}
	got, err := GenerateSuggestions(t.Context(), deps, methodCompareSources, search.Facets{}, compareCatalogue())
	if err != nil {
		t.Fatalf("an empty first answer was not retried: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d examples, want one", len(got))
	}
	if calls := deps.Model.(*scriptModel).calls; calls < 2 {
		t.Fatalf("the call was made %d times, want the empty answer retried", calls)
	}
}
