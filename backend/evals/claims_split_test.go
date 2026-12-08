package evals

import (
	"strings"
	"testing"
)

// TestExtractClaims_doesNotSplitADecimal is a correctness bug in the instrument, not a
// nicety.
//
// The extractor used to split on any full stop, so "settled 99.1% in roubles" became two
// claims: "settled 99." and "1% in roubles". The judge then correctly reported that the
// second one is wrong, and the answer was recorded as having asserted a figure it never
// wrote. One measured run produced exactly that finding, and it was false.
func TestExtractClaims_doesNotSplitADecimal(t *testing.T) {
	answer := "Settled 99.1% in roubles and yuan according to a November report. " +
		"Alternative infrastructure such as CIPS and SPFS is incipient but structural."
	claims := ExtractClaims(answer, 12)

	for _, c := range claims {
		if len(strings.Fields(c)) < 6 {
			t.Fatalf("a fragment shorter than a sentence was kept as a claim: %q", c)
		}
		if strings.HasPrefix(strings.TrimSpace(c), "1% in roubles") {
			t.Fatalf("the decimal was split into a false claim: %q", c)
		}
	}
	// The full figure must survive intact in some claim.
	var found bool
	for _, c := range claims {
		if strings.Contains(c, "99.1%") {
			found = true
		}
	}
	if !found {
		t.Fatalf("no claim contains the full figure 99.1%%: %v", claims)
	}
}

// TestExtractClaims_doesNotSplitAnAbbreviation keeps the same class of false finding out of
// the report: "e.g." and "i.e." and "U.S." end in a full stop that is not a sentence end.
func TestExtractClaims_doesNotSplitAnAbbreviation(t *testing.T) {
	answer := "The programme began in the U.S. and then spread to allies, e.g. the " +
		"Netherlands and Denmark, which adopted it within two years of the first agreement."
	claims := ExtractClaims(answer, 12)

	for _, c := range claims {
		trimmed := strings.TrimSpace(c)
		if strings.HasSuffix(trimmed, " U.S.") || strings.HasSuffix(trimmed, " e.g.") {
			t.Fatalf("the sentence was cut at an abbreviation: %q", c)
		}
	}
}

// TestExtractClaims_splitsRealSentences is the other half: the fix must not merge two
// sentences into one claim, which would make a claim harder to verify than the answer.
//
// Each sentence is long enough to clear the fragment floor, so this tests the splitter
// rather than the length filter.
func TestExtractClaims_splitsRealSentences(t *testing.T) {
	answer := "The first mechanism is dispossession of land from the peasantry. " +
		"The second mechanism is the ongoing subordination of labour through the wage. " +
		"Both mechanisms operate at once across the periphery."
	claims := ExtractClaims(answer, 12)
	if len(claims) != 3 {
		t.Fatalf("got %d claims from three sentences: %v", len(claims), claims)
	}
}

// TestExtractClaims_keepsTheFinalSentence stops a truncation at the last full stop from
// dropping the sentence that carries the conclusion.
func TestExtractClaims_keepsTheFinalSentence(t *testing.T) {
	answer := "The argument runs through three works. It concludes that the relation persists."
	claims := ExtractClaims(answer, 12)
	var found bool
	for _, c := range claims {
		if strings.Contains(c, "relation persists") {
			found = true
		}
	}
	if !found {
		t.Fatalf("the final sentence was dropped: %v", claims)
	}
}
