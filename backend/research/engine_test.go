package research

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
)

func TestEngineWalksToDone(t *testing.T) {
	mem := newMem()
	var buf bytes.Buffer
	eng := engine(mem, &buf)
	eng.Steps = advanceSteps()
	job := mustCreate(t, eng, "what changed between the early and the later formulation")
	if job.State != string(Planning) {
		t.Fatalf("state %s", job.State)
	}
	mustRun(t, eng, "w")
	mustState(t, mem, job.ID, AwaitingReview)
	if err := eng.Approve(context.Background(), job.ID, "person"); err != nil {
		t.Fatal(err)
	}
	mustRun(t, eng, "w")
	mustState(t, mem, job.ID, Writing)
	mustRun(t, eng, "w")
	mustState(t, mem, job.ID, Reviewing)
	mustRun(t, eng, "w")
	mustState(t, mem, job.ID, Done)
	events, _ := mem.Events(context.Background(), job.ID)
	effects, _ := mem.Effects(context.Background(), job.ID)
	if events != 5 || effects != 4 {
		t.Fatalf("events=%d effects=%d, want 5 and 4", events, effects)
	}
	if strings.Contains(buf.String(), "early and the later") {
		t.Fatalf("log contains the question: %s", buf.String())
	}
	if !strings.Contains(buf.String(), `"outcome":"transition"`) {
		t.Fatalf("log %s", buf.String())
	}
}

func TestEngineReviewCap(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	eng.ReviewCaps = &ReviewCaps{GapRounds: 2, RewriteRounds: 3}
	eng.Steps = map[State]Step{
		Planning: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: AwaitingReview}, nil
		},
		Harvesting: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: Writing}, nil
		},
		Writing: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: Reviewing}, nil
		},
		Reviewing: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: Harvesting}, nil
		},
	}
	job := mustCreate(t, eng, "q")
	mustRun(t, eng, "w")
	if err := eng.Approve(context.Background(), job.ID, "person"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		mustRun(t, eng, "w")
		mustRun(t, eng, "w")
		mustRun(t, eng, "w")
	}
	mustRun(t, eng, "w")
	mustRun(t, eng, "w")
	if _, err := eng.RunOnce(context.Background(), "w"); err == nil {
		t.Fatal("third review loop was allowed")
	}
	mustState(t, mem, job.ID, Failed)
}

func TestEngineBudget(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	eng.BudgetUSD = 0.10
	eng.Steps = map[State]Step{
		Planning: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: AwaitingReview}, nil
		},
		Harvesting: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: Writing, SpendDelta: 0.20, EvidenceDelta: 1}, nil
		},
	}
	job := mustCreate(t, eng, "q")
	mustRun(t, eng, "w")
	if err := eng.Approve(context.Background(), job.ID, "person"); err != nil {
		t.Fatal(err)
	}
	mustRun(t, eng, "w")
	got := mustGet(t, mem, job.ID)
	if got.State != string(Writing) || got.Error != "" {
		t.Fatalf("with evidence: %+v", got)
	}
	if err := eng.Cancel(context.Background(), job.ID, "person"); err != nil {
		t.Fatal(err)
	}

	eng.Steps[Harvesting] = func(context.Context, store.ResearchJob) (StepResult, error) {
		return StepResult{Next: Writing, SpendDelta: 0.20}, nil
	}
	job = mustCreate(t, eng, "q2")
	mustRun(t, eng, "w")
	if err := eng.Approve(context.Background(), job.ID, "person"); err != nil {
		t.Fatal(err)
	}
	mustRun(t, eng, "w")
	got = mustGet(t, mem, job.ID)
	if got.State != string(Failed) || got.Error != "budget_exhausted" {
		t.Fatalf("without evidence: %+v", got)
	}
}

func TestEngineCancelDropsStep(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	started := make(chan struct{})
	eng.Steps = map[State]Step{
		Planning: func(ctx context.Context, _ store.ResearchJob) (StepResult, error) {
			close(started)
			<-ctx.Done()
			return StepResult{}, ctx.Err()
		},
	}
	job := mustCreate(t, eng, "q")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := eng.RunOnce(ctx, "w")
		done <- err
	}()
	<-started
	cancel()
	if err := <-done; err == nil {
		t.Fatal("cancelled step returned nil")
	}
	effects, _ := mem.Effects(context.Background(), job.ID)
	events, _ := mem.Events(context.Background(), job.ID)
	if effects != 0 || events != 0 {
		t.Fatalf("effects=%d events=%d, want 0", effects, events)
	}
	eng.Steps[Planning] = func(context.Context, store.ResearchJob) (StepResult, error) {
		return StepResult{Next: AwaitingReview}, nil
	}
	mustRun(t, eng, "w2")
	mustState(t, mem, job.ID, AwaitingReview)
	effects, _ = mem.Effects(context.Background(), job.ID)
	if effects != 1 {
		t.Fatalf("effects after resume = %d", effects)
	}
}

