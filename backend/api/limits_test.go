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

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/chat"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/server"
	"github.com/commoddity/tributary/backend/usage"
)

// fakeLimiter lets a test choose the admission outcome.
type fakeLimiter struct {
	reserveErr  error
	settleErr   error
	releaseErr  error
	releases    int
	settles     int
	records     int
	settledRecs []model.UsageRecord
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
	f.settledRecs = append(f.settledRecs, recs...)
	return f.settleErr
}

func (f *fakeLimiter) Release(context.Context) error {
	f.releases++
	return f.releaseErr
}

func chatDeps(t *testing.T, limiter api.ChatLimiter) api.ChatDeps {
	t.Helper()
	st := newMemChatStore()
	eng := testChatEngine(t, `Answer [1] "Alpha bravo delta."`)
	return api.ChatDeps{
		Engine: eng, Store: st, Policy: policy.Settings{FullText: policy.All, QuoteWords: 60},
		MaxMessageBytes: 2000, Heartbeat: time.Hour, Prompts: prompts.Loader{},
		Limiter: limiter,
	}
}

func postChat(t *testing.T, deps api.ChatDeps) *httptest.ResponseRecorder {
	t.Helper()
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	server.Mount(srv, server.Deps{Chat: &deps})
	req := httptest.NewRequest(http.MethodPost, "/v1/chat", strings.NewReader(`{"message":"question long enough"}`))
	req.Header.Set("Authorization", "Bearer dev-token")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func TestPostChat_limitedBeforeStream(t *testing.T) {
	reset := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	limiter := &fakeLimiter{reserveErr: &usage.LimitReachedError{Limit: usage.LimitDaily, ResetAt: reset}}
	rec := postChat(t, chatDeps(t, limiter))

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
	if body.Code != "limit_reached" {
		t.Fatalf("code = %q, want limit_reached", body.Code)
	}
	if body.Message == "" {
		t.Fatal("a refusal must carry a message")
	}
	if body.ResetsAt != reset.Format(time.RFC3339) {
		t.Fatalf("resets_at = %q, want %q", body.ResetsAt, reset.Format(time.RFC3339))
	}
	if limiter.settles != 0 || limiter.releases != 0 {
		t.Fatalf("a refused request settled or released: %+v", limiter)
	}
}

func TestPostChat_limiterUnavailable(t *testing.T) {
	limiter := &fakeLimiter{reserveErr: usage.ErrUnavailable}
	rec := postChat(t, chatDeps(t, limiter))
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

func TestPostChat_settlesUsage(t *testing.T) {
	limiter := &fakeLimiter{}
	rec := postChat(t, chatDeps(t, limiter))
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

func TestPostChat_releasesOnEngineFailure(t *testing.T) {
	deps := chatDeps(t, &fakeLimiter{})
	// An engine whose retriever fails after admission must release, not settle.
	deps.Engine = failingEngine(t)
	rec := postChat(t, deps)
	if rec.Code != http.StatusOK {
		t.Fatalf("an SSE path sets 200 before the failure; got %d", rec.Code)
	}
	lim := deps.Limiter.(*fakeLimiter)
	if lim.releases != 1 {
		t.Fatalf("releases = %d, want 1", lim.releases)
	}
	if lim.settles != 0 {
		t.Fatalf("a failed answer settled usage: %d", lim.settles)
	}
}

func TestPostChat_searchUnaffectedByLimit(t *testing.T) {
	// A refusing limiter must not touch the retrieval routes at all.
	limiter := &fakeLimiter{reserveErr: &usage.LimitReachedError{Limit: usage.LimitCap, ResetAt: time.Now()}}
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	chat := chatDeps(t, limiter)
	retrieval := api.Deps{Keep: 4}
	server.Mount(srv, server.Deps{Chat: &chat, Retrieval: &retrieval})

	req := httptest.NewRequest(http.MethodGet, "/v1/search?q=pigeons", nil)
	req.Header.Set("Authorization", "Bearer dev-token")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code == http.StatusTooManyRequests {
		t.Fatal("search was metered by the chat limiter")
	}
}

// failingEngine returns an engine whose retrieval fails, so Answer returns an
// error after admission.
func failingEngine(t *testing.T) *chat.Engine {
	t.Helper()
	rec := &model.MemRecorder{}
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{}, errors.New("retrieval down")
		},
	}
	chain := &model.Chain{
		Utility:  []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{Text: `{"rewrites":[]}`}}, rec)}}},
		Chat:     []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{Text: "unused"}}, rec)}}},
		Recorder: usage.ChainRecorder{},
	}
	return chat.NewEngine(fake, chain, slog.New(slog.DiscardHandler), 4)
}
