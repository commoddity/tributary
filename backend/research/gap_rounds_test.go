package research

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/report"
)

func gapTestService(reply string, caps *ReviewCaps, sink *traceSink) *Service {
	svc := &Service{
		Writer: WriteDeps{
			Model:  &reviewModel{reply: reply},
			Loader: prompts.Loader{},
			Store:  &reviewStore{rep: report.Report{Question: "Q"}},
		},
		ReviewCaps: caps,
	}
	if sink != nil {
		svc.Trace = func(_ context.Context, _ uuid.UUID, r TraceRecord) error {
			sink.events = append(sink.events, r)
			return nil
		}
	}
	return svc
}

func TestReviewGapRoundStopsWhenCapZero(t *testing.T) {
	svc := gapTestService(`{"unsupported":[],"gaps":["the third sub-question"]}`, &ReviewCaps{GapRounds: 0, RewriteRounds: 1}, nil)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0, State: string(Reviewing)}
	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Done {
		t.Fatalf("next = %v, want done with a zero gap cap", step.Next)
	}
	if step.Reason != reasonReviewGapsUnresolved {
		t.Fatalf("reason = %q, want %q", step.Reason, reasonReviewGapsUnresolved)
	}
}

func TestReviewGapRoundHarvestsWhenCapPositive(t *testing.T) {
	sink, trace := newTraceSink()
	svc := &Service{
		Writer: WriteDeps{
			Model:  &scriptModel{texts: []string{`{"unsupported":[],"gaps":["no evidence covers the third sub-question"]}`}},
			Loader: prompts.Loader{},
			Store:  &reviewStore{rep: report.Report{Question: "Q"}},
		},
		ReviewCaps: &ReviewCaps{GapRounds: 1, RewriteRounds: 1},
		Trace:      trace,
	}
	job := store.ResearchJob{ID: uuidMust(t), Question: "Q", BudgetUSD: 1.0, State: string(Reviewing)}
	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next != Harvesting || step.Reason != reasonReviewGaps {
		t.Fatalf("step = %+v, want harvesting review_gaps", step)
	}
	if len(svc.nextGaps) != 1 || svc.nextGaps[0] != "no evidence covers the third sub-question" {
		t.Fatalf("nextGaps = %v", svc.nextGaps)
	}
	record, ok := sink.first("review_verdict")
	if !ok {
		t.Fatalf("trace = %v, want a review_verdict", sink.kinds())
	}
	payload := tracePayloadOf(t, record)
	if payload["gap_round_cap"] != float64(1) {
		t.Fatalf("gap_round_cap = %v", payload["gap_round_cap"])
	}
	if payload["gap_rounds_used"] != float64(1) {
		t.Fatalf("gap_rounds_used = %v, want 1 after the transition", payload["gap_rounds_used"])
	}
}

func TestGapRoundsStopAtBudget(t *testing.T) {
	svc := gapTestService(`{"unsupported":[],"gaps":["a gap"]}`, &ReviewCaps{GapRounds: 2, RewriteRounds: 1}, nil)
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 0.25, SpendUSD: 0.25, State: string(Reviewing)}
	step, err := svc.reviewStep(context.Background(), job)
	if err != nil {
		t.Fatalf("reviewStep: %v", err)
	}
	if step.Next == Harvesting {
		t.Fatalf("a spent budget still re-harvested: %+v", step)
	}
	if len(svc.nextGaps) != 0 {
		t.Fatalf("nextGaps = %v, want none at budget", svc.nextGaps)
	}
}

func TestFullReviewGapLoopTerminates(t *testing.T) {
	caps := &ReviewCaps{GapRounds: 2, RewriteRounds: 1}
	sink, trace := newTraceSink()
	svc := &Service{
		Writer: WriteDeps{
			Model:  &scriptModel{repeat: `{"unsupported":[],"gaps":["an always-open gap"]}`},
			Loader: prompts.Loader{},
			Store:  &reviewStore{rep: report.Report{Question: "Q"}},
		},
		ReviewCaps: caps,
		Trace:      trace,
	}
	job := store.ResearchJob{ID: uuid.New(), Question: "Q", BudgetUSD: 1.0, State: string(Reviewing), Plan: []byte(`{}`)}
	rounds := 0
	for {
		step, err := svc.reviewStep(context.Background(), job)
		if err != nil {
			t.Fatalf("reviewStep: %v", err)
		}
		rounds++
		if step.Next == Done {
			if step.Reason != reasonReviewGapsUnresolved {
				t.Fatalf("reason = %q, want %q", step.Reason, reasonReviewGapsUnresolved)
			}
			break
		}
		if step.Next != Harvesting {
			t.Fatalf("step = %+v, want harvesting until the cap", step)
		}
		if rounds > 5 {
			t.Fatalf("the review gap loop did not terminate")
		}
		job.ReviewRounds++
	}
	if rounds != 3 {
		t.Fatalf("rounds = %d, want 3 (two gap rounds then done)", rounds)
	}
	found := false
	for _, ev := range sink.events {
		if ev.Kind != "review_verdict" {
			continue
		}
		payload := tracePayloadOf(t, ev)
		if unresolved, ok := payload["unresolved"]; ok && unresolved != nil {
			found = true
		}
	}
	if !found {
		t.Fatalf("no review_verdict recorded unresolved gaps: %v", sink.kinds())
	}
}
