package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/research"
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

func (s *stubSpendDriver) Start(context.Context, string, string) (researchJob, error) {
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
