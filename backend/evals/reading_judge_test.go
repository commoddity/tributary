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

// TestCheckReading_rejectsComplementaryChecksBothPresent stops the contradiction the
// first catalogue produced: the judge faulted a report for having no chain while
// quoting the chain it found, on 12 of 21 items.
func TestCheckReading_rejectsComplementaryChecksBothPresent(t *testing.T) {
	q := readingQuestion()
	cases := []struct {
		name string
		dim  evals.Dimension
		both [2]string
	}{
		{name: "depth: no chain and a chain", dim: evals.DimAnalyticDepth,
			both: [2]string{"AD-F1", "AD-R2"}},
		{name: "dialectical: stacking and a relation", dim: evals.DimDialecticalStructure,
			both: [2]string{"DS-F1", "DS-R2"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checks := evals.ReadingChecksFor(q, tc.dim)
			parts := make([]string, 0, len(checks))
			for _, c := range checks {
				// Both halves of the pair present, every other check absent.
				present := c.ID == tc.both[0] || c.ID == tc.both[1]
				quote := ""
				if present {
					quote = answerText
				}
				parts = append(parts, `{"id":"`+c.ID+`","present":`+boolJSON(present)+
					`,"quote":"`+quote+`","note":"n"}`)
			}
			raw := `{"dimension":"` + string(tc.dim) + `","checks":[` + strings.Join(parts, ",") + `],"note":"n"}`
			full := `{"verdicts":[` + raw + `],"summary":"s"}`
			_, perr := evals.ParseJudgementFor(full, q)
			if perr == nil {
				t.Fatalf("%s and %s were both accepted", tc.both[0], tc.both[1])
			}
			if !strings.Contains(perr.Error(), "cannot both be true") {
				t.Fatalf("error = %v, want it to name the contradiction", perr)
			}
			// A contradiction is a broken judgement, so it is retried rather than
			// failing the answer outright.
			if !evals.ShouldRetryJudgement(model.GenerateRequest{}, perr) {
				t.Fatalf("error %q is not retried", perr)
			}
		})
	}
}

// TestCheckReading_acceptsOneHalfOfEachPair keeps the guard from rejecting a valid
// reply: exactly one of the pair present is the shape a real verdict has.
func TestCheckReading_acceptsOneHalfOfEachPair(t *testing.T) {
	q := readingQuestion()
	for _, tt := range []struct {
		dim     evals.Dimension
		present string
	}{
		{evals.DimAnalyticDepth, "AD-F1"},
		{evals.DimAnalyticDepth, "AD-R2"},
		{evals.DimDialecticalStructure, "DS-F1"},
		{evals.DimDialecticalStructure, "DS-R2"},
	} {
		t.Run(string(tt.dim)+"/"+tt.present, func(t *testing.T) {
			// A complete judgement needs every judged dimension, so the reply is built
			// from the fixture and then this dimension's checks are replaced.
			raw := judgeJSONFor(q)
			checks := evals.ReadingChecksFor(q, tt.dim)
			parts := make([]string, 0, len(checks))
			for _, c := range checks {
				present := c.ID == tt.present
				quote := ""
				if present {
					quote = answerText
				}
				parts = append(parts, `{"id":"`+c.ID+`","present":`+boolJSON(present)+
					`,"quote":"`+quote+`","note":"n"}`)
			}
			want := `{"dimension":"` + string(tt.dim) + `","checks":[` +
				strings.Join(parts, ",") + `],"note":"n"}`
			got := `{"dimension":"` + string(tt.dim) + `","checks":[` +
				readingChecksJSON(q, tt.dim) + `],"note":"ok"}`
			if !strings.Contains(raw, got) {
				t.Fatalf("fixture shape changed; cannot substitute:\n%s", got)
			}
			raw = strings.Replace(raw, got, want, 1)
			if _, err := evals.ParseJudgementFor(raw, q); err != nil {
				t.Fatalf("a valid reply was rejected: %v", err)
			}
		})
	}
}

// readingChecksJSON is a dimension's fixture checks as they appear inside a verdict.
func readingChecksJSON(q evals.Question, d evals.Dimension) string {
	checks := make([]string, 0, 6)
	for _, c := range evals.ReadingChecksFor(q, d) {
		present := c.Kind == evals.CheckRequirement
		quote := ""
		if present {
			quote = harnessAnswerQuote
		}
		checks = append(checks, `{"id":"`+c.ID+`","present":`+boolJSON(present)+
			`,"quote":"`+quote+`","note":"ok"}`)
	}
	return strings.Join(checks, ",")
}

// TestJudgeReading_retriesAMissingCheck is the contract that keeps a malformed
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
	// DS-R2 must go absent too: "no sentence relates a claim" and "at least one does"
	// cannot both be true, and the parser now rejects that pair.
	raw := strings.Replace(judgeJSONFor(q),
		`{"id":"DS-F1","present":false,"quote":"","note":"ok"}`,
		`{"id":"DS-F1","present":true,"quote":"`+harnessAnswerQuote+`","note":"stacks"}`, 1)
	raw = strings.Replace(raw,
		`{"id":"DS-R2","present":true,"quote":"`+harnessAnswerQuote+`","note":"ok"}`,
		`{"id":"DS-R2","present":false,"quote":"","note":"no relation"}`, 1)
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
		if len(v.Checks) != 3 {
			t.Fatalf("checks = %d, want the three analytic-depth checks", len(v.Checks))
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