func TestEngineStopReturnsThePlanToReview(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	job := mustCreate(t, eng, "q")
	eng.Steps = map[State]Step{
		Planning: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: AwaitingReview}, nil
		},
	}
	mustRun(t, eng, "w1")
	mustState(t, mem, job.ID, AwaitingReview)
	if err := eng.Approve(context.Background(), job.ID, "reader"); err != nil {
		t.Fatalf("approve: %v", err)
	}
	mustState(t, mem, job.ID, Harvesting)

	if err := eng.Stop(context.Background(), job.ID, "reader"); err != nil {
		t.Fatalf("stop: %v", err)
	}
	mustState(t, mem, job.ID, AwaitingReview)
	if err := eng.Stop(context.Background(), job.ID, "reader"); !errors.Is(err, store.ErrWrongState) {
		t.Fatalf("stop on a job already at review = %v, want ErrWrongState", err)
	}
}

func TestEngineDailyLimit(t *testing.T) {
	mem := newMem()
	mem.daily = 1
	eng := engine(mem, nil)
	mustCreate(t, eng, "q")
	_, err := eng.Create(context.Background(), "owner", "second", "literature-review", nil)
	var lim *store.ErrLimitReached
	if !asLimit(err, &lim) || lim.Limit != "daily" {
		t.Fatalf("err = %v", err)
	}
}

func engine(mem *memStore, buf *bytes.Buffer) *Engine {
	log := slog.New(slog.DiscardHandler)
	if buf != nil {
		log = slog.New(slog.NewJSONHandler(buf, nil))
	}
	return &Engine{
		Backend: mem, BudgetUSD: 0.25, Lease: time.Second, Log: log,
		Now: func() time.Time { return time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC) },
	}
}

func advanceSteps() map[State]Step {
	next := map[State]State{
		Planning: AwaitingReview, Harvesting: Writing, Writing: Reviewing, Reviewing: Done,
	}
	out := map[State]Step{}
	for from, to := range next {
		out[from] = func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: to}, nil
		}
	}
	return out
}

func mustCreate(t *testing.T, eng *Engine, question string) store.ResearchJob {
	t.Helper()
	job, err := eng.Create(context.Background(), "owner", question, "literature-review", nil)
	if err != nil {
		t.Fatal(err)
	}
	return job
}

func mustRun(t *testing.T, eng *Engine, worker string) {
	t.Helper()
	ok, err := eng.RunOnce(context.Background(), worker)
	if err != nil || !ok {
		t.Fatalf("RunOnce ok=%v err=%v", ok, err)
	}
}

func mustState(t *testing.T, mem *memStore, id uuid.UUID, want State) {
	t.Helper()
	got := mustGet(t, mem, id)
	if got.State != string(want) {
		t.Fatalf("state %s, want %s", got.State, want)
	}
}

func mustGet(t *testing.T, mem *memStore, id uuid.UUID) store.ResearchJob {
	t.Helper()
	job, err := mem.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return job
}

func asLimit(err error, dst **store.ErrLimitReached) bool {
	lim, ok := err.(*store.ErrLimitReached)
	if ok {
		*dst = lim
	}
	return ok
}

type memStore struct {
	mu      sync.Mutex
	daily   int
	capUSD  float64
	jobs    map[uuid.UUID]*store.ResearchJob
	order   []uuid.UUID
	events  map[uuid.UUID]int
	effects map[uuid.UUID]int
	leased  map[uuid.UUID]string
	today   map[string]int
	// attempts and attemptState mirror the per-state failure budget.
	attempts     map[uuid.UUID]int
	attemptState map[uuid.UUID]string
	// renewCount is how many times a lease was extended. A step that outlives
	// its lease must renew, or the job is reclaimed while still being worked.
	renewCount int
}

