package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/research"
)

type staticToken string

func (s staticToken) Token(context.Context) (string, error) { return string(s), nil }

func TestDrivePolledResearchJob_completes(t *testing.T) {
	prev := pollInterval
	pollInterval = time.Millisecond
	t.Cleanup(func() { pollInterval = prev })

	d := &pollDriver{states: []string{"harvesting", "writing", "reviewing", "done"}}
	state, err := drivePolledResearchJob(t.Context(), d, "owner", researchJob{ID: uuid.New(), State: "awaiting_review"})
	if err != nil {
		t.Fatalf("drive polled: %v", err)
	}
	if state != "done" {
		t.Fatalf("state = %q, want done", state)
	}
	if d.approvals != 1 {
		t.Fatalf("approvals = %d, want 1", d.approvals)
	}
}

func TestDrivePolledResearchJob_approvesMidRunCheckpoint(t *testing.T) {
	prev := pollInterval
	pollInterval = time.Millisecond
	t.Cleanup(func() { pollInterval = prev })

	d := &pollDriver{states: []string{"planning", "harvesting", "awaiting_review", "harvesting", "done"}}
	state, err := drivePolledResearchJob(t.Context(), d, "owner", researchJob{ID: uuid.New(), State: "awaiting_review"})
	if err != nil {
		t.Fatalf("drive polled: %v", err)
	}
	if state != "done" {
		t.Fatalf("state = %q, want done", state)
	}
	if d.approvals < 2 {
		t.Fatalf("approvals = %d, want at least 2", d.approvals)
	}
}

func TestDrivePolledResearchJob_timesOutWhenStalled(t *testing.T) {
	prev := pollInterval
	pollInterval = time.Millisecond
	t.Cleanup(func() { pollInterval = prev })

	d := &pollDriver{states: []string{"harvesting"}, stalled: true}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	_, err := drivePolledResearchJob(ctx, d, "owner", researchJob{ID: uuid.New(), State: "harvesting"})
	if err == nil {
		t.Fatal("expected error for a stalled polled job")
	}
}

func TestPollWaitLimit_exceedsOneSlowJob(t *testing.T) {
	if pollWaitLimit < 30*time.Minute {
		t.Fatalf("pollWaitLimit = %v; a healthy API-worker job needs more than the old 15m bound", pollWaitLimit)
	}
}

type pollDriver struct {
	states    []string
	polls     int
	approvals int
	stalled   bool
}

func (p *pollDriver) Start(context.Context, string, string, string) (researchJob, error) {
	return researchJob{}, nil
}

func (p *pollDriver) Approve(context.Context, string, uuid.UUID) error {
	p.approvals++
	return nil
}

func (p *pollDriver) RunJob(context.Context, string, uuid.UUID) (bool, error) {
	return false, nil
}

func (p *pollDriver) State(context.Context, uuid.UUID) (string, error) {
	if p.stalled {
		return p.states[0], nil
	}
	state := p.states[p.polls]
	if state != "awaiting_review" && p.polls < len(p.states)-1 {
		p.polls++
	}
	if state == "awaiting_review" {
		if p.approvals > 0 && p.polls < len(p.states)-1 {
			p.polls++
		}
	}
	return state, nil
}

func (p *pollDriver) Spend(context.Context, uuid.UUID) (float64, error) { return 0, nil }

func (p *pollDriver) Bundle(context.Context, uuid.UUID) (research.Bundle, error) {
	return research.Bundle{}, nil
}

func TestAPIResearchDriver_callsEndpointsAndParsesViews(t *testing.T) {
	jobID := uuid.New()
	var (
		mu       sync.Mutex
		requests []string
		approved bool
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.Method+" "+r.URL.Path)
		mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/research":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": jobID, "state": "awaiting_review"})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/research/"+jobID.String()+"/approve":
			mu.Lock()
			approved = true
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"id": jobID, "state": "harvesting"})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/research/"+jobID.String():
			_ = json.NewEncoder(w).Encode(map[string]any{"id": jobID, "state": "harvesting"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	d := &apiResearchDriver{baseURL: srv.URL, client: srv.Client(), tokens: staticToken("tok")}
	job, err := d.Start(t.Context(), "ignored-owner", "How did it change?", "literature-review")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if job.ID != jobID || job.State != "awaiting_review" {
		t.Fatalf("job = %+v", job)
	}
	if err := d.Approve(t.Context(), "ignored-owner", jobID); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	state, err := d.State(t.Context(), jobID)
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if state != "harvesting" {
		t.Fatalf("state = %q", state)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 3 {
		t.Fatalf("requests = %v", requests)
	}
	if !approved {
		t.Fatal("approve was not called")
	}
}

func TestAPIResearchDriver_surfacesAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "limit_reached", "message": "daily limit reached"})
	}))
	defer srv.Close()
	d := &apiResearchDriver{baseURL: srv.URL, client: srv.Client(), tokens: staticToken("tok")}
	_, err := d.Start(t.Context(), "owner", "q", "")
	if err == nil || !strings.Contains(err.Error(), "limit_reached") {
		t.Fatalf("err = %v, want limit_reached", err)
	}
}

func TestEvalAPIOptions_resolveAndFallbacks(t *testing.T) {
	cfg := config.Config{
		HTTPListen:       "0.0.0.0:8080",
		EvalClientID:     "tributary-eval",
		EvalClientSecret: "secret",
	}
	opts, err := evalAPIOptions{URL: "127.0.0.1:8080/"}.resolve(cfg)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if opts.URL != "http://127.0.0.1:8080" || opts.ClientID != "tributary-eval" || opts.ClientSecret != "secret" {
		t.Fatalf("opts = %+v", opts)
	}
	opts, err = evalAPIOptions{URL: "http://127.0.0.1:8080/"}.resolve(cfg)
	if err != nil || opts.URL != "http://127.0.0.1:8080" {
		t.Fatalf("resolve explicit url = %+v, %v", opts, err)
	}
	if _, err := (evalAPIOptions{}).resolve(config.Config{}); err == nil {
		t.Fatal("expected error with no client id/secret")
	}
}

func TestTimingRecorder_writesTransitions(t *testing.T) {
	dir := t.TempDir()
	tr := newTimingRecorder()
	id := uuid.New()
	tr.start("q1", "literature-review", id)
	tr.transition(id, "awaiting_review")
	tr.transition(id, "harvesting")
	tr.transition(id, "harvesting")
	tr.finish(id, "done")
	if err := tr.write(dir); err != nil {
		t.Fatalf("write: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "timing.json"))
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Jobs []jobTiming `json:"jobs"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Jobs) != 1 || out.Jobs[0].QuestionID != "q1" || out.Jobs[0].FinalState != "done" {
		t.Fatalf("timing = %+v", out.Jobs)
	}
	if len(out.Jobs[0].Transitions) != 2 {
		t.Fatalf("transitions = %d, want 2 (duplicate collapsed)", len(out.Jobs[0].Transitions))
	}
}
