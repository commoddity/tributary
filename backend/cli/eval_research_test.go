package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/evals"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/research"
)

// fakeDriver scripts a research job's states so the drive loop can be tested without
// a database. The loop's whole job is to stop in the right place, which is exactly
// what a scripted sequence proves and a real service proves slowly.

type fakeDriver struct {
	states        []string
	step          int
	approve       error
	runErr        error
	startedMethod string
	seenCtx       context.Context
	// ranNothingAt makes RunJob report "no work" at that step, which is what a stalled
	// job looks like.
	ranNothingAt int
	// approvals counts how many times the loop waived the plan checkpoint, so a test can
	// assert a retried plan was released rather than left waiting.
	approvals int
	// spend is the job's recorded spend, which a test sets to check the arm bills it.
	spend float64
	// spendErr makes spend lookup fail, so a test can check it is reported.
	spendErr  error
	stepErrAt int
	stepErrs  int
}

func (f *fakeDriver) Start(ctx context.Context, _ string, _ string, method string) (researchJob, error) {
	f.startedMethod = method
	f.seenCtx = ctx
	return researchJob{ID: uuid.New(), State: "planning"}, nil
}

func TestStartResearchJob_passesQuestionMethodToDriver(t *testing.T) {
	d := &fakeDriver{}
	_, err := startResearchJob(t.Context(), d, "owner", evals.Question{Question: "q", Method: "compare-sources"}, nil)
	if err != nil {
		t.Fatalf("startResearchJob: %v", err)
	}
	if d.startedMethod != "compare-sources" {
		t.Fatalf("driver method = %q, want compare-sources", d.startedMethod)
	}
}

func TestStartResearchJob_defaultsToLiteratureReview(t *testing.T) {
	d := &fakeDriver{}
	_, err := startResearchJob(t.Context(), d, "owner", evals.Question{Question: "q"}, nil)
	if err != nil {
		t.Fatalf("startResearchJob: %v", err)
	}
	if d.startedMethod != "literature-review" {
		t.Fatalf("driver method = %q, want literature-review", d.startedMethod)
	}
}

type scopedFakeDriver struct {
	fakeDriver
	focusWorks []string
	scoped     bool
}

func (s *scopedFakeDriver) StartScoped(_ context.Context, _, _, method string, focusWorks []string) (researchJob, error) {
	s.scoped = true
	s.startedMethod = method
	s.focusWorks = focusWorks
	return researchJob{ID: uuid.New(), State: "planning"}, nil
}

func TestStartResearchJob_passesWorksAsFocusWorks(t *testing.T) {
	d := &scopedFakeDriver{}
	works := []string{"Ruth First", "Politically Unconscious: The Psychic Aftermath of the Sudanese Revolution"}
	_, err := startResearchJob(t.Context(), d, "owner", evals.Question{
		Question: "q", Method: "compare-sources", Works: works,
	}, nil)
	if err != nil {
		t.Fatalf("startResearchJob: %v", err)
	}
	if !d.scoped || len(d.focusWorks) != len(works) {
		t.Fatalf("scoped=%v focusWorks=%v, want both works", d.scoped, d.focusWorks)
	}
}

func (f *fakeDriver) Spend(context.Context, uuid.UUID) (float64, error) {
	return f.spend, f.spendErr
}

func (f *fakeDriver) Bundle(context.Context, uuid.UUID) (research.Bundle, error) {
	return research.Bundle{}, nil
}

func (f *fakeDriver) Approve(context.Context, string, uuid.UUID) error {
	f.approvals++
	return f.approve
}

func (f *fakeDriver) RunJob(context.Context, string, uuid.UUID) (bool, error) {
	if f.runErr != nil {
		return false, f.runErr
	}
	if f.stepErrAt > 0 && f.step == f.stepErrAt-1 && f.stepErrs == 0 {
		f.stepErrs++
		return false, errors.New("report json: unexpected end of JSON input")
	}
	if f.ranNothingAt == f.step+1 {
		return false, nil
	}
	if f.step < len(f.states) {
		f.step++
	}
	return true, nil
}