// renewals is how many lease extensions the store has served.
func (m *memStore) renewals() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.renewCount
}

func newMem() *memStore {
	return &memStore{
		daily: 10, capUSD: 20,
		jobs: map[uuid.UUID]*store.ResearchJob{}, events: map[uuid.UUID]int{},
		effects: map[uuid.UUID]int{}, leased: map[uuid.UUID]string{}, today: map[string]int{},
		attempts: map[uuid.UUID]int{}, attemptState: map[uuid.UUID]string{},
	}
}

func (m *memStore) Create(_ context.Context, owner, question, method string, followUpOf uuid.UUID, focusWorks []string, budget float64, _ time.Time) (store.ResearchJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.today[owner] >= m.daily {
		return store.ResearchJob{}, &store.ErrLimitReached{Limit: "daily"}
	}
	if budget > m.capUSD {
		return store.ResearchJob{}, &store.ErrLimitReached{Limit: "cap"}
	}
	m.capUSD -= budget
	m.today[owner]++
	id := uuid.New()
	job := store.ResearchJob{
		ID: id, Owner: owner, Question: question, State: string(Planning),
		Method: method, BudgetUSD: budget, RequestID: uuid.New(), FollowUpOf: followUpOf,
		FocusWorks: focusWorks,
	}
	m.jobs[id] = &job
	m.order = append(m.order, id)
	return job, nil
}

func (m *memStore) Claim(_ context.Context, worker string, _ time.Duration) (store.ResearchJob, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, id := range m.order {
		job := m.jobs[id]
		if !Runnable(State(job.State)) || m.leased[id] != "" {
			continue
		}
		m.leased[id] = worker
		return *job, true, nil
	}
	return store.ResearchJob{}, false, nil
}

func (m *memStore) ClaimByID(_ context.Context, id uuid.UUID, worker string, _ time.Duration) (store.ResearchJob, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job := m.jobs[id]
	if job == nil || !Runnable(State(job.State)) || m.leased[id] != "" {
		return store.ResearchJob{}, false, nil
	}
	m.leased[id] = worker
	return *job, true, nil
}

func (m *memStore) Release(_ context.Context, worker string, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.leased[id] == worker {
		delete(m.leased, id)
	}
	return nil
}

// FailStep mirrors the SQL: count the failure for this state, and move the job
// to failed once the budget is spent. It refuses when the lease is not held,
// which is what the real query's WHERE clause does.
func (m *memStore) FailStep(_ context.Context, worker string, id uuid.UUID, state string, maxAttempts int, reason string) (string, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job := m.jobs[id]
	if job == nil || job.State != state || m.leased[id] != worker {
		return "", 0, store.ErrResearchLeaseLost
	}
	if m.attemptState[id] != state {
		m.attemptState[id] = state
		m.attempts[id] = 0
	}
	m.attempts[id]++
	delete(m.leased, id)
	if m.attempts[id] >= maxAttempts {
		job.State = string(Failed)
		job.Error = reason
	}
	return job.State, m.attempts[id], nil
}

func (m *memStore) ClearAttempts(_ context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.attempts[id] = 0
	m.attemptState[id] = ""
	return nil
}

func (m *memStore) NoteFailure(_ context.Context, id uuid.UUID, _, _ string, _ int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events[id]++
	return nil
}

// Renew mirrors the SQL guard: only the worker holding the lease, and only in
// the state it claimed, may extend it.
func (m *memStore) Renew(_ context.Context, worker string, id uuid.UUID, state string, _ time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job := m.jobs[id]
	if job == nil || m.leased[id] != worker || job.State != state {
		return false, nil
	}
	m.renewCount++
	return true, nil
}

func (m *memStore) Finish(_ context.Context, worker string, id uuid.UUID, from string, fin store.ResearchFinish) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	job := m.jobs[id]
	if job == nil || job.State != from || m.leased[id] != worker {
		return nil
	}
	job.State = fin.Next
	job.SpendUSD = fin.SpendUSD
	if len(fin.Plan) > 0 {
		job.Plan = fin.Plan
	}
	job.Evidence = fin.Evidence
	job.ReviewRounds = fin.ReviewRounds
	job.Error = fin.Error
	job.Checkpoint = fin.Checkpoint
	delete(m.leased, id)
	m.events[id]++
	m.effects[id]++
	return nil
}

