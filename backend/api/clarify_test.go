package api_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/clarify"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/server"
	"github.com/commoddity/tributary/backend/usage"
)

type sseFrame struct {
	event string
	data  string
}

func parseSSE(body string) []sseFrame {
	var out []sseFrame
	var cur sseFrame
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "event: ") {
			cur.event = strings.TrimPrefix(line, "event: ")
		} else if strings.HasPrefix(line, "data: ") {
			cur.data = strings.TrimPrefix(line, "data: ")
		} else if line == "" && cur.event != "" {
			out = append(out, cur)
			cur = sseFrame{}
		}
	}
	return out
}

// testClarifier is the real answer path over fakes, so a test that asserts the wire
// format also exercises the verification the product depends on.
func testClarifier(t *testing.T, answer string, hit search.Hit) research.CorpusClarifier {
	t.Helper()
	rec := &model.MemRecorder{}
	fake := &search.FakeRetriever{
		SearchFn: func(context.Context, search.SearchRequest) (search.SearchResponse, error) {
			return search.SearchResponse{Hits: []search.Hit{hit}}, nil
		},
		ExpandFn: func(context.Context, int64) (reading.Unit, error) {
			return reading.Unit{ChunkID: 10, Text: "Alpha bravo delta."}, nil
		},
	}
	chain := &model.Chain{
		Chat:     []model.Hop{{Caller: model.FakeCaller{Fake: model.NewFake([]model.FakeStep{{Text: answer, Provider: "prov", Model: "mod"}}, rec)}}},
		Recorder: usage.ChainRecorder{},
	}
	return research.CorpusClarifier{
		Engine:  clarify.NewEngine(fake, chain, slog.New(slog.DiscardHandler), 4),
		Prompts: prompts.Loader{},
	}
}

type clarifyDeps struct {
	runner  api.ClarifyRunner
	store   *memChatStore
	limiter api.ClarifyLimiter
}

func serveClarify(t *testing.T, d clarifyDeps) *server.Server {
	t.Helper()
	srv := server.New(server.Options{Auth: authtest.DevToken("dev-token"), Handler: slog.NewJSONHandler(io.Discard, nil)})
	deps := api.ClarifyDeps{
		Runner: d.runner, Store: d.store,
		Policy:          policy.Settings{FullText: policy.All, QuoteWords: 60},
		MaxMessageBytes: 2000, Heartbeat: time.Hour, Prompts: prompts.Loader{},
		Limiter: d.limiter,
	}
	server.Mount(srv, server.Deps{Chat: &deps})
	return srv
}

