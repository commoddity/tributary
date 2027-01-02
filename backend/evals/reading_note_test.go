// A reading verdict whose checks each carry a reason is scored even when the reply
// omits the top-level summary note, because the evidence a reader argues with is the
// per-check reasoning.
package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func TestReadingVerdictWithoutATopLevelNoteIsScoredFromItsChecks(t *testing.T) {
	q := readingQuestion()
	checks := evals.ReadingChecksFor(q, evals.DimDialecticalStructure)

	parts := make([]string, 0, len(checks))
	for _, c := range checks {
		parts = append(parts, `{"id":"`+c.ID+`","present":false,"quote":"","note":"none found: \"`+harnessAnswerQuote+`\" does not show a fault"}`)
	}
	raw := `{"dimension":"dialectical_structure","checks":[` + strings.Join(parts, ",") + `],"note":""}`

	v, err := evals.ParseReadingVerdictFor(raw, evals.DimDialecticalStructure, checks)
	if err != nil {
		t.Fatalf("a verdict whose checks each give a reason was refused: %v", err)
	}
	if strings.TrimSpace(v.Note) == "" {
		t.Fatal("the verdict carries no reason, so it cannot be argued with")
	}
}

func TestReadingVerdictWithNoReasonAnywhereIsStillRefused(t *testing.T) {
	q := readingQuestion()
	checks := evals.ReadingChecksFor(q, evals.DimDialecticalStructure)

	parts := make([]string, 0, len(checks))
	for _, c := range checks {
		parts = append(parts, `{"id":"`+c.ID+`","present":false,"quote":"","note":""}`)
	}
	raw := `{"dimension":"dialectical_structure","checks":[` + strings.Join(parts, ",") + `],"note":""}`

	if _, err := evals.ParseReadingVerdictFor(raw, evals.DimDialecticalStructure, checks); err == nil {
		t.Fatal("a verdict with no reason anywhere was accepted")
	}
}
