package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/server"
	"github.com/commoddity/tributary/backend/usage"
)

type fakeLimiter struct {
	reserveErr error
	settles    int
	releases   int
	records    int
	lastPrompt int
	lastExempt bool
}

func (f *fakeLimiter) Reserve(ctx context.Context, in usage.ReserveInput) (api.UsageHandle, error) {
	f.lastPrompt = in.PromptBytes
	f.lastExempt = auth.LimitExempt(ctx)
	if f.reserveErr != nil {
		return nil, f.reserveErr
	}
	return f, nil
}

func (f *fakeLimiter) Settle(_ context.Context, recs []model.UsageRecord) error {
	f.settles++
	f.records += len(recs)
	return nil
}

func (f *fakeLimiter) Release(context.Context) error {
	f.releases++
	return nil
}

// TestPostClarify_limitedBeforeStream is the ordering the accounts rule requires: the
// refusal is a plain JSON 429, not a 200 with a broken stream.
func TestPostClarify_limitedBeforeStream(t *testing.T) {
	reset := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	limiter := &fakeLimiter{reserveErr: &usage.LimitReachedError{Limit: usage.LimitDaily, ResetAt: reset}}
	st := newClarifyStore()
	c := testClarifier(t, `Answer [1] "Alpha bravo delta."`, hit())
	c.Store = st
	srv := serveClarify(t, clarifyDeps{runner: c, store: st, limiter: limiter})
	rec := postClarify(t, srv, uuid.New().String(), `{"question":"q"}`, true)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("code = %d, want 429; body %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want JSON, not a stream", ct)
	}
	var body struct {
		Code     string `json:"code"`
		Message  string `json:"message"`
		ResetsAt string `json:"resets_at"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v: %q", err, rec.Body.String())
	}
	if body.Code != "limit_reached" || body.Message == "" {
		t.Fatalf("body = %+v, want a limit_reached refusal with a message", body)
	}
	if body.ResetsAt != reset.Format(time.RFC3339) {
		t.Fatalf("resets_at = %q, want %q", body.ResetsAt, reset.Format(time.RFC3339))
	}
	if limiter.settles != 0 || limiter.releases != 0 {
		t.Fatalf("a refused request settled or released: %+v", limiter)
	}
}

func TestPostClarify_adminMarksLimitExempt(t *testing.T) {
	limiter := &fakeLimiter{}
	st := newClarifyStore()
	c := testClarifier(t, `Answer [1] "Alpha bravo delta."`, hit())
	c.Store = st
	srv := server.New(server.Options{Auth: authtest.Token("admin-token", auth.ResearchRun, auth.AdminManage), Handler: slog.NewJSONHandler(io.Discard, nil)})
	deps := api.ClarifyDeps{
		Runner: c, Store: st,
		Policy:          policy.Settings{FullText: policy.All, QuoteWords: 60},
		MaxMessageBytes: 2000, Heartbeat: time.Hour, Prompts: prompts.Loader{},
		Limiter: limiter,
	}
	server.Mount(srv, server.Deps{Chat: &deps})
	rec := postClarifyWithToken(t, srv, uuid.New().String(), `{"question":"q"}`, "admin-token")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d; body %s", rec.Code, rec.Body.String())
	}
	if !limiter.lastExempt {
		t.Fatal("an admin clear of limits reached the limiter unmarked")
	}
}

func TestPostClarify_nonAdminIsNotLimitExempt(t *testing.T) {
	limiter := &fakeLimiter{}
	st := newClarifyStore()
	c := testClarifier(t, `Answer [1] "Alpha bravo delta."`, hit())
	c.Store = st
	srv := server.New(server.Options{Auth: authtest.Token("dev-token", auth.ResearchRun), Handler: slog.NewJSONHandler(io.Discard, nil)})
	deps := api.ClarifyDeps{
		Runner: c, Store: st,
		Policy:          policy.Settings{FullText: policy.All, QuoteWords: 60},
		MaxMessageBytes: 2000, Heartbeat: time.Hour, Prompts: prompts.Loader{},
		Limiter: limiter,
	}
	server.Mount(srv, server.Deps{Chat: &deps})
	rec := postClarify(t, srv, uuid.New().String(), `{"question":"q"}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d; body %s", rec.Code, rec.Body.String())
	}
	if limiter.lastExempt {
		t.Fatal("a non-admin request was marked limit exempt")
	}
}

func TestPostClarify_limiterUnavailable(t *testing.T) {
	limiter := &fakeLimiter{reserveErr: usage.ErrUnavailable}
	st := newClarifyStore()
	c := testClarifier(t, `Answer [1] "Alpha bravo delta."`, hit())
	c.Store = st
	srv := serveClarify(t, clarifyDeps{runner: c, store: st, limiter: limiter})
	rec := postClarify(t, srv, uuid.New().String(), `{"question":"q"}`, true)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("code = %d, want 503; body %s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "usage_unavailable" {
		t.Fatalf("body = %v, want a usage_unavailable error", body)
	}
}

