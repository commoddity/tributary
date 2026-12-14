package store

import (
	"fmt"
	"testing"
)

func catalogueFixture(books, articles int) []WorkFacet {
	out := make([]WorkFacet, 0, books+articles)
	for i := 0; i < books; i++ {
		out = append(out, WorkFacet{Title: fmt.Sprintf("Book %03d", i), Kind: "book"})
	}
	for i := 0; i < articles; i++ {
		out = append(out, WorkFacet{Title: fmt.Sprintf("Article %04d", i), Kind: "article"})
	}
	return out
}

// realCorpusBooks and realCorpusArticles are the library's proportions: books are a few
// per cent of it, so a proportional sample would pick none.
const (
	realCorpusBooks    = 150
	realCorpusArticles = 4426
)

func TestSampleAcrossKindsReachesEveryKind(t *testing.T) {
	all := catalogueFixture(realCorpusBooks, realCorpusArticles)

	got := sampleAcrossKinds(all, 120)

	if len(got) != 120 {
		t.Fatalf("sampled %d works, want 120", len(got))
	}
	kinds := map[string]int{}
	for _, work := range got {
		kinds[work.Kind]++
	}
	if kinds["book"] == 0 {
		t.Fatalf("a proportional sample would pick no books, and this one picked none either: %v", kinds)
	}
	if kinds["article"] == 0 {
		t.Fatal("the sample lost every article")
	}
}

func TestSampleAcrossKindsSpreadsThroughTheAlphabet(t *testing.T) {
	all := catalogueFixture(10, 400)

	got := sampleAcrossKinds(all, 40)

	var last string
	for _, work := range got {
		if work.Kind == "article" && work.Title > last {
			last = work.Title
		}
	}
	if last < "Article 0300" {
		t.Fatalf("the sample stopped at %q: a title-ordered head names only the shelf's first letter", last)
	}
}

func TestSampleAcrossKindsIsDeterministic(t *testing.T) {
	all := catalogueFixture(20, 200)

	first := sampleAcrossKinds(all, 50)
	second := sampleAcrossKinds(all, 50)

	if len(first) != len(second) {
		t.Fatalf("two samples differ in length: %d and %d", len(first), len(second))
	}
	for i := range first {
		if first[i].Title != second[i].Title {
			t.Fatalf("two samples differ at %d: %q and %q", i, first[i].Title, second[i].Title)
		}
	}
}

func TestSampleAcrossKindsHandlesTheEdges(t *testing.T) {
	if got := sampleAcrossKinds(nil, 10); got != nil {
		t.Fatalf("an empty catalogue returned %d works", len(got))
	}
	if got := sampleAcrossKinds(catalogueFixture(2, 2), 0); got != nil {
		t.Fatalf("a cap of zero returned %d works", len(got))
	}
	all := catalogueFixture(2, 3)
	if got := sampleAcrossKinds(all, 100); len(got) != len(all) {
		t.Fatalf("a cap above the catalogue returned %d of %d works", len(got), len(all))
	}
}
