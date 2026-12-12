package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/server"
	"github.com/commoddity/tributary/backend/usage"
)

type fakeLimiter struct {
	reserveErr error
	settles    int
	releases   int
	records    int
}

func (f *fakeLimiter) Reserve(context.Context, usage.ReserveInput) (api.UsageHandle, error) {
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

func TestPostClarify_searchUnaffectedByLimit(t *testing.T) {
	// A refusing limiter must not touch the retrieval routes at all.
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

// failingRunner fails after admission, which is what a retrieval outage looks like.
type failingRunner struct{}

func (failingRunner) Get(context.Context, string, uuid.UUID) (research.View, error) {
	return research.View{State: "done"}, nil
}

func (failingRunner) Clarify(context.Context, string, uuid.UUID, string, func(clarify.Event) error) error {
	return errors.New("retrieval down")
}
