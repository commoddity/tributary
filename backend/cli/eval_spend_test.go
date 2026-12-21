package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/search"
)

func TestResearchJobSpend_returnsTheDriversSpend(t *testing.T) {
	d := &fakeDriver{spend: 0.073}
	got := researchJobSpend(t.Context(), d, uuid.New())
	if got != 0.073 {
		t.Fatalf("spend = %v, want 0.073", got)
	}
}

func TestResearchJobSpend_returnsZeroOnError(t *testing.T) {
	d := &fakeDriver{spendErr: errors.New("read failed")}
	got := researchJobSpend(t.Context(), d, uuid.New())
	if got != 0 {
		t.Fatalf("spend = %v, want 0 on error", got)
	}
}

type stubSpendDriver struct {
	states []string
	step   int
	spend  float64
	starts int
}

func (s *stubSpendDriver) Start(context.Context, string, string, string) (researchJob, error) {
	s.starts++
	return researchJob{ID: uuid.New(), State: "planning"}, nil
}

func (s *stubSpendDriver) Approve(context.Context, string, uuid.UUID) error { return nil }

func (s *stubSpendDriver) RunJob(context.Context, string, uuid.UUID) (bool, error) {
	if s.step >= len(s.states) {
		return false, nil
	}
	s.step++
	return true, nil
}

func (s *stubSpendDriver) State(context.Context, uuid.UUID) (string, error) {
	if s.step == 0 || s.step > len(s.states) {
		return "planning", nil
	}
	return s.states[s.step-1], nil
}

func (s *stubSpendDriver) Spend(context.Context, uuid.UUID) (float64, error) {
	return s.spend, nil
}

func (s *stubSpendDriver) Bundle(context.Context, uuid.UUID) (research.Bundle, error) {
	return research.Bundle{}, nil
}

type fakeReportReader struct {
	report report.Report
	err    error
}

func (f *fakeReportReader) LatestReport(context.Context, uuid.UUID) (report.Report, error) {
	if f.err != nil {
		return report.Report{}, f.err
	}
	return f.report, nil
}

func judgeReplyForCLI(q evals.Question) string {
	verdicts := make([]string, 0, 16)
	for _, d := range evals.MainJudgeDimensionsFor(q) {
		verdicts = append(verdicts, `{"dimension":"`+string(d)+`","pass":true,"note":"ok"}`)
	}
	return `{"verdicts":[` + strings.Join(verdicts, ",") + `],"summary":"s"}`
}

func researchBaselineSet() evals.Set {
	q := func(id, question string) evals.Question {
		return evals.Question{
			ID: id, Question: question, Kind: evals.KindTheory,
			Class: evals.ClassGeneral, Mode: evals.ModeResearch,
		}
	}
	return evals.Set{
		Name:      "bill",
		Questions: []evals.Question{q("q1", "One?"), q("q2", "Two?")},
	}
}

func researchBaselinePrices() *model.PriceTable {
	table := model.NewPriceTable([]config.PriceRow{
		{Provider: "fake", Model: "m", InputPerMtok: 1, OutputPerMtok: 2},
	})
	return &table
}

func TestRunResearchBaseline_stopsAtActualSpend(t *testing.T) {
	d := &stubSpendDriver{states: []string{"failed"}, spend: 0.30}
	res, err := runResearchBaseline(t.Context(), evalRetrievalDeps{
		set:     researchBaselineSet(),
		setPath: "bill.yaml",
		cfg:     config.Config{},
		prices:  researchBaselinePrices(),
	}, nil, d, 0.25)
	if err != nil {
		t.Fatalf("runResearchBaseline: %v", err)
	}
	if d.starts != 1 {
		t.Fatalf("started %d jobs, want 1 before the cap stopped the second", d.starts)
	}
	if res.CostUSD != 0.30 {
		t.Fatalf("CostUSD = %v, want 0.30", res.CostUSD)
	}
}

func TestRunResearchBaseline_admitsWorkAbsent(t *testing.T) {
	set := evals.Set{
		Name: "absent",
		Questions: []evals.Question{{
			ID: "absent-work-refusal", Question: "What does an unheld work argue?",
			Kind: evals.KindLookup, Class: evals.ClassWorkAbsent,
			ExpectedBehaviour: evals.BehaviourRefuse, Mode: evals.ModeResearch,
			Notes: "It must decline and name the work.",
		}},
	}
	d := &stubSpendDriver{states: []string{"failed"}}
	res, err := runResearchBaseline(t.Context(), evalRetrievalDeps{
		set:     set,
		setPath: "absent.yaml",
		cfg:     config.Config{},
		prices:  researchBaselinePrices(),
	}, nil, d, 1.00)
	if err != nil {
		t.Fatalf("runResearchBaseline: %v", err)
	}
	if d.starts != 1 {
		t.Fatalf("started %d jobs, want 1 for the work_absent question", d.starts)
	}
	for _, note := range res.Notes {
		if strings.Contains(note, "not answerable") {
			t.Fatalf("work_absent question was skipped as unanswerable: %q", note)
		}
	}
}

