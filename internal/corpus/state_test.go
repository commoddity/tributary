package corpus

import (
	"testing"

	"github.com/commoddity/tributary/internal/contract"
)

// A re-run must re-send an item whose source changed, even though nothing else
// about it moved.
//
// This is not hypothetical: an export sends one provider-wide `source.id` and
// puts the publication in `source.name`. When the importer learned to key on
// the name, the fingerprint still ignored it, so a corrected re-import skipped
// every stored document as unchanged and each citation kept the wrong
// publication. A field that decides a stored value belongs in the hash.
func TestFingerprintOfIncludesSourceName(t *testing.T) {
	base := Item{
		Kind:       contract.KindArticle,
		URL:        "https://example.test/an-article",
		Provider:   "example-feed",
		ExternalID: "one",
		Revision:   "r1",
		UpdatedAt:  "2026-04-25T16:22:21Z",
		Source:     Source{ID: "example-feed", Name: "Monthly Review", URL: "https://monthlyreview.org"},
	}

	same := base
	same.Source = Source{ID: "example-feed", Name: "Monthly Review", URL: "https://monthlyreview.org"}
	if got, want := fingerprintOf(base), fingerprintOf(same); got != want {
		t.Fatalf("identical items produced different fingerprints: %q vs %q", got, want)
	}

	other := base
	other.Source = Source{ID: "example-feed", Name: "Hood Communist", URL: "https://hoodcommunist.org"}
	if fingerprintOf(base) == fingerprintOf(other) {
		t.Fatal("a changed source name did not change the fingerprint, so a re-run would skip the document")
	}

	// Surrounding whitespace is not a real change; the stored name is trimmed.
	spaced := base
	spaced.Source = Source{ID: "example-feed", Name: "  Monthly Review  ", URL: "https://monthlyreview.org"}
	if fingerprintOf(base) != fingerprintOf(spaced) {
		t.Fatal("whitespace around the source name changed the fingerprint")
	}
}

// The locator still dominates: two different articles never collide.
func TestFingerprintOfDistinguishesLocators(t *testing.T) {
	a := Item{Kind: contract.KindArticle, URL: "https://example.test/a", Provider: "p", ExternalID: "a"}
	b := Item{Kind: contract.KindArticle, URL: "https://example.test/b", Provider: "p", ExternalID: "b"}
	if fingerprintOf(a) == fingerprintOf(b) {
		t.Fatal("different locators produced the same fingerprint")
	}
}