func TestPostClarify_settlesUsage(t *testing.T) {
	limiter := &fakeLimiter{}
	st := newClarifyStore()
	c := testClarifier(t, `Answer [1] "Alpha bravo delta."`, hit())
	c.Store = st
	srv := serveClarify(t, clarifyDeps{runner: c, store: st, limiter: limiter})
	rec := postClarify(t, srv, uuid.New().String(), `{"question":"q"}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d; body %s", rec.Code, rec.Body.String())
	}
	if limiter.settles != 1 {
		t.Fatalf("settles = %d, want 1", limiter.settles)
	}
	if limiter.records == 0 {
		t.Fatal("settle wrote no model records")
	}
	if limiter.releases != 0 {
		t.Fatalf("a successful answer released its reservation: %d", limiter.releases)
	}
}

// TestPostClarify_releasesOnAnswerFailure keeps the reservation from leaking when no
// answer was produced: a failed run releases rather than settling.
func TestPostClarify_releasesOnAnswerFailure(t *testing.T) {
	limiter := &fakeLimiter{}
	st := newClarifyStore()
	srv := serveClarify(t, clarifyDeps{
		runner: failingRunner{}, store: st, limiter: limiter,
	})
	rec := postClarify(t, srv, uuid.New().String(), `{"question":"q"}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("an SSE path sets 200 before the failure; got %d", rec.Code)
	}
	if limiter.releases != 1 {
		t.Fatalf("releases = %d, want 1", limiter.releases)
	}
	if limiter.settles != 0 {
		t.Fatalf("a failed answer settled usage: %d", limiter.settles)
	}
}

// TestPostClarify_reservesAssembledPromptSize proves the estimate is sized from
// the assembled prompt, not the raw question, and a refusal is JSON before the stream.
func TestPostClarify_reservesAssembledPromptSize(t *testing.T) {
	tests := []struct {
		name       string
		reserveErr error
		wantCode   int
		wantStream bool
	}{
		{name: "assembled size reserves", wantCode: http.StatusOK, wantStream: true},
		{name: "cap refusal before stream", reserveErr: &usage.LimitReachedError{Limit: usage.LimitCap, ResetAt: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)}, wantCode: http.StatusTooManyRequests},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limiter := &fakeLimiter{reserveErr: tt.reserveErr}
			st := newClarifyStore()
			runner := largePromptRunner{bytes: 48_000}
			srv := serveClarify(t, clarifyDeps{runner: runner, store: st, limiter: limiter})
			rec := postClarify(t, srv, uuid.New().String(), `{"question":"q"}`, true)
			if rec.Code != tt.wantCode {
				t.Fatalf("code = %d, want %d; body %s", rec.Code, tt.wantCode, rec.Body.String())
			}
			if limiter.lastPrompt != 48_000 {
				t.Fatalf("reserved PromptBytes = %d, want the assembled 48000, not len(question)", limiter.lastPrompt)
			}
			if tt.wantStream {
				if !strings.Contains(rec.Body.String(), "event: ") {
					t.Fatalf("expected an SSE stream, got %q", rec.Body.String())
				}
				return
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("Content-Type = %q, want JSON, not a stream", ct)
			}
			if strings.Contains(rec.Body.String(), "event: ") {
				t.Fatalf("a refusal opened an SSE stream: %s", rec.Body.String())
			}
		})
	}
}

func TestPostClarify_searchUnaffectedByLimit(t *testing.T) {
	limiter := &fakeLimiter{reserveErr: &usage.LimitReachedError{Limit: usage.LimitCap, ResetAt: time.Now()}}
	st := newClarifyStore()
	c := testClarifier(t, `Answer [1] "Alpha bravo delta."`, hit())
	c.Store = st
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	deps := api.ClarifyDeps{Runner: c, Store: st, Limiter: limiter}
	retrieval := api.Deps{Keep: 4}
	server.Mount(srv, server.Deps{Chat: &deps, Retrieval: &retrieval})

	req := httptest.NewRequest(http.MethodGet, "/v1/search?q=pigeons", nil)
	req.Header.Set("Authorization", "Bearer dev-token")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code == http.StatusTooManyRequests {
		t.Fatal("search was metered by the clarify limiter")
	}
}

type failingRunner struct{}

func (failingRunner) Get(context.Context, string, uuid.UUID) (research.View, error) {
	return research.View{State: "done"}, nil
}

func (failingRunner) Clarify(context.Context, string, uuid.UUID, string, func(clarify.Event) error) error {
	return errors.New("retrieval down")
}

func (failingRunner) AssemblePrompt(context.Context, string, uuid.UUID, string) (int, error) {
	return 16, nil
}

type largePromptRunner struct {
	bytes int
}

func (l largePromptRunner) Get(_ context.Context, _ string, id uuid.UUID) (research.View, error) {
	return research.View{ID: id, State: "done"}, nil
}

func (l largePromptRunner) AssemblePrompt(context.Context, string, uuid.UUID, string) (int, error) {
	return l.bytes, nil
}

func (l largePromptRunner) Clarify(_ context.Context, _ string, _ uuid.UUID, _ string, sink func(clarify.Event) error) error {
	return sink(clarify.Event{Type: clarify.EventDone})
}
