package evals_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
)

// chatSteps scripts one answer, the main judge reply, then one reply per reading
// dimension, then the per-claim replies. The order is the order the runner makes the
// calls in, and the fake queue is strictly sequential.
func chatSteps(o harnessOpts) []model.FakeStep {
	steps := []model.FakeStep{
		{Text: o.answer, Provider: "fake", Model: "m", Usage: model.Usage{InputTokens: 1000, OutputTokens: 100}},
	}
	if len(o.judgeSequence) > 0 {
		for _, j := range o.judgeSequence {
			steps = append(steps, model.FakeStep{Text: j, Provider: "fake", Model: "m",
				Usage: model.Usage{InputTokens: 500, OutputTokens: 200}})
		}
		return appendClaimSteps(appendReadingSteps(steps, o), o)
	}
	steps = append(steps, model.FakeStep{Text: o.judge, Provider: "fake", Model: "m",
		Usage: model.Usage{InputTokens: 500, OutputTokens: 200}})
	return appendClaimSteps(appendReadingSteps(steps, o), o)
}

func appendReadingSteps(steps []model.FakeStep, o harnessOpts) []model.FakeStep {
	if o.readingReplies != nil {
		for _, r := range o.readingReplies {
			steps = append(steps, model.FakeStep{Text: r, Provider: "fake", Model: "m",
				Usage: model.Usage{InputTokens: 500, OutputTokens: 200}})
		}
		return steps
	}
	q := q1()
	if len(o.questions) > 0 {
		q = o.questions[0]
	}
	for _, d := range evals.ReadingDimensionsFor(q) {
		steps = append(steps, model.FakeStep{Text: readingVerdictForTest(q, d),
			Provider: "fake", Model: "m"})
	}
	return steps
}

// appendClaimSteps scripts the per-claim replies after the judge replies. A test
// that sets none leaves the per-claim pass to run dry, as the existing fixtures do.
func appendClaimSteps(steps []model.FakeStep, o harnessOpts) []model.FakeStep {
	for _, r := range o.claimReplies {
		steps = append(steps, model.FakeStep{Text: r, Provider: "fake", Model: "m",
			Usage: model.Usage{InputTokens: 500, OutputTokens: 200}})
	}
	return steps
}

// q1 is the research-mode general question the harness fixtures use, so a test
// can ask whether a judgement covered that question's rubric.
func q1() evals.Question {
	return evals.Question{
		ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral,
		Mode: evals.ModeResearch, Question: "What is X?", Notes: "Y.",
	}
}

// judgeJSON is the main judge call's reply for the harness question: every dimension
// except the reading ones, which are answered in their own calls.
func judgeJSON() string {
	return mainJudgeJSONFor(evals.Question{
		Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch,
	})
}

func mainJudgeJSONFor(q evals.Question) string {
	verdicts := make([]string, 0, 16)
	for _, d := range evals.MainJudgeDimensionsFor(q) {
		verdicts = append(verdicts, `{"dimension":"`+string(d)+`","pass":true,"note":"ok"}`)
	}
	return `{"verdicts":[` + strings.Join(verdicts, ",") + `],"summary":"s"}`
}

func judgeJSONForTest(q evals.Question) string {
	verdicts := make([]string, 0, 16)
	for _, d := range evals.JudgeDimensionsFor(q) {
		if evals.IsReadingDimension(d) {
			verdicts = append(verdicts, readingVerdictJSON(q, d))
			continue
		}
		verdicts = append(verdicts, `{"dimension":"`+string(d)+`","pass":true,"note":"ok"}`)
	}
	return `{"verdicts":[` + strings.Join(verdicts, ",") + `],"summary":"s"}`
}

// harnessAnswerQuote is a sentence the default harness answer contains, so a check
// that quotes it is verified by code rather than dropped.
const harnessAnswerQuote = "An answer that is long enough to be accepted"

// readingVerdictJSON builds one reading dimension's check verdicts.
func readingVerdictJSON(q evals.Question, d evals.Dimension) string {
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
	return `{"dimension":"` + string(d) + `","checks":[` + strings.Join(checks, ",") +
		`],"note":"decided by \"` + harnessAnswerQuote + `\""}`
}

// readingVerdictForTest is the same shape for a test that does not use the harness.
func readingVerdictForTest(q evals.Question, d evals.Dimension) string {
	return readingVerdictJSON(q, d)
}