func TestEvalClarificationBaseline_answersFromTheReport(t *testing.T) {
	parent := evals.Question{
		ID: "q1", Question: "What does the parent report argue?", Kind: evals.KindTheory,
		Class: evals.ClassGeneral, Mode: evals.ModeResearch, Notes: "It must use the report's evidence.",
	}
	followUp := evals.Question{
		ID: "q2", Question: "What does each case say?", Kind: evals.KindTheory,
		Class: evals.ClassGeneral, Mode: evals.ModeResearch, FollowUpOf: "q1",
		Notes: "It must stay on the report's cited works.",
	}
	set := evals.Set{Name: "continuation", Questions: []evals.Question{parent, followUp}}

	rep := report.Report{
		Sources: []report.Source{{
			ChunkID: 5, DocumentID: 7, Title: "A Work", Kind: "book",
			Quote: "The rupture came from outside.", N: 1,
		}},
	}
	var gotReq search.SearchRequest
	retriever := &search.FakeRetriever{
		SearchFn: func(_ context.Context, req search.SearchRequest) (search.SearchResponse, error) {
			gotReq = req
			return search.SearchResponse{Hits: []search.Hit{{
				ChunkIDs: []int64{5}, Score: 1, DocumentID: 7, Title: "A Work",
				Kind: contract.KindBook, Source: "src",
			}}}, nil
		},
		ExpandFn: func(context.Context, int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: 5, Text: "The rupture came from outside."}, nil
		},
	}

	rec := &model.MemRecorder{}
	chain := &model.Chain{
		Chat: []model.Hop{{Provider: "fake", Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: "It says the rupture came from outside [1].", Provider: "fake", Model: "m",
				Usage: model.Usage{InputTokens: 1000, OutputTokens: 100}, Repeat: true},
		}, rec)}}},
		Utility: []model.Hop{{Provider: "fake", Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: judgeReplyForCLI(evals.Question{
				ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeGrounded,
			}), Provider: "fake", Model: "m",
				Usage: model.Usage{InputTokens: 500, OutputTokens: 200}, Repeat: true},
		}, rec)}}},
		Recorder: rec,
	}

	driver := &stubSpendDriver{states: []string{"done"}, spend: 0.01}
	fakes := &fakeReportReader{report: rep}

	res, err := runClarificationBaseline(t.Context(), evalRetrievalDeps{
		set:       set,
		setPath:   "continuation.yaml",
		cfg:       config.Config{SearchKeep: 12},
		retriever: retriever,
		prices:    researchBaselinePrices(),
	}, chain, driver, fakes, 1.00)
	if err != nil {
		t.Fatalf("runClarificationBaseline: %v", err)
	}
	if len(res.Answers) != 2 {
		t.Fatalf("answers = %d, want 2 (one per question)", len(res.Answers))
	}
	if res.CostUSD <= 0 {
		t.Fatalf("CostUSD = %v, want a priced run", res.CostUSD)
	}
	if len(gotReq.DocumentIDs) == 0 || gotReq.DocumentIDs[0] != 7 {
		t.Fatalf("clarification searched %v, want only the report's document 7", gotReq.DocumentIDs)
	}
	for i, a := range res.Answers {
		if a.Err != "" {
			t.Fatalf("answer %d error: %s", i, a.Err)
		}
		if a.Text == "" || len(a.Passages) == 0 {
			t.Fatalf("answer %d missing text or passages: %+v", i, a)
		}
	}
}

func TestEvalClarificationBaseline_stopsAtCap(t *testing.T) {
	parent := evals.Question{
		ID: "q1", Question: "One?", Kind: evals.KindTheory,
		Class: evals.ClassGeneral, Mode: evals.ModeResearch, Notes: "n",
	}
	followUp := evals.Question{
		ID: "q2", Question: "Two?", Kind: evals.KindTheory,
		Class: evals.ClassGeneral, Mode: evals.ModeResearch, FollowUpOf: "q1", Notes: "n",
	}
	set := evals.Set{Name: "cap", Questions: []evals.Question{parent, followUp}}
	rep := report.Report{Sources: []report.Source{{ChunkID: 5, DocumentID: 7, Title: "A Work"}}}
	retriever := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{{ChunkIDs: []int64{5}, Score: 1, DocumentID: 7}}}, nil
		},
		ExpandFn: func(context.Context, int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: 5, Text: "A passage."}, nil
		},
	}
	chain := &model.Chain{
		Chat: []model.Hop{{Provider: "fake", Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: "Answer [1].", Provider: "fake", Model: "m",
				Usage: model.Usage{InputTokens: 1000000, OutputTokens: 10000}},
		}, nil)}}},
		Utility: []model.Hop{{Provider: "fake", Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{
			{Text: judgeReplyForCLI(evals.Question{
				ID: "q1", Kind: evals.KindTheory, Class: evals.ClassGeneral, Mode: evals.ModeGrounded,
			}), Provider: "fake", Model: "m",
				Usage: model.Usage{InputTokens: 500, OutputTokens: 200}},
		}, nil)}}},
	}
	driver := &stubSpendDriver{states: []string{"done"}}
	fakes := &fakeReportReader{report: rep}
	res, err := runClarificationBaseline(t.Context(), evalRetrievalDeps{
		set:       set,
		setPath:   "cap.yaml",
		cfg:       config.Config{SearchKeep: 12},
		retriever: retriever,
		prices:    researchBaselinePrices(),
	}, chain, driver, fakes, 0.01)
	if err != nil {
		t.Fatalf("runClarificationBaseline: %v", err)
	}
	if len(res.Answers) != 1 {
		t.Fatalf("answers = %d, want 1 before the cap stopped the second", len(res.Answers))
	}
}

func TestComparableQuestions_countsWorkAbsent(t *testing.T) {
	set := evals.Set{
		Name: "size",
		Questions: []evals.Question{
			{ID: "q1", Kind: evals.KindLookup, Class: evals.ClassGeneral, Mode: evals.ModeResearch},
			{ID: "q2", Kind: evals.KindLookup, Class: evals.ClassWorkAbsent, Mode: evals.ModeResearch},
		},
	}
	if got := comparableQuestions(set); got != 2 {
		t.Fatalf("comparableQuestions = %d, want 2", got)
	}
}
