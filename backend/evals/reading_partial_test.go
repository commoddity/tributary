// One dimension the judge cannot score costs that dimension alone, so a report
// that passed the others keeps its passing verdicts.
package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
)

func TestOneFailingReadingDimensionKeepsTheOthers(t *testing.T) {
	q := readingQuestion()

	noReason := `{"dimension":"analytic_depth","checks":[],"note":""}`
	h := newHarness(t, harnessOpts{
		questions: []evals.Question{q},
		readingReplies: []string{
			readingVerdictForTest(q, evals.DimSenseAccuracy),
			noReason,
			noReason,
			noReason,
			readingVerdictForTest(q, evals.DimDialecticalStructure),
		},
	})
	report, err := h.runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	ans := report.Questions[0]

	scored := map[evals.Dimension]bool{}
	for _, v := range ans.Judgement.Verdicts {
		scored[v.Dimension] = true
	}
	if !scored[evals.DimSenseAccuracy] {
		t.Fatal("the sense verdict was discarded because another dimension failed")
	}
	if !scored[evals.DimDialecticalStructure] {
		t.Fatal("the dialectical verdict was discarded because another dimension failed")
	}
	if !scored[evals.DimAnalyticDepth] {
		t.Fatal("the failing dimension left no verdict, so nothing records that it was unmeasured")
	}
	for _, v := range ans.Judgement.Verdicts {
		if v.Dimension != evals.DimAnalyticDepth {
			continue
		}
		if v.Pass {
			t.Fatal("an unmeasured dimension passed")
		}
		if !strings.Contains(v.Note, "not scored") {
			t.Fatalf("note = %q, want it to say why the dimension was not scored", v.Note)
		}
	}
}
