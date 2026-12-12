package clarify

import (
	"strings"
	"testing"
)

func specificsPassage(text string) Passage {
	return Passage{Number: 1, Title: "A Work", Text: text}
}

func TestUngroundedSpecifics_ignoresAQuoteBoundaryPunctuation(t *testing.T) {
	supplied := "They confront each other, but not in the service of a higher unity. " +
		"Governed by a purely Aristotelian logic, they follow the dictates of mutual exclusion."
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
