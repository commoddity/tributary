package evals_test

import (
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
)

// readingQuestion is a research-mode question whose three reading dimensions apply.
func readingQuestion() evals.Question {
	return evals.Question{
		ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral,
		Mode: evals.ModeResearch, Question: "What is X?", Notes: "y",
	}
}

// TestJudgeReading_retriesAMissingCheck is the contract that keeps a malformed reply
// from failing an answer: a reply missing one check id is a parse error whose text
// the retry rule recognises, so the second attempt is used.
func TestJudgeReading_retriesAMissingCheck(t *testing.T) {
	q := readingQuestion()
	complete := readingVerdictForTest(q, evals.DimDialecticalStructure)

	// Drop the first check id out of the dialectical verdict.
	broken := strings.Replace(complete, `{"id":"DS-F1",`, `{"id":"DS-F2",`, 1)
	if broken == complete {
		t.Fatal("the fixture did not contain DS-F1")
	}

	h := newHarness(t, harnessOpts{
		questions: []evals.Question{q},
		// The main call succeeds, then sense accuracy, then dialectical structure is
		// malformed and retried, then analytic depth.
		readingReplies: []string{
			readingVerdictForTest(q, evals.DimSenseAccuracy),
			broken,
			complete,
			readingVerdictForTest(q, evals.DimAnalyticDepth),
		},
	})
	report, err := h.runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	ans := report.Questions[0]
	if ans.Err != "" {
		t.Fatalf("answer error: %s", ans.Err)
	}
	// One retry is recorded against the answer, which is how a run of malformed
	// reading replies stays visible.
	if ans.JudgementAttempts != 1 {
		t.Fatalf("main attempts = %d, want 1: the reading retry is the reading call's",
			ans.JudgementAttempts)
	}
	var found bool
	for _, v := range ans.Judgement.Verdicts {
		if v.Dimension != evals.DimDialecticalStructure {
			continue
		}
		found = true
		if v.Level != 3 {
			t.Fatalf("dialectical level = %d, want 3 after the retry", v.Level)
		}
	}
	if !found {
		t.Fatal("no dialectical verdict was recorded")
	}
}

// TestParseJudgementFor_reportsAnUnknownCheck keeps a judge that invents a check from
// being quietly believed: the id is not in the catalogue, so the reply is retried.
func TestParseJudgementFor_reportsAnUnknownCheck(t *testing.T) {
	q := readingQuestion()
	complete := judgeJSONFor(q)
	broken := strings.Replace(complete, `{"id":"AD-F1",`, `{"id":"AD-F9",`, 1)

	_, err := evals.ParseJudgementFor(broken, q)
	if err == nil {
		t.Fatal("a reply naming an invented check was accepted")
	}
	if !strings.Contains(err.Error(), "did not score") && !strings.Contains(err.Error(), "unknown check") {
		t.Fatalf("error %q does not name the missing check", err)
	}
	if !evals.ShouldRetryJudgement(model.GenerateRequest{}, err) {
		t.Fatalf("error %q is not retried, so one bad id fails the answer", err)
	}
}

// TestParseJudgementFor_aPresentCheckNeedsAQuote is the rule that makes a quote worth
// asking for: a fault asserted with no quote cannot be checked, so it is malformed.
func TestParseJudgementFor_aPresentCheckNeedsAQuote(t *testing.T) {
	q := readingQuestion()
	broken := strings.Replace(judgeJSONFor(q),
		`{"id":"DS-F1","present":false,"quote":"","note":"ok"}`,
		`{"id":"DS-F1","present":true,"quote":"","note":"ok"}`, 1)
	_, err := evals.ParseJudgementFor(broken, q)
	if err == nil {
		t.Fatal("a present fault with no quote was accepted")
	}
	if !strings.Contains(err.Error(), "no quote") {
		t.Fatalf("error = %v", err)
	}
}

