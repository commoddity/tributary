package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/identity"
	"github.com/commoddity/tributary/backend/research"
)

var _ followUpDriver = (*apiResearchDriver)(nil)
var _ researchJobDriver = (*apiResearchDriver)(nil)

type evalAPIOptions struct {
	URL          string
	ClientID     string
	ClientSecret string
}

func (o evalAPIOptions) enabled() bool {
	return strings.TrimSpace(o.URL) != "" || strings.TrimSpace(o.ClientID) != "" ||
		strings.TrimSpace(o.ClientSecret) != ""
}

func (o evalAPIOptions) resolve(cfg config.Config) (evalAPIOptions, error) {
	out := o
	if strings.TrimSpace(out.URL) == "" {
		out.URL = strings.TrimSpace(cfg.HTTPListen)
	}
	if strings.TrimSpace(out.URL) == "" {
		return out, errors.New("api eval needs --api-url or a configured http.listen")
	}
	if !strings.Contains(out.URL, "://") {
		out.URL = "http://" + out.URL
	}
	if strings.TrimSpace(out.ClientID) == "" {
		out.ClientID = strings.TrimSpace(cfg.EvalClientID)
	}
	if strings.TrimSpace(out.ClientSecret) == "" {
		out.ClientSecret = strings.TrimSpace(cfg.EvalClientSecret)
	}
	if strings.TrimSpace(out.ClientID) == "" {
		return out, errors.New("api eval needs --api-client-id or identity.eval_client_id")
	}
	if strings.TrimSpace(out.ClientSecret) == "" {
		return out, errors.New("api eval needs --api-client-secret or TRIBUTARY_IDENTITY__EVAL_CLIENT_SECRET")
	}
	out.URL = strings.TrimRight(out.URL, "/")
	return out, nil
}

type apiResearchDriver struct {
	baseURL  string
	client   *http.Client
	tokens   tokenGetter
	svc      *research.Service
	timing   *timingRecorder
	captured map[uuid.UUID]*research.Coverage
}

type tokenGetter interface {
	Token(ctx context.Context) (string, error)
}

func newAPIResearchDriver(cfg config.Config, svc *research.Service, opts evalAPIOptions, timing *timingRecorder) (*apiResearchDriver, error) {
	resolved, err := opts.resolve(cfg)
	if err != nil {
		return nil, err
	}
	httpClient, err := identity.NewHTTPClient(cfg.IdentityCAFile)
	if err != nil {
		return nil, fmt.Errorf("identity.ca_file: %w", err)
	}
	creds, err := identity.NewClientCredentials(identity.ClientCredentialsSettings{
		Issuer: cfg.IdentityIssuer, Audience: cfg.IdentityAudience,
		ClientID: resolved.ClientID, ClientSecret: resolved.ClientSecret,
		Scope: "research:run", Client: httpClient,
	})
	if err != nil {
		return nil, err
	}
	apiHTTP := *httpClient
	apiHTTP.Timeout = 0
	return &apiResearchDriver{
		baseURL: resolved.URL,
		client:  &apiHTTP,
		tokens:  creds,
		svc:     svc,
		timing:  timing,
	}, nil
}

func (d *apiResearchDriver) do(ctx context.Context, method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, d.baseURL+path, reader)
	if err != nil {
		return err
	}
	tok, err := d.tokens.Token(ctx)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	res, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("api %s %s: %s", method, path, apiErrorText(res.StatusCode, raw))
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

func apiErrorText(status int, raw []byte) string {
	var e struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &e) == nil {
		switch {
		case e.Error != "" && e.Message != "":
			return fmt.Sprintf("%d %s: %s", status, e.Error, e.Message)
		case e.Message != "":
			return fmt.Sprintf("%d %s", status, e.Message)
		case e.Error != "":
			return fmt.Sprintf("%d %s", status, e.Error)
		}
	}
	text := strings.TrimSpace(string(raw))
	if len(text) > 200 {
		text = text[:200]
	}
	if text == "" {
		return fmt.Sprintf("%d", status)
	}
	return fmt.Sprintf("%d %s", status, text)
}

