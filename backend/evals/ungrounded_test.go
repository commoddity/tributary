package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

// TestPlainLLM_isScoredWithoutCitationDimensions is the rule that makes the
// baseline a fair comparison: an answer produced with no retrieval cannot fail to
// cite what it was never given. Scoring it on citation precision would report a
// guaranteed zero and read as a retrieval defect.
func TestPlainLLM_isScoredWithoutCitationDimensions(t *testing.T) {
	q := evals.Question{
		ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral,
		Mode: evals.ModeResearch, Question: "What is X?", Notes: "It must say Y.",
	}
	dims := evals.UngroundedDimensions(q)
	for _, forbidden := range []evals.Dimension{
		evals.DimFaithfulness, evals.DimCitationPrecision, evals.DimCitationMechanics,
		evals.DimCitationScholarship, evals.DimAttributionCorrectness,
		evals.DimSectionFidelity, evals.DimProvenanceCompleteness,
	} {
		if contains(dims, forbidden) {
			t.Errorf("an ungrounded answer must not be scored on %q", forbidden)
		}
	}
	for _, required := range []evals.Dimension{
		evals.DimCompleteness, evals.DimAbstentionCorrectness,
		evals.DimComprehensiveness, evals.DimCriticalReflexivity, evals.DimAnalyticDepth,
	} {
		if !contains(dims, required) {
			t.Errorf("an ungrounded research answer must be scored on %q", required)
		}
	}
}

// TestPlainLLM_judgementEnforcesTheRubric checks the parser against the ungrounded
// rubric: a judgement carrying a citation dimension is rejected, because the model
// was marking a source it never saw.
func TestPlainLLM_judgementEnforcesTheRubric(t *testing.T) {
	q := evals.Question{
		ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral,
		Mode: evals.ModeResearch, Question: "What is X?", Notes: "It must say Y.",
	}
	want := evals.UngroundedJudgeDimensions(q)

	complete := judgementFor(want)
	if _, err := evals.ParseUngroundedJudgement(complete, q); err != nil {
		t.Fatalf("a complete ungrounded judgement was rejected: %v", err)
	}

	withCitations := judgementFor(append(append([]evals.Dimension{}, want...), evals.DimFaithfulness))
	if _, err := evals.ParseUngroundedJudgement(withCitations, q); err == nil {
		t.Fatal("an ungrounded judgement scoring faithfulness was accepted")
	}
}

// TestPlainLLM_makesNoRetrievalCall is the mechanical half of the baseline: it must
// not consult the corpus at all, or it is not a no-retrieval comparison.
func TestPlainLLM_makesNoRetrievalCall(t *testing.T) {
	q := evals.Question{
		ID: "q1", Kind: evals.KindLookup, Class: evals.ClassGeneral,
		Mode: evals.ModeGrounded, Question: "What is X?", Notes: "It must say Y.",
	}
	answer := "A long enough answer that names nothing from a corpus. [1]"
	judge := judgementFor(evals.UngroundedJudgeDimensions(q))
	h := newHarness(t, harnessOpts{
		questions: []evals.Question{q},
		answer:    answer,
		judge:     judge,
	})
	// A retriever that fails the test if it is ever called.
	h.runner = evals.NewRunner(evals.Options{
		Set:       evals.Set{Name: "s", Questions: []evals.Question{q}},
		Chain:     h.chain,
		Prompts:   prompts.Loader{},
		Prices:    model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2}}),
		MaxCost:   1,
		JudgeRole: model.RoleChat,
		Baseline:  evals.BaselinePlainLLM,
	})
	report, err := h.runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	ans := report.Questions[0]
	if ans.Err != "" {
		t.Fatalf("answer error: %s", ans.Err)
	}
	if len(ans.Passages) != 0 {
		t.Fatalf("plain_llm supplied %d passages; it must retrieve nothing", len(ans.Passages))
	}
	if contains(ans.Judgement.Dimensions(), evals.DimFaithfulness) {
		t.Fatal("plain_llm was judged on faithfulness, a source it never had")
	}
}

// judgementFor builds a complete judgement over exactly these dimensions.
func judgementFor(dims []evals.Dimension) string {
	parts := make([]string, 0, len(dims))
	for _, d := range dims {
		parts = append(parts, `{"dimension":"`+string(d)+`","pass":true,"note":"ok"}`)
	}
	return `{"verdicts":[` + strings.Join(parts, ",") + `],"summary":"s"}`
}