// TestScoreJudgement_ignoresTheJudgesPass is the core of the change: a reading
// dimension's level comes from its checks, so a reply that also says `pass: true`
// cannot lift a report that stacked its points.
func TestScoreJudgement_ignoresTheJudgesPass(t *testing.T) {
	q := readingQuestion()
	// A reply that claims a pass on every dimension while showing the stacking fault.
	raw := strings.Replace(judgeJSONFor(q),
		`{"id":"DS-F1","present":false,"quote":"","note":"ok"}`,
		`{"id":"DS-F1","present":true,"quote":"`+harnessAnswerQuote+`","note":"stacks"}`, 1)
	raw = strings.Replace(raw, `"dimension":"dialectical_structure","checks"`,
		`"dimension":"dialectical_structure","pass":true,"checks"`, 1)

	j, err := evals.ParseJudgementFor(raw, q)
	if err != nil {
		t.Fatalf("ParseJudgementFor: %v", err)
	}
	j, err = evals.ScoreJudgement(j, q, answerText)
	if err != nil {
		t.Fatalf("ScoreJudgement: %v", err)
	}
	found := false
	for _, v := range j.Verdicts {
		if v.Dimension != evals.DimDialecticalStructure {
			continue
		}
		found = true
		if v.Level != 1 {
			t.Fatalf("level = %d, want 1 for a verified hard fault", v.Level)
		}
		if v.Pass {
			t.Fatal("the judge's own pass overrode the verified hard fault")
		}
	}
	if !found {
		t.Fatal("the dialectical verdict is missing")
	}
	if j.PassedFor(q) {
		t.Fatal("a judgement with a level-1 reading dimension reported a pass")
	}
}

// TestScoreJudgement_carriesTheVerifiedChecks pins that the verdict keeps the
// evidence, so a reader can see which quote decided the level.
func TestScoreJudgement_carriesTheVerifiedChecks(t *testing.T) {
	q := readingQuestion()
	j, err := evals.ParseJudgementFor(judgeJSONFor(q), q)
	if err != nil {
		t.Fatalf("ParseJudgementFor: %v", err)
	}
	j, err = evals.ScoreJudgement(j, q, answerText)
	if err != nil {
		t.Fatalf("ScoreJudgement: %v", err)
	}
	for _, v := range j.Verdicts {
		if v.Dimension != evals.DimAnalyticDepth {
			continue
		}
		if len(v.Checks) != 4 {
			t.Fatalf("checks = %d, want the four analytic-depth checks", len(v.Checks))
		}
		if v.Level != 3 {
			t.Fatalf("level = %d, want 3", v.Level)
		}
		if v.UnverifiedQuotes != 0 {
			t.Fatalf("unverified quotes = %d, want 0: every requirement quoted the answer", v.UnverifiedQuotes)
		}
		if !v.Untargeted {
			t.Fatal("a question with no targets was not marked untargeted")
		}
		return
	}
	t.Fatal("the analytic depth verdict is missing")
}

// TestPlainLLM_keepsAPassFailAnalyticDepth is the guard on the comparison arm: the
// plain-model answer has no sources, so it keeps a holistic verdict and must not be
// held to a quote-per-check contract it can never satisfy.
func TestPlainLLM_keepsAPassFailAnalyticDepth(t *testing.T) {
	q := evals.Question{
		ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral,
		Mode: evals.ModeResearch, Question: "What is X?", Notes: "y",
	}
	for _, d := range evals.UngroundedJudgeDimensions(q) {
		if evals.IsReadingDimension(d) && d != evals.DimAnalyticDepth {
			t.Fatalf("%s should not be judged on the plain-model arm", d)
		}
	}
	// One plain verdict per dimension is a complete reply for this arm.
	raw := `{"verdicts":[`
	parts := make([]string, 0, 5)
	for _, d := range evals.UngroundedJudgeDimensions(q) {
		parts = append(parts, `{"dimension":"`+string(d)+`","pass":true,"note":"n"}`)
	}
	raw += strings.Join(parts, ",") + `],"summary":"s"}`
	if _, err := evals.ParseUngroundedJudgement(raw, q); err != nil {
		t.Fatalf("a plain-model judgement was rejected: %v", err)
	}
}