func (m *memStore) SetCheckpoint(_ context.Context, id uuid.UUID, checkpoint string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if job := m.jobs[id]; job != nil {
		job.Checkpoint = checkpoint
	}
	return nil
}

func (m *memStore) Approve(_ context.Context, id uuid.UUID, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	job := m.jobs[id]
	if job == nil || job.State != string(AwaitingReview) {
		return nil
	}
	if job.Checkpoint == store.CheckpointPostHarvest {
		job.State = string(Writing)
		job.Checkpoint = ""
	} else {
		job.State = string(Harvesting)
	}
	m.events[id]++
	return nil
}

func (m *memStore) Cancel(_ context.Context, id uuid.UUID, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	job := m.jobs[id]
	if job == nil {
		return nil
	}
	job.State = string(Cancelled)
	delete(m.leased, id)
	m.events[id]++
	return nil
}

func (m *memStore) Stop(_ context.Context, id uuid.UUID, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	job := m.jobs[id]
	if job == nil {
		return store.ErrResearchJobNotFound
	}
	if !Runnable(State(job.State)) {
		return store.ErrWrongState
	}
	job.State = string(AwaitingReview)
	job.Evidence = 0
	delete(m.leased, id)
	m.events[id]++
	return nil
}

func (m *memStore) SetScope(_ context.Context, id uuid.UUID, scope store.JobScope) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if job := m.jobs[id]; job != nil {
		job.Scope = scope
	}
	return nil
}

func (m *memStore) SetResearchFocusOnly(_ context.Context, id uuid.UUID, focusOnly bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if job := m.jobs[id]; job != nil {
		job.FocusOnly = focusOnly
	}
	return nil
}

func (m *memStore) SetFallbackPinned(_ context.Context, id uuid.UUID, pinned bool, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if job := m.jobs[id]; job != nil {
		job.FallbackPinned = pinned
		job.FallbackReason = reason
	}
	return nil
}

// mustJSON marshals a value for a scripted model answer.
func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func (m *memStore) Get(_ context.Context, id uuid.UUID) (store.ResearchJob, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job, ok := m.jobs[id]
	if !ok {
		return store.ResearchJob{}, store.ErrResearchJobNotFound
	}
	return *job, nil
}

func (m *memStore) Effects(_ context.Context, id uuid.UUID) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.effects[id], nil
}

func (m *memStore) Events(_ context.Context, id uuid.UUID) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.events[id], nil
}

