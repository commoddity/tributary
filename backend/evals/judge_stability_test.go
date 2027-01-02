package evals_test

import (
	"context"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
)

func TestJudgeReading_pinsTemperatureAndSeed(t *testing.T) {
	q := readingQuestion()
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
	if len(caller.requests) == 0 {
		t.Fatal("no judge request was made")
	}
	req := caller.requests[0]
	if req.Temperature == nil || *req.Temperature != 0 {
		t.Fatalf("temperature = %v, want 0", req.Temperature)
	}
	if req.Seed == nil || *req.Seed != 0 {
		t.Fatalf("seed = %v, want 0", req.Seed)
	}
}

func TestJudgeReading_requiresQuotedEvidenceInTheNote(t *testing.T) {
	q := readingQuestion()
	checks := evals.ReadingChecksFor(q, evals.DimDialecticalStructure)

	build := func(note string, present bool, quote string) string {
		parts := make([]string, 0, len(checks))
		for _, c := range checks {
			p := present && c.Kind == evals.CheckRequirement
			qto := ""
			if p {
				qto = quote
			}
			parts = append(parts, `{"id":"`+c.ID+`","present":`+boolJSON(p)+`,"quote":"`+qto+`","note":"n"}`)
		}
		return `{"dimension":"dialectical_structure","checks":[` + strings.Join(parts, ",") +
			`],"note":"` + quoteJSON(note) + `"}`
	}

	if _, err := evals.ParseReadingVerdictFor(build("no evidence", true, ""), evals.DimDialecticalStructure, checks); err == nil {
		t.Fatal("a present check with no quote was accepted")
	} else if !evals.ShouldRetryJudgement(model.GenerateRequest{}, err) {
		t.Fatalf("a present check with no quote error %q is not retried", err)
	}

	if _, err := evals.ParseReadingVerdictFor(build("no sense faults found", false, ""), evals.DimDialecticalStructure, checks); err != nil {
		t.Fatalf("a clean verdict with no present checks was refused for lacking a quote: %v", err)
	}

	if _, err := evals.ParseReadingVerdictFor(build("no", true, answerText), evals.DimDialecticalStructure, checks); err != nil {
		t.Fatalf("a present check carrying the report's quote was refused: %v", err)
	}
}

func quoteJSON(s string) string {
	return strings.ReplaceAll(s, `"`, `\"`)
}

type voteScriptCaller struct {
	replies []string
	seen    int
}

func (c *voteScriptCaller) Generate(_ context.Context, _ string, req model.GenerateRequest) (model.GenerateResponse, error) {
	if strings.Contains(req.Messages[0].Content, "Checks to answer") {
		if c.seen >= len(c.replies) {
			return model.GenerateResponse{Text: "", Provider: "fake", Model: "m"}, nil
		}
		reply := c.replies[c.seen]
		c.seen++
		return model.GenerateResponse{Text: reply, Provider: "fake", Model: "m"}, nil
	}
	q := readingQuestion()
	return model.GenerateResponse{Text: mainJudgeJSONFor(q), Provider: "fake", Model: "m"}, nil
}

func (c *voteScriptCaller) Stream(context.Context, string, model.GenerateRequest) (model.Stream, error) {
	return nil, model.ErrNotConfigured
}

func verdictFor(q evals.Question, d evals.Dimension, pass bool) string {
	checks := evals.ReadingChecksFor(q, d)
	parts := make([]string, 0, len(checks))
	for _, c := range checks {
		present := pass && c.Kind == evals.CheckRequirement
		quote := ""
		if present {
			quote = answerText
		}
		parts = append(parts, `{"id":"`+c.ID+`","present":`+boolJSON(present)+
			`,"quote":"`+quote+`","note":"decided by \"`+harnessAnswerQuote+`\""}`)
	}
	return `{"dimension":"` + string(d) + `","checks":[` + strings.Join(parts, ",") +
		`],"note":"decided by \"` + harnessAnswerQuote + `\""}`
}

func TestJudgeReadingVotes_majorityWins(t *testing.T) {
	q := readingQuestion()
	pass := verdictFor(q, evals.DimDialecticalStructure, true)
	fail := verdictFor(q, evals.DimDialecticalStructure, false)

	caller := &voteScriptCaller{replies: []string{fail, pass, pass}}
	chain := &model.Chain{
		Chat: []model.Hop{{Provider: "fake", Model: "m", Caller: caller}},
	}
	var loader prompts.Loader
	r := evals.NewRunner(evals.Options{
		Chain:      chain,
		Prompts:    loader,
		JudgeRole:  model.RoleChat,
		JudgeVotes: 3,
	})
	a := evals.Answer{QuestionID: q.ID, Text: answerText}
	ans := r.JudgeAnswerWith(t.Context(), q, a, evals.JudgeOptions{
		ReadingDimensions: []evals.Dimension{evals.DimDialecticalStructure},
	})
	if ans.Err != "" {
		t.Fatalf("JudgeAnswerWith error: %s", ans.Err)
	}
	if caller.seen != 3 {
		t.Fatalf("judge calls = %d, want 3 votes", caller.seen)
	}
	var found bool
	for _, v := range ans.Judgement.Verdicts {
		if v.Dimension != evals.DimDialecticalStructure {
			continue
		}
		found = true
		if !v.Pass || v.Level != 3 {
			t.Fatalf("majority pass was not carried: pass=%v level=%d", v.Pass, v.Level)
		}
	}
	if !found {
		t.Fatal("dialectical verdict missing")
	}
}
