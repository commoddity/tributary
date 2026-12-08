package reading

import (
	"strings"
	"testing"
)

func TestNormalizeQuote(t *testing.T) {
	got := NormalizeQuote("  Alpha   “Bravo”  ")
	want := "alpha bravo"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

// TestNormalizeQuote_hyphenation is the regression for valid quotations being rejected
// because the corpus keeps PDF line-break hyphens.
//
// Books were extracted from PDFs, where a word broken across a line keeps the hyphen:
// "liv-ing". A model tidying the quotation writes "living", which used to fail the substring
// test and drop a correct citation.
func TestNormalizeQuote_hyphenation(t *testing.T) {
	tests := []struct {
		name    string
		passage string
		quote   string
		want    bool
	}{
		{
			name:    "a tidied quote matches hyphenated text",
			passage: "objectified labour confronts liv-ing labour within the process",
			quote:   "objectified labour confronts living labour",
			want:    true,
		},
		{
			name:    "a quote keeping the hyphen also matches",
			passage: "objectified labour confronts liv-ing labour within the process",
			quote:   "objectified labour confronts liv-ing labour",
			want:    true,
		},
		{
			name:    "a hyphenated quote matches clean text",
			passage: "the real subsumption of labor to capital",
			quote:   "the real sub-sumption of labor",
			want:    true,
		},
		{
			name:    "a genuine compound still matches itself",
			passage: "the use-value of the commodity",
			quote:   "the use-value of the commodity",
			want:    true,
		},
		{
			name:    "folding does not make different words equal",
			passage: "objectified labour confronts living labour",
			quote:   "objectified labour confronts leaving labour",
			want:    false,
		},
		{
			name:    "a number range keeps its dash and still matches",
			passage: "the years 1861-63 saw the manuscripts",
			quote:   "the years 1861-63",
			want:    true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Contains(NormalizeQuote(tt.passage), NormalizeQuote(tt.quote))
			if got != tt.want {
				t.Fatalf("contains = %v, want %v\n passage: %q\n quote: %q",
					got, tt.want, NormalizeQuote(tt.passage), NormalizeQuote(tt.quote))
			}
		})
	}
}

// TestQuoteAppears_ignoresBoundaryPunctuation is the guard on a check that cried wolf.
//
// A model quoting a span mid-sentence naturally ends it with the punctuation of its own
// sentence: "…service of a higher unity," where the source reads "…service of a higher
// unity." The words are verbatim. A comparison that includes the trailing comma reports the
// whole quotation as invented, and a reader who checks it by eye finds the passage and
// concludes the check is broken — which is worse than not having it, because the real
// findings get dismissed with the false ones.
func TestQuoteAppears_ignoresBoundaryPunctuation(t *testing.T) {
	passage := "They confront each other, but not in the service of a higher unity. " +
		"Governed by a purely Aristotelian logic, they follow the dictates of mutual exclusion."
	quote := "confront each other, but not in the service of a higher unity,"
	if !QuoteAppears(quote, passage) {
		t.Fatal("a verbatim quotation was rejected over its trailing punctuation")
	}
}

// TestQuoteAppears_ignoresAnApostropheDifference covers the same class: the model writes
// "colonist's" where the extraction has "colonists", which is one character and no
// difference in meaning.
func TestQuoteAppears_ignoresAnApostropheDifference(t *testing.T) {
	passage := "My life is worth as much as the colonists, his look can no longer strike fear " +
		"into me or nail me to the spot."
	quote := "my life is worth as much as the colonist's,"
	if !QuoteAppears(quote, passage) {
		t.Fatal("an apostrophe difference made a verbatim quotation fail")
	}
}

// TestQuoteAppears_stillCatchesAnAlteredWord is the other half: dropping boundary punctuation
// must not make the check pass a quotation whose words differ.
func TestQuoteAppears_stillCatchesAnAlteredWord(t *testing.T) {
	passage := "They confront each other, but not in the service of a higher unity."
	quote := "confront each other, but not in the service of a higher harmony"
	if QuoteAppears(quote, passage) {
		t.Fatal("an altered quotation was accepted")
	}
}

// TestQuoteAppears_stillCatchesAnAbsentQuote keeps the check from being weakened into
// uselessness: text that is nowhere in the passage must still be rejected.
func TestQuoteAppears_stillCatchesAnAbsentQuote(t *testing.T) {
	passage := "They confront each other, but not in the service of a higher unity."
	quote := "a wholly different formulation appears in this place entirely"
	if QuoteAppears(quote, passage) {
		t.Fatal("an invented quotation was accepted")
	}
}

// TestQuoteAppears_rejectsAnEmptyQuote stops an empty quotation counting as present, which
// would make every empty citation look verified.
func TestQuoteAppears_rejectsAnEmptyQuote(t *testing.T) {
	if QuoteAppears("   ", "any passage at all") {
		t.Fatal("an empty quotation was accepted")
	}
}

// TestQuoteAppears_requiresWordOrder keeps the loose test from matching a bag of words: a
// quotation whose words are all present but in the wrong order is not the source's sentence.
func TestQuoteAppears_requiresWordOrder(t *testing.T) {
	passage := "the peasantry led the struggle in the north"
	quote := "the struggle led the peasantry in the north"
	if QuoteAppears(quote, passage) {
		t.Fatal("a reordered sentence was accepted as a quotation")
	}
}