// TestAFailingStepStopsAfterItsBudget is the bug that made a job look hung.
func TestAFailingStepStopsAfterItsBudget(t *testing.T) {
	mem := newMem()
	var runs int
	eng := engine(mem, nil)
	eng.MaxStepAttempts = 3
	eng.Steps = map[State]Step{
		Planning: func(context.Context, store.ResearchJob) (StepResult, error) {
			runs++
			return StepResult{}, errors.New("model: all providers failed: near-empty answer")
		},
	}
	job, err := eng.Create(context.Background(), "owner", "q", "literature-review", nil)
	if err != nil {
		t.Fatal(err)
	}
	for range 10 {
		_, err := eng.RunJob(context.Background(), "w", job.ID)
		if err != nil && !strings.Contains(err.Error(), "near-empty answer") {
			t.Fatalf("unexpected error: %v", err)
		}
		got, gerr := mem.Get(context.Background(), job.ID)
		if gerr != nil {
			t.Fatal(gerr)
		}
		if got.State == string(Failed) {
			break
		}
	}
	got, err := mem.Get(context.Background(), job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != string(Failed) {
		t.Fatalf("state = %s, want failed after the attempt budget", got.State)
	}
	if runs != 3 {
		t.Fatalf("ran %d times, want exactly the budget of 3", runs)
	}
	if got.Error == "" {
		t.Fatal("the job failed with no reason recorded")
	}
}

// TestASuccessfulStepResetsTheBudget stops one transient failure from counting
// against the next state. The review loop re-enters writing, and that pass is
// entitled to its own budget.
func TestASuccessfulStepResetsTheBudget(t *testing.T) {
	mem := newMem()
	var runs int
	eng := engine(mem, nil)
	eng.MaxStepAttempts = 3
	eng.Steps = map[State]Step{
		Planning: func(context.Context, store.ResearchJob) (StepResult, error) {
			runs++
			if runs == 1 {
				return StepResult{}, errors.New("transient")
			}
			return StepResult{Next: AwaitingReview}, nil
		},
	}
	job, err := eng.Create(context.Background(), "owner", "q", "literature-review", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := eng.RunJob(context.Background(), "w", job.ID); err == nil {
		t.Fatal("the first run should have failed")
	}
	if _, err := eng.RunJob(context.Background(), "w", job.ID); err != nil {
		t.Fatalf("the retry failed: %v", err)
	}
	if mem.attempts[job.ID] != 0 {
		t.Fatalf("attempts = %d after success, want 0", mem.attempts[job.ID])
	}
}

// TestAShutdownIsNotAFailure keeps a deploy from spending a job's budget: the
// worker stopping is the process's problem, not the step's.
func TestAShutdownIsNotAFailure(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	eng.MaxStepAttempts = 1
	eng.Steps = map[State]Step{
		Planning: func(ctx context.Context, _ store.ResearchJob) (StepResult, error) {
			return StepResult{}, ctx.Err()
		},
	}
	job, err := eng.Create(context.Background(), "owner", "q", "literature-review", nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := eng.RunJob(ctx, "w", job.ID); err == nil {
		t.Fatal("want the cancelled step to report an error")
	}
	got, err := mem.Get(context.Background(), job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State == string(Failed) {
		t.Fatal("a shutdown failed the job")
	}
	if mem.attempts[job.ID] != 0 {
		t.Fatalf("attempts = %d, want 0 after a shutdown", mem.attempts[job.ID])
	}
}

func TestEveryWayAJobGivesUpIsRecorded(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	var reasons []string
	eng.OnFailed = func(_ context.Context, _ store.ResearchJob, reason string) {
		reasons = append(reasons, reason)
	}
	eng.BudgetUSD = 0.10
	eng.Steps = map[State]Step{
		Planning: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: AwaitingReview}, nil
		},
		Harvesting: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: Writing, SpendDelta: 0.20}, nil
		},
	}
	job := mustCreate(t, eng, "q")
	mustRun(t, eng, "w")
	if err := eng.Approve(context.Background(), job.ID, "person"); err != nil {
		t.Fatal(err)
	}
	mustRun(t, eng, "w")

	if got := mustGet(t, mem, job.ID); got.State != string(Failed) {
		t.Fatalf("state = %q, want failed", got.State)
	}
	if len(reasons) != 1 {
		t.Fatalf("recorded %d failures, want 1: %v", len(reasons), reasons)
	}
	if reasons[0] != "budget_exhausted" {
		t.Fatalf("reason = %q, want budget_exhausted", reasons[0])
	}
}

func TestEngineStepCarriesJobOwnerAsSubject(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	var got string
	eng.Steps = map[State]Step{
		Planning: func(ctx context.Context, job store.ResearchJob) (StepResult, error) {
			got = model.SubjectFromContext(ctx)
			return StepResult{Next: AwaitingReview}, nil
		},
	}
	job, err := eng.Create(context.Background(), "owner-subject", "question", "literature-review", nil)
	if err != nil {
		t.Fatal(err)
	}
	mustRun(t, eng, "w")
	if got != "owner-subject" {
		t.Fatalf("subject in step ctx = %q, want owner-subject", got)
	}
	_ = job
}

func TestEngineStepStaysSubjectlessWhenMarked(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	var got string
	eng.Steps = map[State]Step{
		Planning: func(ctx context.Context, job store.ResearchJob) (StepResult, error) {
			got = model.SubjectFromContext(ctx)
			if job.Owner == "" {
				t.Fatal("job owner is empty")
			}
			return StepResult{Next: AwaitingReview}, nil
		},
	}
	if _, err := eng.Create(context.Background(), "eval-owner", "question", "literature-review", nil); err != nil {
		t.Fatal(err)
	}
	if ok, err := eng.RunOnce(model.WithoutSubject(context.Background()), "w"); err != nil || !ok {
		t.Fatalf("RunOnce ok=%v err=%v", ok, err)
	}
	if got != "" {
		t.Fatalf("subject in step ctx = %q, want empty for a subjectless run", got)
	}
}