func postClarify(t *testing.T, srv *server.Server, jobID, body string, token bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/research/"+jobID+"/clarify", strings.NewReader(body))
	if token {
		req.Header.Set("Authorization", "Bearer dev-token")
	}
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func postClarifyWithToken(t *testing.T, srv *server.Server, jobID, body, tok string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/research/"+jobID+"/clarify", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func hit() search.Hit {
	return search.Hit{
		ChunkIDs: []int64{10}, Score: 1, DocumentID: 1, Title: "Doc",
		Kind: contract.KindArticle, Source: "src",
	}
}

// TestPostClarify_sseOrder is the stream contract: meta first, done last, and a
// citation the reader can act on in between.
func TestPostClarify_sseOrder(t *testing.T) {
	st := newClarifyStore()
	c := testClarifier(t, `Answer [1] "Alpha bravo delta."`, hit())
	c.Store = st
	srv := serveClarify(t, clarifyDeps{runner: c, store: st})
	rec := postClarify(t, srv, uuid.New().String(), `{"question":"what does alpha mean here"}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	frames := parseSSE(rec.Body.String())
	if len(frames) == 0 {
		t.Fatal("no frames")
	}
	if frames[0].event != "meta" {
		t.Fatalf("first=%q", frames[0].event)
	}
	if last := frames[len(frames)-1]; last.event != "done" {
		t.Fatalf("last=%q", last.event)
	}
	var cited bool
	for _, f := range frames {
		if f.event != "citation" {
			continue
		}
		var payload map[string]any
		_ = json.Unmarshal([]byte(f.data), &payload)
		if n, ok := payload["n"].(float64); ok && int(n) == 1 {
			cited = true
		}
	}
	if !cited {
		t.Fatalf("frames=%+v", frames)
	}
}

// TestPostClarify_persistsCitations keeps the reload honest: the chips a reader sees
// live are the rows they see after a refresh.
func TestPostClarify_persistsCitations(t *testing.T) {
	st := &captureChatStore{memChatStore: *newClarifyStore()}
	c := testClarifier(t, `Answer [1] "Alpha bravo delta."`, hit())
	c.Store = st
	srv := serveClarify(t, clarifyDeps{runner: c, store: &st.memChatStore})
	rec := postClarify(t, srv, uuid.New().String(), `{"question":"what does alpha mean here"}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	if st.citations != 1 || st.last.Citations[0].Quote != "Alpha bravo delta." {
		t.Fatalf("citations=%+v", st.last.Citations)
	}
}

// TestPostClarify_numbersFromTheConversation pins conversation-wide numbering: a
// second answer continues from the highest number already shown.
func TestPostClarify_numbersFromTheConversation(t *testing.T) {
	st := &captureChatStore{memChatStore: *newClarifyStore()}
	st.highestCitation = 4
	c := testClarifier(t, `Answer [1] "Alpha bravo delta."`, hit())
	c.Store = st
	srv := serveClarify(t, clarifyDeps{runner: c, store: &st.memChatStore})
	rec := postClarify(t, srv, uuid.New().String(), `{"question":"what does alpha mean here"}`, true)
	frames := parseSSE(rec.Body.String())
	for _, f := range frames {
		if f.event == "citation" && !strings.Contains(f.data, `"n":5`) {
			t.Fatalf("citation did not continue the numbering: %s", f.data)
		}
	}
	if !strings.Contains(st.last.Content, "[5]") {
		t.Fatalf("prose was not shifted: %q", st.last.Content)
	}
}

func TestPostClarify_errorsAndGuards(t *testing.T) {
	st := newClarifyStore()
	ok := testClarifier(t, `ok answer text here`, hit())
	ok.Store = st
	tests := []struct {
		name     string
		runner   api.ClarifyRunner
		token    bool
		body     string
		wantCode int
		wantErr  string
	}{
		{name: "no token", runner: ok, token: false, body: `{"question":"q"}`, wantCode: http.StatusUnauthorized},
		{name: "too long", runner: ok, token: true, body: fmt.Sprintf(`{"question":%q}`, strings.Repeat("a", 2001)), wantCode: http.StatusBadRequest, wantErr: "question_too_long"},
		{name: "empty", runner: ok, token: true, body: `{"question":"  "}`, wantCode: http.StatusBadRequest, wantErr: "empty_question"},
		{name: "bad id", runner: ok, token: true, body: `{"question":"q"}`, wantCode: http.StatusNotFound, wantErr: "not_found"},
		{name: "nil runner", runner: nil, token: true, body: `{"question":"q"}`, wantCode: http.StatusServiceUnavailable, wantErr: "not_configured"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := serveClarify(t, clarifyDeps{runner: tt.runner, store: st})
			id := uuid.New().String()
			if tt.name == "bad id" {
				id = "not-a-uuid"
			}
			rec := postClarify(t, srv, id, tt.body, tt.token)
			if rec.Code != tt.wantCode {
				t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
			}
			if tt.wantErr != "" {
				var out map[string]string
				_ = json.Unmarshal(rec.Body.Bytes(), &out)
				if out["error"] != tt.wantErr {
					t.Fatalf("err=%v", out)
				}
			}
		})
	}
}

// TestPostClarify_refusesAnotherOwnersJob is the ownership rule: a job that is not the
// caller's reports 404 and no stream opens, so a probe cannot tell "not yours" from
// "does not exist".
func TestPostClarify_refusesAnotherOwnersJob(t *testing.T) {
	st := &captureChatStore{memChatStore: *newClarifyStore()}
	st.jobOwner = "someone-else"
	c := testClarifier(t, `Answer [1] "Alpha bravo delta."`, hit())
	c.Store = st
	srv := serveClarify(t, clarifyDeps{runner: c, store: &st.memChatStore})
	rec := postClarify(t, srv, uuid.New().String(), `{"question":"q"}`, true)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out["error"] != "not_found" {
		t.Fatalf("error=%v, want not_found", out)
	}
	if st.citations != 0 {
		t.Fatalf("a refused request wrote %d citations", st.citations)
	}
}

// TestPostClarify_citationCarriesProvenance protects the citation card: author and
// outbound link are resolved on the hit, and a regression that drops them shows here
// rather than as a blank tooltip.
func TestPostClarify_citationCarriesProvenance(t *testing.T) {
	when := time.Date(2026, 3, 12, 0, 0, 0, 0, time.UTC)
	h := hit()
	h.DocumentID = 42
	h.Title = "River Notes"
	h.SourceName = "Public Domain Shelf"
	h.SourceURL = "https://example.test/shelf"
	h.Summary = "What it argues."
	h.Authors = []string{"A. Writer"}
	h.PublishedAt = &when
	h.SourceLink = "https://example.test/river"
	st := newClarifyStore()
	st.report.Sources = []report.Source{{
		ChunkID: 10, DocumentID: 42, Title: "River Notes",
		Kind: "article", SourceName: "Public Domain Shelf",
		Authors: []string{"A. Writer"}, PublishedAt: &when,
		SourceLink: "https://example.test/river",
	}}
	c := testClarifier(t, `Answer [1] "Alpha bravo delta."`, h)
	c.Store = st
	srv := serveClarify(t, clarifyDeps{runner: c, store: st})
	rec := postClarify(t, srv, uuid.New().String(), `{"question":"q"}`, true)

	for _, f := range parseSSE(rec.Body.String()) {
		if f.event != "citation" {
			continue
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(f.data), &payload); err != nil {
			t.Fatal(err)
		}
		if payload["source_name"] != "Public Domain Shelf" {
			t.Fatalf("source_name=%v", payload["source_name"])
		}
		if payload["source_link"] != "https://example.test/river" {
			t.Fatalf("source_link=%v", payload["source_link"])
		}
		if payload["document_id"] != float64(42) {
			t.Fatalf("document_id=%v", payload["document_id"])
		}
	}
}

type missingKeyRunner struct{ subject string }

func (m *missingKeyRunner) Get(_ context.Context, owner string, id uuid.UUID) (research.View, error) {
	return research.View{ID: id, State: "done"}, nil
}

func (m *missingKeyRunner) Clarify(ctx context.Context, _ string, _ uuid.UUID, _ string, _ func(clarify.Event) error) error {
	m.subject = model.SubjectFromContext(ctx)
	return model.ErrSubjectKeyMissing
}

func (m *missingKeyRunner) AssemblePrompt(context.Context, string, uuid.UUID, string) (int, error) {
	return 16, nil
}

func TestPostClarify_missingReportStillStreamsError(t *testing.T) {
	st := newClarifyStore()
	st.noReport = true
	c := testClarifier(t, `Answer [1] "Alpha bravo delta."`, hit())
	c.Store = st
	srv := serveClarify(t, clarifyDeps{runner: c, store: st})
	rec := postClarify(t, srv, uuid.New().String(), `{"question":"q"}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	var found bool
	for _, f := range parseSSE(rec.Body.String()) {
		if f.event != "error" {
			continue
		}
		var payload map[string]string
		_ = json.Unmarshal([]byte(f.data), &payload)
		if payload["code"] == "report_not_found" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no report_not_found error event in: %s", rec.Body.String())
	}
}

func TestPostClarify_missingKeyEvent(t *testing.T) {
	st := newClarifyStore()
	runner := &missingKeyRunner{}
	srv := serveClarify(t, clarifyDeps{runner: runner, store: st})
	rec := postClarify(t, srv, uuid.New().String(), `{"question":"q"}`, true)
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	var found bool
	for _, f := range parseSSE(rec.Body.String()) {
		if f.event != "error" {
			continue
		}
		var payload map[string]string
		_ = json.Unmarshal([]byte(f.data), &payload)
		if payload["code"] == "key_missing" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no key_missing error event in: %s", rec.Body.String())
	}
	if runner.subject != "dev" {
		t.Fatalf("runner subject = %q, want dev", runner.subject)
	}
}