func (f *fakeDriver) State(context.Context, uuid.UUID) (string, error) {
	if f.step == 0 || f.step > len(f.states) {
		return "planning", nil
	}
	return f.states[f.step-1], nil
}

// TestDriveResearchJob_completes is the happy path: approving then running until
// "done" returns that state.
func TestDriveResearchJob_completes(t *testing.T) {
	d := &fakeDriver{states: []string{"harvesting", "writing", "reviewing", "done"}}
	state, err := driveResearchJob(t.Context(), d, "owner", researchJob{ID: uuid.New(), State: "planning"})
	if err != nil {
		t.Fatalf("drive: %v", err)
	}
	if state != "done" {
		t.Fatalf("state = %q, want done", state)
	}
}

// TestDriveResearchJob_reportsAFailedJobDistinctly records that a job ending in
// "failed" is not silently treated as a completed one.
func TestDriveResearchJob_reportsAFailedJobDistinctly(t *testing.T) {
	d := &fakeDriver{states: []string{"harvesting", "failed"}}
	state, err := driveResearchJob(t.Context(), d, "owner", researchJob{ID: uuid.New(), State: "planning"})
	if err != nil {
		t.Fatalf("drive: %v", err)
	}
	if state != "failed" {
		t.Fatalf("state = %q, want failed", state)
	}
}

// TestDriveResearchJob_stalledJobIsAnError is the bug this test exists for: the
// original loop broke out of the bound and returned no error, so a job stuck in a
// non-terminal state was counted as finished.
func TestDriveResearchJob_stalledJobIsAnError(t *testing.T) {
	prevWait, prevWaits := leaseHeldRetryWait, leaseHeldMaxWaits
	leaseHeldRetryWait, leaseHeldMaxWaits = 0, 1
	t.Cleanup(func() { leaseHeldRetryWait, leaseHeldMaxWaits = prevWait, prevWaits })
	d := &fakeDriver{states: []string{"harvesting", "writing"}, ranNothingAt: 2}
	_, err := driveResearchJob(t.Context(), d, "owner", researchJob{ID: uuid.New(), State: "planning"})
	if err == nil {
		t.Fatal("a job that ran nothing and is not terminal must be an error")
	}
	if !strings.Contains(err.Error(), "stalled") {
		t.Fatalf("error = %q, want it to say the job stalled", err)
	}
}

// TestDriveResearchJob_boundedRecordsTheBound checks the other stopping condition:
// a job that keeps advancing but never terminates is reported as not finishing, not
// as finishing.
func TestDriveResearchJob_boundedRecordsTheBound(t *testing.T) {
	states := make([]string, 0, maxResearchSteps+5)
	for i := 0; i < maxResearchSteps+5; i++ {
		states = append(states, "harvesting")
	}
	d := &fakeDriver{states: states}
	_, err := driveResearchJob(t.Context(), d, "owner", researchJob{ID: uuid.New(), State: "planning"})
	if err == nil {
		t.Fatal("a job that never terminates must be an error")
	}
	if !strings.Contains(err.Error(), "did not finish") {
		t.Fatalf("error = %q", err)
	}
}

// TestDriveResearchJob_propagatesAnApproveFailure checks that a refused checkpoint
// waiver stops the job with that reason rather than looking like a stuck one.
func TestDriveResearchJob_propagatesAnApproveFailure(t *testing.T) {
	d := &fakeDriver{approve: errors.New("not the owner")}
	_, err := driveResearchJob(t.Context(), d, "owner", researchJob{ID: uuid.New(), State: "awaiting_review"})
	if err == nil || !strings.Contains(err.Error(), "approve") {
		t.Fatalf("error = %q, want an approve failure", err)
	}
}