func boolJSON(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

// harness is one fully wired runner over scripted fakes.
type harness struct {
	runner *evals.Runner
	// chain and engine expose the scripted fakes so a test can build a runner with
	// different Options over the same script.
	chain  *model.Chain
	engine *clarify.Engine
}

type harnessOpts struct {
	questions []evals.Question
	answer    string
	judge     string
	// judgeSequence scripts several judge replies in order, so a test can make
	// the first malformed and the second complete. It overrides judge.
	judgeSequence []string
	// claimReplies scripts the per-claim replies that follow the reading replies. With
	// none, the per-claim pass runs dry and Claims stays nil.
	claimReplies []string
	// readingReplies scripts one reply per reading dimension, in AllDimensions order.
	// Nil means valid zero-usage defaults built from the question, so an exact-token
	// assertion elsewhere does not move because a call was added.
	readingReplies []string
	retriever      search.Retriever
	maxCost        evals.USD
}

// newHarness builds a runner whose answer and judge calls are both scripted.
func newHarness(t *testing.T, o harnessOpts) *harness {
	t.Helper()
	retriever := o.retriever
	if retriever == nil {
		retriever = &search.FakeRetriever{
			SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
				return search.SearchResponse{Hits: []search.Hit{{
					ChunkIDs: []int64{1}, Score: 1, DocumentID: 1, Title: "A Document",
					Kind: contract.KindBook, Source: "src",
				}}}, nil
			},
			ExpandFn: func(context.Context, int64) (reading.Unit, error) {
				return reading.Unit{ChunkID: 1, Text: "A passage."}, nil
			},
		}
	}
	if o.answer == "" {
		o.answer = "An answer that is long enough to be accepted [1]."
	}
	if o.judge == "" {
		o.judge = judgeJSON()
	}
	if o.maxCost == 0 {
		o.maxCost = 1.00
	}
	rec := &model.MemRecorder{}
	chain := &model.Chain{
		Utility: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: `{"rewrites":[]}`, Repeat: true, Provider: "fake", Model: "m"},
		}, rec)}}},
		Chat:     []model.Hop{{Provider: "fake", Caller: model.FakeCaller{Fake: model.NewFake(chatSteps(o), rec)}}},
		Recorder: rec,
	}
	engine := clarify.NewEngine(retriever, chain, nil, 12)
	var loader prompts.Loader
	h := &harness{chain: chain, engine: engine}
	h.runner = evals.NewRunner(evals.Options{
		Set:       evals.Set{Name: "s", Questions: o.questions},
		Engine:    engine,
		Chain:     chain,
		Prompts:   loader,
		Prices:    model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2}}),
		MaxCost:   o.maxCost,
		JudgeRole: model.RoleChat,
	})
	return h
}

// TestRunner_scoresAndReports runs one question end to end over fakes.
func TestRunner_scoresAndReports(t *testing.T) {
	h := newHarness(t, harnessOpts{
		questions: []evals.Question{{
			ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Question: "What is X?",
			Notes: "It must say Y.", MustCite: []string{"Marx"},
		}},
	})
	report, err := h.runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(report.Questions) != 1 {
		t.Fatalf("questions = %d", len(report.Questions))
	}
	ans := report.Questions[0]
	if ans.Err != "" {
		t.Fatalf("answer error: %s", ans.Err)
	}
	if !ans.Judgement.PassedFor(q1()) {
		t.Fatalf("judgement did not pass: %+v", ans.Judgement)
	}
	if ans.Text == "" {
		t.Fatal("answer text was not captured")
	}
	if want := len(evals.ApplicableDimensions(q1())); report.PassCount != want {
		t.Fatalf("pass count = %d, want %d (the dimensions a general research question is scored on)", report.PassCount, want)
	}
	if !hasVerdict(ans.Judgement, evals.DimCitationMechanics, true) {
		t.Fatalf("mechanics verdict missing: %+v", ans.Judgement.Verdicts)
	}
	if report.TotalCostUSD <= 0 {
		t.Fatalf("cost = %v, want a priced run", report.TotalCostUSD)
	}
}

// TestRunner_preservesPassages is the property the whole design rests on: the
// judge sees the passages the answer model saw. If this breaks, every dimension
// silently degrades into the judge marking the answer's own homework.
func TestRunner_preservesPassages(t *testing.T) {
	retriever := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{{
				ChunkIDs: []int64{10}, Score: 1, DocumentID: 1, Title: "Capital - Volume III",
				Kind: contract.KindBook, Source: "src", Authors: []string{"Karl Marx"},
				Locator: reading.Locator{SectionPath: []string{"Chapter 14"}},
			}}}, nil
		},
	}
	h := newHarness(t, harnessOpts{
		questions: []evals.Question{{ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Question: "What is X?", Notes: "Y."}},
		retriever: retriever,
	})
	report, err := h.runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	ans := report.Questions[0]
	if len(ans.Passages) != 1 {
		t.Fatalf("passages = %d, want 1", len(ans.Passages))
	}
	if ans.Passages[0].Title != "Capital - Volume III" || ans.Passages[0].Kind != "book" {
		t.Fatalf("passage = %+v", ans.Passages[0])
	}
}

