package evals

import (
	"strings"
	"testing"
)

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

// TestExtractClaims_doesNotEndAClaimAtABareInteger covers the same bug from the other side.
func TestExtractClaims_doesNotEndAClaimAtABareInteger(t *testing.T) {
	for _, tc := range []struct {
		answer string
		figure string
	}{
		{
			answer: "To hold warming below the threshold, cumulative emissions must not exceed 1.27 trillion tons over the period, which the authors say leaves almost no room.",
			figure: "1.27 trillion",
		},
		{
			answer: "The party's vote share rose from 0.04 percent in the previous election to two percent, on the account given in the source material.",
			figure: "0.04 percent",
		},
		{
			answer: "The report converts that finding to roughly 4.5 deaths per thousand births, which is the figure it defends at length.",
			figure: "4.5 deaths",
		},
	} {
		claims := ExtractClaims(tc.answer, 12)
		var found bool
		for _, c := range claims {
			if strings.Contains(c, tc.figure) {
				found = true
			}
			if strings.HasSuffix(strings.TrimSpace(c), " 1.") || strings.HasSuffix(strings.TrimSpace(c), " 0.") {
				t.Fatalf("a claim was cut at a decimal: %q", c)
			}
		}
		if !found {
			t.Fatalf("the figure %q did not survive extraction from %q: %v", tc.figure, tc.answer, claims)
		}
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