type researchViewResponse struct {
	ID         uuid.UUID          `json:"id"`
	State      string             `json:"state"`
	Error      string             `json:"error_message"`
	Checkpoint string             `json:"checkpoint"`
	Coverage   *research.Coverage `json:"coverage"`
}

func (d *apiResearchDriver) Start(ctx context.Context, _ string, question, method string) (researchJob, error) {
	if method == "" {
		method = "literature-review"
	}
	payload := map[string]any{"question": question, "method": method}
	var view researchViewResponse
	if err := d.do(ctx, http.MethodPost, "/v1/research", payload, &view); err != nil {
		return researchJob{}, err
	}
	return researchJob{ID: view.ID, State: view.State}, nil
}

func (d *apiResearchDriver) StartFollowUp(ctx context.Context, _ string, parent uuid.UUID, question string) (researchJob, error) {
	payload := map[string]any{"question": question, "follow_up_of": parent.String()}
	var view researchViewResponse
	if err := d.do(ctx, http.MethodPost, "/v1/research", payload, &view); err != nil {
		return researchJob{}, err
	}
	return researchJob{ID: view.ID, State: view.State}, nil
}

func (d *apiResearchDriver) Approve(ctx context.Context, _ string, id uuid.UUID) error {
	var view researchViewResponse
	return d.do(ctx, http.MethodPost, "/v1/research/"+id.String()+"/approve", nil, &view)
}

// RunJob is a no-op on the HTTP driver: the API server's resident worker claims
// and steps jobs after approval, and the polled drive loop waits for it.
func (d *apiResearchDriver) RunJob(context.Context, string, uuid.UUID) (bool, error) {
	return false, nil
}

func (d *apiResearchDriver) State(ctx context.Context, id uuid.UUID) (string, error) {
	var view researchViewResponse
	if err := d.do(ctx, http.MethodGet, "/v1/research/"+id.String(), nil, &view); err != nil {
		return "", err
	}
	if d.timing != nil {
		d.timing.transition(id, view.State)
	}
	return view.State, nil
}

func (d *apiResearchDriver) Spend(ctx context.Context, id uuid.UUID) (float64, error) {
	job, err := d.svc.Engine.Backend.Get(ctx, id)
	if err != nil {
		return 0, err
	}
	return job.SpendUSD, nil
}

func (d *apiResearchDriver) Bundle(ctx context.Context, id uuid.UUID) (research.Bundle, error) {
	return d.svc.DebugJobBundle(ctx, id)
}

func (d *apiResearchDriver) CaptureCoverage(ctx context.Context, _ string, id uuid.UUID) error {
	var view researchViewResponse
	if err := d.do(ctx, http.MethodGet, "/v1/research/"+id.String(), nil, &view); err != nil {
		return err
	}
	if view.Checkpoint != store.CheckpointPostHarvest || view.Coverage == nil {
		return nil
	}
	if d.captured == nil {
		d.captured = map[uuid.UUID]*research.Coverage{}
	}
	d.captured[id] = view.Coverage
	return nil
}

func (d *apiResearchDriver) capturedCoverage(id uuid.UUID) *research.Coverage {
	if d.captured == nil {
		return nil
	}
	return d.captured[id]
}

var pollInterval = 500 * time.Millisecond

const pollWaitLimit = 90 * time.Minute

