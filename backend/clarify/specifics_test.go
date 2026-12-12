package clarify

import (
	"strings"
	"testing"
)

// TestUngroundedSpecifics_catchesTheMeasuredFailure is built from a real answer.
func TestUngroundedSpecifics_catchesTheMeasuredFailure(t *testing.T) {
	passages := []Passage{
		{Number: 1, Text: "The agency recommends reforms that raise prices for households."},
		{Number: 2, Text: "The region's debt restructuring has been contested in the assembly."},
	}
	answer := `The agency is "one manifestation of outside pressure" [1]. ` +
		`The same outlet headlines a report "Regional Levies Have Raised Grain ` +
		`Prices Across the Basin," glossing it as an external body overriding ` +
		`local decisions. A named correspondent makes the argument [2].`

	found := UngroundedSpecifics(answer, passages)
	got := make([]string, 0, len(found))
	for _, u := range found {
		got = append(got, u.String())
	}

	joined := strings.Join(got, "\n")
	if !strings.Contains(joined, "Raised Grain") {
		t.Errorf("did not flag the unsourced headline; flagged: %v", got)
	}
}

// TestUngroundedSpecifics_allowsWhatThePassagesContain is the false-positive guard.
// A check that fires on every proper noun would be noise and would be ignored.
func TestUngroundedSpecifics_allowsWhatThePassagesContain(t *testing.T) {
	passages := []Passage{
		{Number: 1, Text: "A. Writer argues the regional fund is one form of " +
			"outside pressure."},
	}
	answer := `Writer argues the regional fund is a form of outside pressure [1].`
	if got := UngroundedSpecifics(answer, passages); len(got) != 0 {
		t.Fatalf("flagged content the passage contains: %v", got)
	}
}

// TestUngroundedSpecifics_ignoresProseAndMarkers records that ordinary words and
// citation markers are not specifics.
func TestUngroundedSpecifics_ignoresProseAndMarkers(t *testing.T) {
	passages := []Passage{{Number: 1, Text: "The rate falls as labour becomes more productive."}}
	answer := "The rate falls as labour becomes more productive [1]."
	if got := UngroundedSpecifics(answer, passages); len(got) != 0 {
		t.Fatalf("flagged ordinary prose: %v", got)
	}
}

func TestUngroundedSpecifics_wrappedPassageStillCounts(t *testing.T) {
	passages := []Passage{{
		Number: 1,
		Text: "The campaign culminated in a military attack against\n" +
			"Venezuela on January 3, 2026, which the source calls decisive.",
	}}
	answer := `The source says it "culminated in a military attack against Venezuela on January 3, 2026" [1].`
	if got := UngroundedSpecifics(answer, passages); len(got) != 0 {
		t.Fatalf("a quote spanning a line break was reported absent: %v", got)
	}
}

// TestUngroundedSpecifics_ignoresQuotedOrdinaryProse records that a quotation need not
// be a headline. Flagging every quotation as an unsourced headline made the check fire
// on almost every answer.
func TestUngroundedSpecifics_ignoresQuotedOrdinaryProse(t *testing.T) {
	passages := []Passage{{Number: 1, Text: "It was not greed. It was survival, the source insists."}}
	answer := `The account is blunt: "It was not greed. It was survival," the passage says [1].`
	if got := UngroundedSpecifics(answer, passages); len(got) != 0 {
		t.Fatalf("quoted prose present in the passage was flagged: %v", got)
	}
}