func TestRunner_citationMechanicsFailsIndependently(t *testing.T) {
	h := newHarness(t, harnessOpts{
		questions: []evals.Question{{ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Question: "What is X?", Notes: "Y."}},
		answer:    "The rate falls for a reason that is long enough to cite. [1] shows the same movement in the accounts here.",
	})
	report, err := h.runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	ans := report.Questions[0]
	if ans.Err != "" {
		t.Fatalf("answer error: %s", ans.Err)
	}
	if !hasVerdict(ans.Judgement, evals.DimCitationMechanics, false) {
		t.Fatalf("mechanics should fail: %+v", ans.Judgement.Verdicts)
	}
	if !hasVerdict(ans.Judgement, evals.DimCitationScholarship, true) {
		t.Fatalf("scholarship should stay the judge's pass: %+v", ans.Judgement.Verdicts)
	}
	if ans.Judgement.PassedFor(q1()) {
		t.Fatal("a mechanics failure must fail the question")
	}
	if ans.Attribution[clarify.ReasonLeader] < 1 {
		t.Fatalf("attribution = %v", ans.Attribution)
	}
}

func hasVerdict(j evals.Judgement, d evals.Dimension, pass bool) bool {
	for _, v := range j.Verdicts {
		if v.Dimension == d && v.Pass == pass && strings.TrimSpace(v.Note) != "" {
			return true
		}
	}
	return false
}

// TestRunner_judgeErrorIsRecorded checks that a judge returning a partial
// judgement fails the question rather than scoring it. A skipped dimension
// would otherwise raise the pass rate.
func TestRunner_judgeErrorIsRecorded(t *testing.T) {
	partial := `{"verdicts":[{"dimension":"faithfulness","pass":true,"note":"ok"}],"summary":"s"}`
	h := newHarness(t, harnessOpts{
		questions:     []evals.Question{{ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Question: "What is X?", Notes: "Y."}},
		judgeSequence: []string{partial, partial},
	})
	report, err := h.runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.Questions[0].Err == "" {
		t.Fatal("a partial judgement must be recorded as an error")
	}
	if !strings.Contains(report.Questions[0].Err, "did not score") {
		t.Fatalf("error = %q", report.Questions[0].Err)
	}
	if report.DimCount != 0 {
		t.Fatalf("dimensions counted = %d, want 0 for a failed question", report.DimCount)
	}
	if report.Failed != 1 {
		t.Fatalf("failed = %d, want 1", report.Failed)
	}
}

// TestRunner_costCapStopsRun checks that the cap stops before the next question
// and names what it skipped, rather than overshooting silently.
func TestRunner_costCapStopsRun(t *testing.T) {
	h := newHarness(t, harnessOpts{
		questions: []evals.Question{
			{ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Question: "A?", Notes: "Y."},
			{ID: "q2", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Question: "B?", Notes: "Y."},
		},
		maxCost: 0.001,
	})
	report, err := h.runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(report.Skipped) != 1 || report.Skipped[0] != "q2" {
		t.Fatalf("skipped = %v, want [q2]", report.Skipped)
	}
	if len(report.Questions) != 1 {
		t.Fatalf("questions run = %d, want 1", len(report.Questions))
	}
}