func drivePolledResearchJob(ctx context.Context, driver researchJobDriver, owner string, job researchJob) (string, error) {
	lastApproved := ""
	if job.State == "awaiting_review" {
		captureCheckpointCoverage(ctx, driver, owner, job.ID)
		if err := driver.Approve(ctx, owner, job.ID); err != nil {
			return "", fmt.Errorf("approve: %w", err)
		}
		lastApproved = "awaiting_review"
	}
	waitLimit := pollWaitLimit
	if deadline, ok := ctx.Deadline(); ok {
		waitLimit = time.Until(deadline)
	}
	deadline := time.Now().Add(waitLimit)
	for {
		state, err := driver.State(ctx, job.ID)
		if err != nil {
			return "", fmt.Errorf("read state: %w", err)
		}
		if terminalJobState(state) {
			return state, nil
		}
		if state == "awaiting_review" && lastApproved != "awaiting_review" {
			captureCheckpointCoverage(ctx, driver, owner, job.ID)
			if err := driver.Approve(ctx, owner, job.ID); err != nil {
				return "", fmt.Errorf("approve in %q: %w", state, err)
			}
			lastApproved = "awaiting_review"
			continue
		}
		if state != "awaiting_review" {
			lastApproved = ""
		}
		if time.Now().After(deadline) {
			return "", fmt.Errorf("stalled in %q", state)
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}

type timingRecorder struct {
	mu      sync.Mutex
	entries map[uuid.UUID]*jobTiming
	order   []uuid.UUID
}

type jobTiming struct {
	QuestionID  string       `json:"question_id"`
	JobID       string       `json:"job_id"`
	Method      string       `json:"method"`
	Start       time.Time    `json:"started_at"`
	End         time.Time    `json:"ended_at,omitempty"`
	DurationMS  int64        `json:"duration_ms"`
	FinalState  string       `json:"final_state,omitempty"`
	Transitions []stateStamp `json:"transitions,omitempty"`
}

type stateStamp struct {
	State     string    `json:"state"`
	At        time.Time `json:"at"`
	ElapsedMS int64     `json:"elapsed_ms"`
}

func newTimingRecorder() *timingRecorder {
	return &timingRecorder{entries: make(map[uuid.UUID]*jobTiming)}
}

func (tr *timingRecorder) start(questionID, method string, id uuid.UUID) {
	if tr == nil {
		return
	}
	tr.mu.Lock()
	defer tr.mu.Unlock()
	if _, ok := tr.entries[id]; ok {
		return
	}
	tr.entries[id] = &jobTiming{
		QuestionID: questionID,
		JobID:      id.String(),
		Method:     method,
		Start:      time.Now().UTC(),
	}
	tr.order = append(tr.order, id)
}

func (tr *timingRecorder) transition(id uuid.UUID, state string) {
	if tr == nil {
		return
	}
	tr.mu.Lock()
	defer tr.mu.Unlock()
	entry, ok := tr.entries[id]
	if !ok {
		return
	}
	now := time.Now().UTC()
	if n := len(entry.Transitions); n > 0 && entry.Transitions[n-1].State == state {
		return
	}
	entry.Transitions = append(entry.Transitions, stateStamp{
		State:     state,
		At:        now,
		ElapsedMS: now.Sub(entry.Start).Milliseconds(),
	})
}

func (tr *timingRecorder) finish(id uuid.UUID, finalState string) {
	if tr == nil {
		return
	}
	tr.mu.Lock()
	defer tr.mu.Unlock()
	entry, ok := tr.entries[id]
	if !ok {
		return
	}
	now := time.Now().UTC()
	entry.End = now
	entry.DurationMS = now.Sub(entry.Start).Milliseconds()
	entry.FinalState = finalState
}

func (tr *timingRecorder) write(dir string) error {
	if tr == nil || dir == "" {
		return nil
	}
	tr.mu.Lock()
	defer tr.mu.Unlock()
	out := make([]jobTiming, 0, len(tr.order))
	for _, id := range tr.order {
		if entry, ok := tr.entries[id]; ok {
			out = append(out, *entry)
		}
	}
	raw, err := json.MarshalIndent(map[string]any{"jobs": out}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "timing.json"), raw, 0o600)
}
