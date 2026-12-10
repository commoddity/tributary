package evals

import (
	"strings"
	"testing"
)

// TestRenderReplayReport_statesAgreement checks the document answers the one question a replay
// exists to ask: given the same plan and the same evidence, does the writer say the same thing?
func TestRenderReplayReport_statesAgreement(t *testing.T) {
	same := "The surplus is drained by unequal exchange [1][2]. The state mediates the relation [3]."
	doc := RenderReplayReport(ReplayComparison{
		JobID: "abc", Method: "literature-review", Question: "q", Temp: 0,
		Original: same,
		Replays:  []string{same, same},
	})

	for _, want := range []string{"Replay", "Agreement", "100%", "stored report vs replay"} {
		if !strings.Contains(doc, want) {
			t.Errorf("the document does not state %q:\n%s", want, doc)
		}
	}
	if !strings.Contains(doc, "not a quality score") {
		t.Error("the document does not say what the number is not")
	}
}

// TestRenderReplayReport_showsLowAgreement checks a paraphrase is reported as low overlap rather
// than being averaged into a reassuring figure.
func TestRenderReplayReport_showsLowAgreement(t *testing.T) {
	a := "Unequal exchange drains surplus from the periphery [1]. Capital accumulates abroad [2]."
	b := "Primitive accumulation dispossessed peasants [7]. Legislation forced wages downward [8]."
	doc := RenderReplayReport(ReplayComparison{
		JobID: "abc", Method: "literature-review", Question: "q", Temp: -1,
		Replays: []string{a, b},
	})

	if !strings.Contains(doc, "provider default") {
		t.Error("an unset temperature is not stated")
	}
	if strings.Contains(doc, "100%") {
		t.Errorf("two unrelated reports reported total agreement:\n%s", doc)
	}
	if !strings.Contains(doc, "1 / 2") && !strings.Contains(doc, "2 / 2") {
		t.Errorf("the citation counts are missing:\n%s", doc)
	}
}

// TestRenderReplayReport_refusesOneRun stops a single replay being presented as a comparison.
func TestRenderReplayReport_refusesOneRun(t *testing.T) {
	doc := RenderReplayReport(ReplayComparison{JobID: "abc", Replays: []string{"one"}})
	if !strings.Contains(doc, "at least two") {
		t.Fatalf("one replay produced a comparison:\n%s", doc)
	}
}

// TestWordOverlap_ignoresFillerAndOrder checks the measure does what the document claims: a
// reordered paraphrase shares most of its content words, and short connectives do not count.
func TestWordOverlap_ignoresFillerAndOrder(t *testing.T) {
	a := "the surplus is drained by unequal exchange"
	b := "unequal exchange drains the surplus"
	if got := wordOverlap(a, b); got < 0.5 {
		t.Fatalf("a reordered paraphrase scored %.2f, want most of its words shared", got)
	}
	// Two documents of entirely different content words must not overlap.
	if got := wordOverlap("surplus extraction periphery", "legislation wages parliament"); got != 0 {
		t.Fatalf("unrelated documents scored %.2f, want 0", got)
	}
}

// TestCountCitations_distinctMarkers checks the citation count is distinct markers, not
// occurrences: a report citing [3] five times selected one passage.
func TestCountCitations_distinctMarkers(t *testing.T) {
	got := countCitations("a [1] b [2] c [1] d [12]")
	if got != 3 {
		t.Fatalf("countCitations = %d, want 3 distinct markers", got)
	}
}
