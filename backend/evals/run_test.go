package evals_test

import (
	"context"
	"strings"
	"testing"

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

// appendReadingSteps scripts one reply per reading dimension the harness question is
// scored on.
//
// The defaults carry zero usage on purpose: an exact-token assertion in another test
// must not move because a call was added to the path. A test that scripts
// readingReplies itself gets usage on those steps, so a test about billing can see
// the reading calls priced.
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
	// The harness answers in research mode by default, so the strictest rubric is
	// the one these fixtures must satisfy.
	return mainJudgeJSONFor(evals.Question{
		Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch,
	})
}

// mainJudgeJSONFor builds the main judge call's reply, which answers every dimension
// except the reading ones.
//
// The reading dimensions are judged in their own calls, so emitting them here would
// be rejected as scoring a dimension this question is not scored on — and it would
// also put the same dimension in the judgement twice.
func mainJudgeJSONFor(q evals.Question) string {
	verdicts := make([]string, 0, 16)
	for _, d := range evals.MainJudgeDimensionsFor(q) {
		verdicts = append(verdicts, `{"dimension":"`+string(d)+`","pass":true,"note":"ok"}`)
	}
	return `{"verdicts":[` + strings.Join(verdicts, ",") + `],"summary":"s"}`
}

// judgeJSONForTest builds a complete judgement in the single-call shape: every judged
// dimension, with the reading ones answered check by check.
//
// This is the contract ParseJudgementFor enforces, and the shape the label skeleton
// and contact sheet describe. The runner uses mainJudgeJSONFor plus one reading reply
// per dimension instead.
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
			`,"quote":"`+quote+`","note":"ok"}`)
	}
	return `{"dimension":"` + string(d) + `","checks":[` + strings.Join(checks, ",") + `],"note":"ok"}`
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
//
// The engine and the judge deliberately share one chain: the engine needs the
// understand call and the answer call, the judge needs its own call, and one
// scripted queue keeps the order visible. Understand is skipped for short
// questions, so the answer is the first call the engine makes here.
func newHarness(t *testing.T, o harnessOpts) *harness {
	t.Helper()
	retriever := o.retriever
	if retriever == nil {
		// A default hit, because an empty result set short-circuits to the
		// "not covered" path before any passage is supplied, and these tests are
		// about what happens to supplied passages.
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
	// One queue serves every RoleChat call in the order the pipeline makes them:
	// the understand step (skipped only for very short questions), then the
	// answer, then the judge.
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

// TestRunner_citationMechanicsFailsIndependently checks the split: a marker
// that opens a sentence fails mechanics even when the judge passes scholarship.
//
// The fault is mid-line, after a sentence break. The repair pass only moves a
// marker that starts a line, so this one survives into the text the runner
// scores, which is the text a reader would see.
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
		questions: []evals.Question{{ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeResearch, Question: "What is X?", Notes: "Y."}},
		// A partial reply is retried once, so the script needs both attempts.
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
		// One answer costs 0.0012 and one judge call 0.0009, so a small cap is
		// spent after the first question.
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
