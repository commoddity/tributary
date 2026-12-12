package clarify

import (
	"strings"
	"testing"
)

func specificsPassage(text string) Passage {
	return Passage{Number: 1, Title: "A Work", Text: text}
}

// TestUngroundedSpecifics_ignoresAQuoteBoundaryPunctuation is the guard on a check that
// cried wolf on 20 of 80 quotations in a measured run.
//
// An answer quoting a span mid-sentence naturally ends it with the punctuation of its own
// sentence: "…service of a higher unity," where the source reads "…service of a higher
// unity." The words are verbatim. A containment test that includes the trailing comma
// reports the whole quotation as invented, and a reader who checks it by eye finds the
// passage and concludes the check is broken — which is worse than not having it, because the
// real findings get dismissed with the false ones.
func TestUngroundedSpecifics_ignoresAQuoteBoundaryPunctuation(t *testing.T) {
	supplied := "They confront each other, but not in the service of a higher unity. " +
		"Governed by a purely Aristotelian logic, they follow the dictates of mutual exclusion."
	// The answer quotes the span and ends it with a comma, as it would mid-sentence.
	answer := `As the passage puts it, they "confront each other, but not in the service of a ` +
		`higher unity," which is the whole point about mutual exclusion.`

	got := UngroundedSpecifics(answer, []Passage{specificsPassage(supplied)})
	for _, u := range got {
		if u.Kind == UngroundedQuote {
			t.Fatalf("a verbatim quotation was reported as unsourced because of its trailing "+
				"punctuation: %q", u.Value)
		}
	}
}

// TestUngroundedSpecifics_stillCatchesAnAlteredQuote is the other half: dropping boundary
// punctuation must not make the check pass a quotation whose words differ.
func TestUngroundedSpecifics_stillCatchesAnAlteredQuote(t *testing.T) {
	supplied := "They confront each other, but not in the service of a higher unity. " +
		"Governed by a purely Aristotelian logic, they follow the dictates of mutual exclusion."
	// "harmony" where the source says "unity" — one word changed, same length.
	answer := `As the passage puts it, they "confront each other, but not in the service of a ` +
		`higher harmony," which is the whole point about mutual exclusion.`

	got := UngroundedSpecifics(answer, []Passage{specificsPassage(supplied)})
	var found bool
	for _, u := range got {
		if u.Kind == UngroundedQuote && strings.Contains(u.Value, "higher harmony") {
			found = true
		}
	}
	if !found {
		t.Fatalf("an altered quotation was accepted; got %v", got)
	}
}

// TestUngroundedSpecifics_ignoresAnApostropheDifference covers the same class: the answer
// writes "colonist's" where the extraction has "colonists", which is one character and no
// difference in meaning. Quote normalisation already removes apostrophes, so this asserts the
// normalisation is actually applied on both sides of the comparison.
func TestUngroundedSpecifics_ignoresAnApostropheDifference(t *testing.T) {
	supplied := "My life is worth as much as the colonists, his look can no longer strike fear " +
		"into me or nail me to the spot and his voice can no longer petrify me."
	answer := `The narrator concludes that "my life is worth as much as the colonist's," and ` +
		`that fear has gone.`

	got := UngroundedSpecifics(answer, []Passage{specificsPassage(supplied)})
	for _, u := range got {
		if u.Kind == UngroundedQuote && strings.Contains(u.Value, "worth as much") {
			t.Fatalf("an apostrophe difference made a verbatim quotation unsourced: %q", u.Value)
		}
	}
}

// TestUngroundedSpecifics_stillCatchesAnAbsentQuote keeps the check from being weakened into
// uselessness: text that is nowhere in the passages must still be reported.
func TestUngroundedSpecifics_stillCatchesAnAbsentQuote(t *testing.T) {
	supplied := "They confront each other, but not in the service of a higher unity."
	answer := `As the passage puts it, "a wholly different formulation appears in this place ` +
		`entirely," which settles the matter.`

	got := UngroundedSpecifics(answer, []Passage{specificsPassage(supplied)})
	var found bool
	for _, u := range got {
		if u.Kind == UngroundedQuote && strings.Contains(u.Value, "wholly different formulation") {
			found = true
		}
	}
	if !found {
		t.Fatalf("an invented quotation was accepted; got %v", got)
	}
}
