package research

import (
	"fmt"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/search"
)

// facetsWith returns facets whose lists the naming limiter can match against.
//
// The names are invented on purpose: this package's tests must not carry real corpus
// vocabulary, and the limiter's job is arithmetic on whatever lists it is handed.
func facetsWith(writers []string, works []string) search.Facets {
	f := search.Facets{}
	for _, w := range writers {
		f.Authors = append(f.Authors, search.FacetAuthor{Name: w, Count: 1})
	}
	for i, w := range works {
		f.Foundational = append(f.Foundational, search.FacetFoundational{
			Title: w, Authors: []string{"Someone"}, Year: 1900 + i,
		})
	}
	return f
}

// The prompt asks for the ration; this makes it hold. A model that ignores an instruction
// would otherwise fill the pool with "what does X argue", which is the reading-list shape
// the empty state exists to avoid.
func TestLimitNamingKeepsOnlyTheRation(t *testing.T) {
	t.Parallel()
	writers := []string{"Ada Trelawney", "Bram Ostrowski", "Clara Vane"}
	works := []string{"Notes on Land Tenure", "A Study of Wages"}
	facets := facetsWith(writers, works)

	// Forty questions naming a writer, plus one that names nothing.
	var questions []string
	for i := 0; i < 40; i++ {
		questions = append(questions, fmt.Sprintf("What does %s argue about question %d?", writers[i%len(writers)], i))
	}
	questions = append(questions, "How did land tenure change in the nineteenth century?")

	got := limitNaming(questions, facets)

	named := 0
	lowered := make([]string, 0, len(writers))
	for _, w := range writers {
		lowered = append(lowered, strings.ToLower(w))
	}
	for _, q := range got {
		if namesAny(strings.ToLower(q), lowered) {
			named++
		}
	}
	if named != maxNamingWriter {
		t.Fatalf("kept %d questions naming a writer, want the ration of %d", named, maxNamingWriter)
	}
	// The unnamed question survives whatever the ration: it costs nothing.
	if !strings.Contains(strings.Join(got, " "), "land tenure") {
		t.Fatal("a question naming nobody was dropped")
	}
}

func TestLimitNamingCapsOldWorks(t *testing.T) {
	t.Parallel()
	facets := facetsWith([]string{"Ada Trelawney"}, []string{"Notes on Land Tenure"})

	var questions []string
	for i := 0; i < 30; i++ {
		questions = append(questions, fmt.Sprintf("How does Notes on Land Tenure treat case %d?", i))
	}
	got := limitNaming(questions, facets)
	if len(got) != maxNamingSource {
		t.Fatalf("kept %d questions naming a work, want %d", len(got), maxNamingSource)
	}
}

// A surname alone is how "what does Umi's work argue" names someone without the full
// name. Counting only full names let fourteen of those through a real generation.
func TestLimitNamingCountsASurname(t *testing.T) {
	t.Parallel()
	facets := facetsWith([]string{"Ada Trelawney"}, nil)

	var questions []string
	for i := 0; i < 25; i++ {
		questions = append(questions, fmt.Sprintf("What does Trelawney's work add to case %d?", i))
	}
	got := limitNaming(questions, facets)
	if len(got) != maxNamingWriter {
		t.Fatalf("kept %d questions naming a surname, want the ration of %d", len(got), maxNamingWriter)
	}
}

// A surname that is also an ordinary word must not match prose. The case-sensitive match
// and the common-word guard both exist because the first version matched on lower case and
// silently dropped good questions that used "movement", "revolution" or "china".
func TestLimitNamingIgnoresProseThatMatchesAName(t *testing.T) {
	t.Parallel()
	facets := facetsWith([]string{"Rosa Movement", "Karl Revolution"}, nil)
	questions := []string{
		"How did the movement change after the revolution?",
		"Why did china and africa diverge?",
	}
	got := limitNaming(questions, facets)
	if len(got) != len(questions) {
		t.Fatalf("dropped %d prose question(s) that merely share a word with a name", len(questions)-len(got))
	}
}

// A library with no author list must not lose questions: there is nothing to count.
func TestLimitNamingLeavesQuestionsAloneWithoutLists(t *testing.T) {
	t.Parallel()
	questions := []string{"What does Ada Trelawney argue about value?"}
	got := limitNaming(questions, search.Facets{})
	if len(got) != 1 || got[0] != questions[0] {
		t.Fatalf("got %v, want the question untouched", got)
	}
}

// Order is preserved, so the questions kept are the ones the model put first — which are
// also the ones it was most confident about.
func TestLimitNamingPreservesOrder(t *testing.T) {
	t.Parallel()
	facets := facetsWith([]string{"Ada Trelawney"}, []string{"Notes on Land Tenure"})
	questions := []string{
		"How did the enclosure movement change rural wages?",
		"What does Ada Trelawney argue about the working day?",
		"Where do the publications disagree about the Soviet period?",
	}
	got := limitNaming(questions, facets)
	if len(got) != 3 {
		t.Fatalf("got %d, want all three (the ration allows one)", len(got))
	}
	for i := range questions {
		if got[i] != questions[i] {
			t.Fatalf("order changed: got %v", got)
		}
	}
}
