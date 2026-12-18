package corpus

import (
	"testing"

	"github.com/commoddity/tributary/backend/contract"
)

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

func TestFingerprintOfIncludesTheJournalismMark(t *testing.T) {
	base := Item{
		Kind:     contract.KindArticle,
		URL:      "https://example.test/an-article",
		Provider: "example-feed",
		Source:   Source{ID: "example-feed", Name: "Monthly Review", URL: "https://monthlyreview.org"},
	}
	marked := base
	marked.IsJournalism = true
	if fingerprintOf(base) == fingerprintOf(marked) {
		t.Fatal("a changed mark did not change the fingerprint, so a re-run would keep the old stored value")
	}
}

func TestExtractorVersionReflectsAttribution(t *testing.T) {
	if extractorVersion != "t77-v6" {
		t.Fatalf("extractorVersion = %q, want t77-v6 so a re-import rewrites rows with section paragraph offsets and valid dates", extractorVersion)
	}
	item := Item{Kind: contract.KindBook, URL: "https://example.test/book", Provider: "example-press"}
	if got := fingerprintOf(item); got == "" {
		t.Fatal("fingerprint is empty")
	}
}
