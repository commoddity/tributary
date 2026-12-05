package research

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/internal/store"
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
	// Two review loops, then the third is refused and the job stays in reviewing.
	for range 2 {
		mustRun(t, eng, "w") // harvesting -> writing
		mustRun(t, eng, "w") // writing -> reviewing
		mustRun(t, eng, "w") // reviewing -> harvesting
	}
	mustRun(t, eng, "w")
	mustRun(t, eng, "w")
	if _, err := eng.RunOnce(context.Background(), "w"); err == nil {
		t.Fatal("third review loop was allowed")
	}
	mustState(t, mem, job.ID, Reviewing)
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

func TestEngineDailyLimit(t *testing.T) {
	mem := newMem()
	mem.daily = 1
	eng := engine(mem, nil)
	mustCreate(t, eng, "q")
	_, err := eng.Create(context.Background(), "owner", "second", "literature-review")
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
	job, err := eng.Create(context.Background(), "owner", question, "literature-review")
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
	}
}

func (m *memStore) Create(_ context.Context, owner, question, method string, budget float64, _ time.Time) (store.ResearchJob, error) {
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
		Method: method, BudgetUSD: budget, RequestID: uuid.New(),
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
	delete(m.leased, id)
	m.events[id]++
	m.effects[id]++
	return nil
}

func (m *memStore) Approve(_ context.Context, id uuid.UUID, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	job := m.jobs[id]
	if job == nil || job.State != string(AwaitingReview) {
		return nil
	}
	job.State = string(Harvesting)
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
	return *m.jobs[id], nil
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