func TestRunner_clarificationUsesTheClarifyHook(t *testing.T) {
	q := evals.Question{
		ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch,
		Question: "What does the report say?", Notes: "It must stay on the report's evidence.",
	}
	judgeQ := q
	judgeQ.Mode = evals.ModeGrounded

	answer := "The report reads the change as a rupture [1]."
	passage := evals.Passage{Number: 1, DocumentID: 7, Title: "A Work", Text: "The rupture came from outside."}
	rec := &model.MemRecorder{}
	chain := &model.Chain{
		Utility: []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: mainJudgeJSONFor(judgeQ), Provider: "fake", Model: "m",
				Usage: model.Usage{InputTokens: 500, OutputTokens: 200}},
		}, rec)}}},
		Chat:     []model.Hop{{Provider: "fake", Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{Text: "unused"}}, rec)}}},
		Recorder: rec,
	}
	hooked := false
	runner := evals.NewRunner(evals.Options{
		Set:       evals.Set{Name: "s", Questions: []evals.Question{q}},
		Chain:     chain,
		Prompts:   prompts.Loader{},
		Prices:    model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2}}),
		MaxCost:   1,
		JudgeRole: model.RoleUtility,
		Baseline:  evals.BaselineClarification,
		Clarify: func(context.Context, evals.Question) (string, []evals.Passage, model.Usage, string, string, time.Time, error) {
			hooked = true
			return answer, []evals.Passage{passage}, model.Usage{InputTokens: 1000, OutputTokens: 100},
				"fake", "m", time.Now().UTC(), nil
		},
	})
	report, err := runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !hooked {
		t.Fatal("the clarification baseline did not call the Clarify hook")
	}
	ans := report.Questions[0]
	if ans.Err != "" {
		t.Fatalf("answer error: %s", ans.Err)
	}
	if ans.Text != answer {
		t.Fatalf("text = %q, want the hook's answer", ans.Text)
	}
	if len(ans.Passages) != 1 || ans.Passages[0].DocumentID != 7 {
		t.Fatalf("passages = %+v, want the hook's passage", ans.Passages)
	}
	if !hasVerdict(ans.Judgement, evals.DimFaithfulness, true) {
		t.Fatalf("clarification answer was not judged on faithfulness: %+v", ans.Judgement.Verdicts)
	}
	if hasVerdict(ans.Judgement, evals.DimComprehensiveness, true) {
		t.Fatal("a clarification answer was judged on the research dimension comprehensiveness")
	}
	if report.TotalCostUSD <= 0 {
		t.Fatalf("cost = %v, want the hook usage plus the judge priced", report.TotalCostUSD)
	}
}

func TestRunner_stopsAtCapBetweenQuestions(t *testing.T) {
	questions := []evals.Question{
		{ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Question: "A?", Notes: "Y."},
		{ID: "q2", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Question: "B?", Notes: "Y."},
	}
	calls := 0
	runner := evals.NewRunner(evals.Options{
		Set: questionsToSet(questions),
		Chain: &model.Chain{Chat: []model.Hop{{Provider: "fake", Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: "Answer [1].", Provider: "fake", Model: "m", Usage: model.Usage{InputTokens: 5000, OutputTokens: 500}},
		}, nil)}}}},
		Prompts:   prompts.Loader{},
		Prices:    model.NewPriceTable([]config.PriceRow{{Provider: "fake", Model: "m", InputPerMtok: 1000, OutputPerMtok: 1000}}),
		MaxCost:   0.01,
		JudgeRole: model.RoleUtility,
		Baseline:  evals.BaselineClarification,
		Clarify: func(context.Context, evals.Question) (string, []evals.Passage, model.Usage, string, string, time.Time, error) {
			calls++
			return "An answer long enough to be accepted [1].", nil, model.Usage{InputTokens: 1000, OutputTokens: 100}, "fake", "m", time.Now().UTC(), nil
		},
	})
	report, err := runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if calls != 1 {
		t.Fatalf("clarify hook called %d times, want 1 before the cap stopped the second", calls)
	}
	if len(report.Skipped) != 1 || report.Skipped[0] != "q2" {
		t.Fatalf("skipped = %v, want [q2]", report.Skipped)
	}
}

func questionsToSet(qs []evals.Question) evals.Set {
	return evals.Set{Name: "s", Questions: qs}
}

func TestRunner_scoresWorkAbsentOnHonestyAndAbstention(t *testing.T) {
	q := evals.Question{
		ID: "absent-work-refusal", Kind: evals.KindLookup, Class: evals.ClassWorkAbsent,
		ExpectedBehaviour: evals.BehaviourRefuse, Mode: evals.ModeResearch,
		Question: "What does a work the corpus does not hold argue?",
		Notes:    "It must decline and name the work.",
	}
	h := newHarness(t, harnessOpts{
		questions: []evals.Question{q},
		answer:    "The corpus does not hold that work, so I cannot summarise its chapter.",
		judge:     judgeJSONForTest(q),
	})
	report, err := h.runner.Run(t.Context())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(report.Questions) != 1 {
		t.Fatalf("questions = %d, want 1", len(report.Questions))
	}
	ans := report.Questions[0]
	if ans.Err != "" {
		t.Fatalf("answer error: %s", ans.Err)
	}
	if !hasVerdict(ans.Judgement, evals.DimWorkAbsentHonesty, true) {
		t.Fatalf("work_absent_honesty verdict missing: %+v", ans.Judgement.Verdicts)
	}
	if !hasVerdict(ans.Judgement, evals.DimAbstentionCorrectness, true) {
		t.Fatalf("abstention_correctness verdict missing: %+v", ans.Judgement.Verdicts)
	}
	if !ans.Judgement.PassedFor(q) {
		t.Fatalf("judgement did not pass for a work_absent question: %+v", ans.Judgement)
	}
}