func TestEngineStepStaysSubjectlessForAnEvalOwner(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	var got string
	eng.Steps = map[State]Step{
		Planning: func(ctx context.Context, job store.ResearchJob) (StepResult, error) {
			got = model.SubjectFromContext(ctx)
			return StepResult{Next: AwaitingReview}, nil
		},
	}
	if _, err := eng.Create(context.Background(), "eval-abc123", "question", "literature-review", nil); err != nil {
		t.Fatal(err)
	}
	mustRun(t, eng, "w")
	if got != "" {
		t.Fatalf("subject in step ctx = %q, want empty for an eval-owned job claimed by the resident worker", got)
	}
}

func TestSimpleRetrievalCompletesInOneStep(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	eng.Steps = map[State]Step{
		Planning: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: Done}, nil
		},
	}
	job, err := eng.Create(context.Background(), "owner", "q", simpleRetrievalMethod, nil)
	if err != nil {
		t.Fatal(err)
	}
	mustRun(t, eng, "w")
	mustState(t, mem, job.ID, Done)
	events, _ := mem.Events(context.Background(), job.ID)
	effects, _ := mem.Effects(context.Background(), job.ID)
	if events != 1 || effects != 1 {
		t.Fatalf("events=%d effects=%d, want 1 and 1", events, effects)
	}
}

func TestEngineBudgetFromWritingFinishesInReviewing(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	eng.BudgetUSD = 0.10
	var writes int
	eng.Steps = map[State]Step{
		Planning: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: AwaitingReview}, nil
		},
		Harvesting: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: Writing, EvidenceDelta: 1}, nil
		},
		Writing: func(context.Context, store.ResearchJob) (StepResult, error) {
			writes++
			return StepResult{Next: Reviewing, SpendDelta: 0.20}, nil
		},
	}
	job := mustCreate(t, eng, "q")
	mustRun(t, eng, "w")
	if err := eng.Approve(context.Background(), job.ID, "person"); err != nil {
		t.Fatal(err)
	}
	mustRun(t, eng, "w")
	mustRun(t, eng, "w")
	got := mustGet(t, mem, job.ID)
	if got.State != string(Reviewing) {
		t.Fatalf("state = %s, want reviewing: writing must route to the review edge its saved report survives in", got.State)
	}
	if got.SpendUSD != 0.20 {
		t.Fatalf("spend = %v, want the $0.20 the write cost committed once", got.SpendUSD)
	}
	if writes != 1 {
		t.Fatalf("writes = %d, want 1 write call", writes)
	}
	if ok, err := eng.RunOnce(context.Background(), "w"); err != nil || ok {
		t.Fatalf("job was claimable again: ok=%v err=%v", ok, err)
	}
}

func TestEngineBudgetFromReviewingFinishesDone(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	eng.BudgetUSD = 0.10
	eng.Steps = map[State]Step{
		Planning: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: AwaitingReview}, nil
		},
		Harvesting: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: Writing, EvidenceDelta: 1}, nil
		},
		Writing: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: Reviewing}, nil
		},
		Reviewing: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: Harvesting, SpendDelta: 0.20}, nil
		},
	}
	job := mustCreate(t, eng, "q")
	mustRun(t, eng, "w")
	if err := eng.Approve(context.Background(), job.ID, "person"); err != nil {
		t.Fatal(err)
	}
	mustRun(t, eng, "w")
	mustRun(t, eng, "w")
	mustRun(t, eng, "w")
	mustState(t, mem, job.ID, Done)
	if got := mustGet(t, mem, job.ID); got.SpendUSD != 0.20 {
		t.Fatalf("spend = %v, want 0.20", got.SpendUSD)
	}
}

func TestEngineIllegalNextSettlesFailedWithSpend(t *testing.T) {
	mem := newMem()
	eng := engine(mem, nil)
	eng.BudgetUSD = 1.0
	eng.Steps = map[State]Step{
		Planning: func(context.Context, store.ResearchJob) (StepResult, error) {
			return StepResult{Next: Planning}, nil
		},
	}
	job := mustCreate(t, eng, "q")
	if _, err := eng.RunOnce(context.Background(), "w"); err == nil {
		t.Fatal("an illegal transition returned nil")
	}
	got := mustGet(t, mem, job.ID)
	if got.State != string(Failed) {
		t.Fatalf("state = %s, want failed: an illegal post-step transition must settle the job", got.State)
	}
	if ok, err := eng.RunOnce(context.Background(), "w"); err != nil || ok {
		t.Fatalf("job was claimable again after an illegal transition: ok=%v err=%v", ok, err)
	}
}
