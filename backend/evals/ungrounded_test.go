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

// TestPlainLLM_doesNotRunThePerClaimPass is the guard on a comparison that was
// silently poisoned.
//
// The per-claim pass verifies a quote against a supplied passage. An ungrounded
// answer has no passages by design, so running it there marks every claim
// unsupported — not because the answer was wrong but because there was nothing to
// check against. In one measured run that turned 209 of 209 claims into
// "unsupported", which reads as a catastrophic grounding failure in the very arm
// that exists to be the honest comparison.
func TestPlainLLM_doesNotRunThePerClaimPass(t *testing.T) {
	q := evals.Question{
		ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral,
		Mode: evals.ModeGrounded, Question: "What is X?", Notes: "It must say Y.",
	}
	// One long sentence, so ExtractClaims would find a claim to judge.
	answer := "Capital tends to concentrate because the larger firm can afford machinery that the smaller one cannot, and the advantage compounds over time."
	// Script the rubric judgement and then a claim reply, so the per-claim pass has
	// something to consume. Without the extra step the fake chain simply runs dry and
	// the pass is skipped for the wrong reason, which would make this test pass
	// whatever the code did.
	claimReply := `{"verdict":"supported","passage":1,"quote":"A passage.","note":"ok"}`
	h := newHarness(t, harnessOpts{
		questions:     []evals.Question{q},
		answer:        answer,
		judgeSequence: []string{judgementFor(evals.UngroundedJudgeDimensions(q)), claimReply, claimReply},
	})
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
	if ans.Claims != nil && ans.Claims.Judged > 0 {
		t.Fatalf("plain_llm ran a per-claim pass over %d claim(s) with no passages to verify them against, "+
			"so every claim is reported unsupported by construction", ans.Claims.Judged)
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