func TestDriveResearchJob_approvesAgainAfterAPlanRetry(t *testing.T) {
	d := &fakeDriver{states: []string{"harvesting", "awaiting_review", "harvesting", "done"}}
	state, err := driveResearchJob(t.Context(), d, "owner", researchJob{ID: uuid.New(), State: "planning"})
	if err != nil {
		t.Fatalf("drive: %v", err)
	}
	if state != "done" {
		t.Fatalf("state = %q, want done", state)
	}
	if d.approvals < 2 {
		t.Fatalf("approved %d time(s), want at least 2 (the second plan was never approved)", d.approvals)
	}
}

func TestDriveResearchJob_propagatesAStepFailure(t *testing.T) {
	d := &fakeDriver{states: []string{"harvesting"}, runErr: errors.New("model unavailable")}
	_, err := driveResearchJob(t.Context(), d, "owner", researchJob{ID: uuid.New(), State: "planning"})
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "model unavailable") || !strings.Contains(err.Error(), "step") {
		t.Fatalf("error = %q", err)
	}
}

func TestDriveResearchJob_retriesATransientStepFailure(t *testing.T) {
	d := &fakeDriver{states: []string{"harvesting", "writing", "reviewing", "done"}, stepErrAt: 3}
	state, err := driveResearchJob(t.Context(), d, "owner", researchJob{ID: uuid.New(), State: "planning"})
	if err != nil {
		t.Fatalf("drive: %v", err)
	}
	if state != "done" {
		t.Fatalf("state = %q, want done", state)
	}
	if d.stepErrs != 1 {
		t.Fatalf("step errors = %d, want 1", d.stepErrs)
	}
}

func TestTerminalJobState(t *testing.T) {
	terminal := []string{"done", "failed", "cancelled"}
	for _, s := range terminal {
		if !terminalJobState(s) {
			t.Errorf("%q should be terminal", s)
		}
	}
	for _, s := range []string{"planning", "awaiting_review", "harvesting", "writing", "reviewing"} {
		if terminalJobState(s) {
			t.Errorf("%q must not be terminal", s)
		}
	}
}

func TestRunResearchBaseline_marksJobsSubjectlessAndLimitExempt(t *testing.T) {
	d := &fakeDriver{states: []string{"failed"}}
	_, err := runResearchBaseline(t.Context(), evalRetrievalDeps{
		set:     researchBaselineSet(),
		setPath: "subjectless.yaml",
		cfg:     config.Config{},
		prices:  researchBaselinePrices(),
	}, nil, d, 1.00)
	if err != nil {
		t.Fatalf("runResearchBaseline: %v", err)
	}
	if d.seenCtx == nil {
		t.Fatal("driver Start saw no context")
	}
	if !model.IsSubjectless(d.seenCtx) {
		t.Fatal("eval research job context is not marked subjectless")
	}
	if !auth.LimitExempt(d.seenCtx) {
		t.Fatal("eval research job context is not limit exempt")
	}
}

type coverageDriver struct {
	*fakeDriver
	captured       []uuid.UUID
	approvedBefore []int
}

func (c *coverageDriver) CaptureCoverage(_ context.Context, _ string, id uuid.UUID) error {
	c.captured = append(c.captured, id)
	c.approvedBefore = append(c.approvedBefore, c.approvals)
	return nil
}

func TestDriveResearchJobCapturesCoverageBeforeApprovingPostHarvestPause(t *testing.T) {
	d := &coverageDriver{fakeDriver: &fakeDriver{states: []string{"harvesting", "awaiting_review", "writing", "done"}}}
	state, err := driveResearchJob(t.Context(), d, "owner", researchJob{ID: uuid.New(), State: "planning"})
	if err != nil {
		t.Fatalf("drive: %v", err)
	}
	if state != "done" {
		t.Fatalf("state = %q, want done", state)
	}
	if len(d.captured) < 2 {
		t.Fatalf("captured %d times, want coverage captured at both review pauses", len(d.captured))
	}
	if d.approvedBefore[1] != 1 {
		t.Fatalf("second capture saw %d approvals, want it before the post-harvest approval", d.approvedBefore[1])
	}
}
