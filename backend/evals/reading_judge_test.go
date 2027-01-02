package evals_test

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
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
				readingChecksJSON(q, tt.dim) + `],"note":"decided by \"` + harnessAnswerQuote + `\""}`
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
			`,"quote":"`+quote+`","note":"decided by the answer"}`)
	}
	return strings.Join(checks, ",")
}

// TestJudgeReading_retriesAMissingCheck is the contract that keeps a malformed
// from failing an answer: a reply missing one check id is a parse error whose text
// the retry rule recognises, so the second attempt is used.
func TestJudgeReading_retriesAMissingCheck(t *testing.T) {
	q := readingQuestion()
	complete := readingVerdictForTest(q, evals.DimDialecticalStructure)

	broken := strings.Replace(complete, `{"id":"DS-F1",`, `{"id":"DS-F2",`, 1)
	if broken == complete {
		t.Fatal("the fixture did not contain DS-F1")
	}

	h := newHarness(t, harnessOpts{
		questions: []evals.Question{q},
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

type promptCapturingCaller struct {
	requests []model.GenerateRequest
	reply    func(model.GenerateRequest) string
}

func (c *promptCapturingCaller) Generate(ctx context.Context, _ string, req model.GenerateRequest) (model.GenerateResponse, error) {
	c.requests = append(c.requests, req)
	return model.GenerateResponse{Text: c.reply(req), Provider: "fake", Model: "m"}, nil
}

func (c *promptCapturingCaller) Stream(context.Context, string, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

func TestJudgeReading_senseCallSeesOnlySenseTargets(t *testing.T) {
	q := targetsQuestion()
	caller := &promptCapturingCaller{reply: func(model.GenerateRequest) string {
		return readingVerdictForTest(q, evals.DimSenseAccuracy)
	}}
	chain := &model.Chain{
		Chat: []model.Hop{{Provider: "fake", Model: "m", Caller: caller}},
	}
	var loader prompts.Loader
	r := evals.NewRunner(evals.Options{
		Chain:     chain,
		Prompts:   loader,
		JudgeRole: model.RoleChat,
	})
	a := evals.Answer{QuestionID: q.ID, Text: answerText}
	if _, _, err := r.JudgeReading(t.Context(), q, a, evals.DimSenseAccuracy); err != nil {
		t.Fatalf("JudgeReading: %v", err)
	}
	if len(caller.requests) != 1 {
		t.Fatalf("requests = %d, want 1", len(caller.requests))
	}
	body := caller.requests[0].Messages[0].Content
	if !strings.Contains(body, "nation: a political machine; a colonial people; a spiritual discipline") {
		t.Fatalf("sense call prompt is missing the sense target:\n%s", body)
	}
	for _, banned := range []string{"### Tensions", "### Mechanisms", "Tensions the sources leave open", "Mechanisms the sources give"} {
		if strings.Contains(body, banned) {
			t.Fatalf("sense call prompt leaked another dimension via %q:\n%s", banned, body)
		}
	}
}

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

func TestParseJudgementFor_aPresentCheckNeedsAQuote(t *testing.T) {
	q := readingQuestion()
	broken := strings.Replace(judgeJSONFor(q),
		`{"id":"DS-F1","present":false,"quote":"","note":"decided by the answer"}`,
		`{"id":"DS-F1","present":true,"quote":"","note":"decided by the answer"}`, 1)
	_, err := evals.ParseJudgementFor(broken, q)
	if err == nil {
		t.Fatal("a present fault with no quote was accepted")
	}
	if !strings.Contains(err.Error(), "no quote") {
		t.Fatalf("error = %v", err)
	}
}

func TestScoreJudgement_ignoresTheJudgesPass(t *testing.T) {
	q := readingQuestion()
	raw := strings.Replace(judgeJSONFor(q),
		`{"id":"DS-F1","present":false,"quote":"","note":"decided by the answer"}`,
		`{"id":"DS-F1","present":true,"quote":"`+harnessAnswerQuote+`","note":"stacks"}`, 1)
	raw = strings.Replace(raw,
		`{"id":"DS-R2","present":true,"quote":"`+harnessAnswerQuote+`","note":"decided by the answer"}`,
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
