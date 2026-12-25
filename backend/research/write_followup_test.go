package research

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/database/store"
)

func TestNormalizedLensKeepsKnownValuesOnly(t *testing.T) {
	cases := map[string]string{
		"principal_tension": "principal_tension",
		" BOTH_SIDES ":      "both_sides",
		"what_would_shift":  "what_would_shift",
		"evidence_supports": "evidence_supports",
		"remains_to_test":   "remains_to_test",
		"winner":            "",
		"":                  "",
	}
	for input, want := range cases {
		if got := normalizedLens(input); got != want {
			t.Errorf("normalizedLens(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestWriteFollowUpGuidanceOnlyForStagedAims(t *testing.T) {
	var plain strings.Builder
	writeFollowUpGuidance(&plain, "How did the strike unfold?")
	if plain.Len() != 0 {
		t.Fatalf("plain question gained follow-up guidance: %q", plain.String())
	}

	var disagreement strings.Builder
	writeFollowUpGuidance(&disagreement, "Resolve the disagreement over scale: Iran aids Ansar Allah (against involvement is limited)")
	got := disagreement.String()
	if !strings.Contains(got, "suggested focus") || !strings.Contains(got, "section title") {
		t.Fatalf("disagreement guidance missing suggestion framing or title guidance: %q", got)
	}
	if strings.Contains(got, "open questions") {
		t.Fatalf("disagreement guidance should not claim open questions: %q", got)
	}

	var open strings.Builder
	writeFollowUpGuidance(&open, "Please address these open questions:\n- Which edition?")
	gotOpen := open.String()
	if !strings.Contains(gotOpen, "evidence_supports") || !strings.Contains(gotOpen, "section title") {
		t.Fatalf("open-question guidance missing lenses or title guidance: %q", gotOpen)
	}
}

func TestAssembleKeepsKnownLensAndDropsUnknown(t *testing.T) {
	rows := []store.EvidenceRow{
		{ChunkID: 11, Title: "River Notes", SourceName: "Example Gazette", Quote: "It named a relation."},
		{ChunkID: 12, Title: "Other Notes", SourceName: "Example Gazette", Quote: "It fell."},
	}
	plan := samplePlan()
	draft := writeDraft{Summary: "It narrowed [11]."}
	draft.Sections = append(draft.Sections,
		draftSection{
			SubQuestionID: "q1", Title: "Tension", Lens: "principal_tension",
			Paragraphs: []string{"Supported claim [11]."}, Evidence: [][]int64{{11}},
		},
		draftSection{
			SubQuestionID: "q1", Title: "Other", Lens: "the winner is clear",
			Paragraphs: []string{"Second supported claim [12]."}, Evidence: [][]int64{{12}},
		},
	)
	rep, err := assemble(store.ResearchJob{Question: "q", Method: "literature-review"}, plan, draft, sourcesOf(rows))
	if err != nil {
		t.Fatalf("assemble: %v", err)
	}
	if len(rep.Sections) != 2 {
		t.Fatalf("sections %d", len(rep.Sections))
	}
	if rep.Sections[0].Lens != "principal_tension" {
		t.Errorf("known lens lost: %q", rep.Sections[0].Lens)
	}
	if rep.Sections[1].Lens != "" {
		t.Errorf("unknown lens kept: %q", rep.Sections[1].Lens)
	}
}
