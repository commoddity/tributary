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
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/server"
)

func TestResearchCreateAndRead(t *testing.T) {
	jobID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	fake := &researchFake{view: research.View{
		ID: jobID, State: "awaiting_review", Method: "literature-review",
		Plan: json.RawMessage(`{"version":"v1","method":"literature-review"}`),
	}}
	srv := researchServer(fake)
	body := strings.NewReader(`{"question":"How did the term change?"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/research", body)
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("create %d %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created["state"] != "awaiting_review" || created["method"] != "literature-review" {
		t.Fatalf("body %s", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/research/"+jobID.String(), nil)
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/research/"+jobID.String(), nil)
	req.Header.Set("Authorization", "Bearer other")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other user %d", rec.Code)
	}
}

func TestResearchCreateCarriesTheScope(t *testing.T) {
	fake := &researchFake{view: research.View{ID: uuid.New(), State: "awaiting_review", Method: "compare-sources"}}
	srv := researchServer(fake)
	body := strings.NewReader(`{"question":"Compare these","method":"compare-sources",` +
		`"focus_works":["A","B"],"kinds":["book"],"include_journalism":false,` +
		`"published_after":"2010-01-01T00:00:00Z","range_stated":true}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/research", body)
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("create %d %s", rec.Code, rec.Body.String())
	}
	if len(fake.scopeWorks) != 2 || fake.scopeWorks[0] != "A" {
		t.Fatalf("focus_works = %v, want [A B] carried to the runner", fake.scopeWorks)
	}
	if fake.scope.IncludeJournalism {
		t.Fatal("an explicit exclude did not reach the runner")
	}
}

func TestResearchGetCarriesTheScope(t *testing.T) {
	jobID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	after := time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	fake := &researchFake{view: research.View{
		ID: jobID, State: "harvesting", Method: "build-a-timeline",
		Scope: store.JobScope{
			IncludeJournalism: false, Kinds: []string{"book"},
			PublishedAfter: &after, RangeStated: true,
		},
	}}
	srv := researchServer(fake)
	req := httptest.NewRequest(http.MethodGet, "/v1/research/"+jobID.String(), nil)
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get %d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Scope struct {
			Kinds             []string `json:"kinds"`
			IncludeJournalism bool     `json:"include_journalism"`
			PublishedAfter    string   `json:"published_after"`
			RangeStated       bool     `json:"range_stated"`
		} `json:"scope"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Scope.IncludeJournalism {
		t.Fatalf("the job reports news as included: %s", rec.Body.String())
	}
	if len(body.Scope.Kinds) != 1 || body.Scope.Kinds[0] != "book" {
		t.Fatalf("scope kinds = %v", body.Scope.Kinds)
	}
	if body.Scope.PublishedAfter != "2010-01-01T00:00:00Z" {
		t.Fatalf("published_after = %q", body.Scope.PublishedAfter)
	}
	if !body.Scope.RangeStated {
		t.Fatal("the job lost the stated range")
	}
}

func TestResearchPlanningStatusReturnsQuestionFlavour(t *testing.T) {
	fake := &researchFake{scope: store.JobScope{
		Kinds:    []string{"book"},
		NewsMode: store.NewsExclude,
	}}
	srv := researchServer(fake)
	req := httptest.NewRequest(http.MethodPost, "/v1/research/status",
		strings.NewReader(`{"question":"How did the port strike spread?","method":"build-a-timeline","focus_works":["The Ports of the Red Sea"],"focus_only":true,"kinds":["book"],"news_mode":"exclude"}`))
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d %s", rec.Code, rec.Body.String())
	}
	if fake.planningQuestion != "How did the port strike spread?" {
		t.Fatalf("planning question = %q", fake.planningQuestion)
	}
	if fake.planningExtra.Method != "build-a-timeline" || !fake.planningExtra.FocusOnly ||
		len(fake.planningExtra.FocusWorks) != 1 || fake.planningExtra.FocusWorks[0] != "The Ports of the Red Sea" {
		t.Fatalf("planning extra = %+v", fake.planningExtra)
	}
	if fake.planningExtra.Scope.NewsMode != store.NewsExclude || len(fake.planningExtra.Scope.Kinds) != 1 || fake.planningExtra.Scope.Kinds[0] != "book" {
		t.Fatalf("planning scope = %+v", fake.planningExtra.Scope)
	}
	if fake.scopeRequest.NewsMode != store.NewsExclude || len(fake.scopeRequest.Kinds) != 1 || fake.scopeRequest.Kinds[0] != "book" {
		t.Fatalf("scope request = %+v", fake.scopeRequest)
	}
	if !strings.Contains(rec.Body.String(), `"flavour_key":"planning"`) ||
		!strings.Contains(rec.Body.String(), "Tracing what shapes") {
		t.Fatalf("body %s missing planning flavour", rec.Body.String())
	}
}

func TestResearchSourcesCarriesTheKindFilter(t *testing.T) {
	fake := &researchFake{}
	srv := researchServer(fake)
	req := httptest.NewRequest(http.MethodGet, "/v1/research/sources?q=growth&kind=book&kind=article", nil)
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("sources %d %s", rec.Code, rec.Body.String())
	}
	if len(fake.sourceKinds) != 2 || fake.sourceKinds[0] != "book" || fake.sourceKinds[1] != "article" {
		t.Fatalf("kind params = %v, want [book article]", fake.sourceKinds)
	}
	if !strings.Contains(rec.Body.String(), "How Europe Underdeveloped Africa") {
		t.Fatalf("body %s does not list the found work", rec.Body.String())
	}
}

func TestResearchSourcesWithoutAKindSearchesEveryKind(t *testing.T) {
	fake := &researchFake{}
	srv := researchServer(fake)
	req := httptest.NewRequest(http.MethodGet, "/v1/research/sources?q=growth", nil)
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("sources %d %s", rec.Code, rec.Body.String())
	}
	if fake.sourceKinds != nil {
		t.Fatalf("an unfiltered search carried kinds %v", fake.sourceKinds)
	}
}

func TestResearchSourcesCarriesThePageAndExclusions(t *testing.T) {
	fake := &researchFake{}
	srv := researchServer(fake)
	req := httptest.NewRequest(http.MethodGet,
		"/v1/research/sources?q=growth&page=3&exclude=A+Book&exclude=Another+Book", nil)
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("sources %d %s", rec.Code, rec.Body.String())
	}
	if fake.sourceQuery.Page != 3 {
		t.Fatalf("page = %d, want 3", fake.sourceQuery.Page)
	}
	if len(fake.sourceQuery.Excluded) != 2 || fake.sourceQuery.Excluded[0] != "A Book" {
		t.Fatalf("exclusions = %v, want both chosen titles", fake.sourceQuery.Excluded)
	}
	body := rec.Body.String()
	for _, want := range []string{`"total"`, `"matched"`, `"per_page"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("body %s does not carry %s", body, want)
		}
	}
}

func TestResearchSourcesRefusesAPageThatIsNotAPositiveNumber(t *testing.T) {
	fake := &researchFake{}
	srv := researchServer(fake)
	for _, page := range []string{"0", "-2", "first"} {
		req := httptest.NewRequest(http.MethodGet, "/v1/research/sources?q=growth&page="+page, nil)
		req.Header.Set("Authorization", "Bearer research")
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("page %q answered %d, want 400: %s", page, rec.Code, rec.Body.String())
		}
	}
}

func TestResearchCreateRefusesABadScope(t *testing.T) {
	fake := &researchFake{view: research.View{ID: uuid.New()}, scopeErr: research.ErrScopeEmptyKinds}
	srv := researchServer(fake)
	req := httptest.NewRequest(http.MethodPost, "/v1/research", strings.NewReader(`{"question":"q","kinds":[]}`))
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("create %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "invalid_scope") {
		t.Fatalf("body %s does not name the scope code", rec.Body.String())
	}
}

func TestResearchFollowUpUsesTheParent(t *testing.T) {
	parentID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	fake := &researchFake{view: research.View{
		ID: uuid.New(), State: "harvesting", Method: "compare-sources",
	}}
	srv := researchServer(fake)
	body := strings.NewReader(`{"question":"Widen this to the reception","follow_up_of":"` + parentID.String() + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/research", body)
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("follow-up %d %s", rec.Code, rec.Body.String())
	}
	if fake.followUp != parentID {
		t.Fatalf("follow_up_of = %s, want %s", fake.followUp, parentID)
	}
	if fake.asked != "Widen this to the reception" {
		t.Fatalf("question = %q", fake.asked)
	}
}

func TestResearchFollowUpRefusals(t *testing.T) {
	fake := &researchFake{err: research.ErrNotFollowable}
	srv := researchServer(fake)
	body := strings.NewReader(`{"question":"q","follow_up_of":"` + uuid.NewString() + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/research", body)
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "not_followable") {
		t.Fatalf("unfinished parent %d %s", rec.Code, rec.Body.String())
	}

	fake.err = research.ErrNotFound
	req = httptest.NewRequest(http.MethodPost, "/v1/research",
		strings.NewReader(`{"question":"q","follow_up_of":"`+uuid.NewString()+`"}`))
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing parent %d %s", rec.Code, rec.Body.String())
	}

	fake.err = nil
	req = httptest.NewRequest(http.MethodPost, "/v1/research", strings.NewReader(`{"question":"q","follow_up_of":"nope"}`))
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad parent id %d %s", rec.Code, rec.Body.String())
	}
}

func TestResearchRejectsBadInputAndLimits(t *testing.T) {
	srv := researchServer(&researchFake{err: &store.ErrLimitReached{Limit: "daily", ResetAt: time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)}})
	req := httptest.NewRequest(http.MethodPost, "/v1/research", strings.NewReader(`{"question":""}`))
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty question %d", rec.Code)
	}

	long := strings.Repeat("a", 4001)
	req = httptest.NewRequest(http.MethodPost, "/v1/research", strings.NewReader(`{"question":"`+long+`"}`))
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("long question %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/research", strings.NewReader(`{"question":"How did the term change?"}`))
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), `"code":"limit_reached"`) {
		t.Fatalf("limit %d %s", rec.Code, rec.Body.String())
	}

	invalid := researchServer(&researchFake{
		view: research.View{ID: uuid.MustParse("22222222-2222-2222-2222-222222222222"), State: "planning"},
		err:  research.ErrPlanInvalid,
	})
	req = httptest.NewRequest(http.MethodPost, "/v1/research", strings.NewReader(`{"question":"How did the term change?"}`))
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	invalid.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), `"state":"planning"`) {
		t.Fatalf("invalid plan %d %s", rec.Code, rec.Body.String())
	}
}

func TestResearchCheckpoint(t *testing.T) {
	jobID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	srv := researchServer(&researchFake{view: research.View{
		ID: jobID, State: "awaiting_review", Method: "literature-review",
		Question: "How did the term change?",
		Plan:     json.RawMessage(`{"version":"v1","method":"literature-review"}`),
	}})

	req := httptest.NewRequest(http.MethodGet, "/v1/research", nil)
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"jobs"`) {
		t.Fatalf("list %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/research/methods", nil)
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "literature-review") {
		t.Fatalf("methods %d %s", rec.Code, rec.Body.String())
	}

	edit := `{"revision":1,"plan":{"version":"v1","method":"literature-review","sub_questions":[],"concepts":[],"relations":[]}}`
	req = httptest.NewRequest(http.MethodPatch, "/v1/research/"+jobID.String()+"/plan", strings.NewReader(edit))
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("edit %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPatch, "/v1/research/"+jobID.String()+"/plan", strings.NewReader(`{"plan":{}}`))
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing revision %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPatch, "/v1/research/"+jobID.String()+"/plan",
		strings.NewReader(`{"revision":99,"plan":{"version":"v1","method":"literature-review"}}`))
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "stale_plan") {
		t.Fatalf("stale %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/research/"+jobID.String()+"/approve", nil)
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"state":"harvesting"`) {
		t.Fatalf("approve %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/research/"+jobID.String()+"/approve", nil)
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("second approve %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/research/"+jobID.String()+"/cancel", nil)
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"state":"cancelled"`) {
		t.Fatalf("cancel %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/research/"+jobID.String()+"/cancel", nil)
	req.Header.Set("Authorization", "Bearer other")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("other cancel %d", rec.Code)
	}
}

func researchServer(fake *researchFake) *server.Server {
	return researchServerWithOptions(fake, api.ResearchOptions{})
}

func researchServerWithOptions(fake *researchFake, opts api.ResearchOptions) *server.Server {
	srv := server.New(server.Options{
		Auth:    researchTokens{},
		Handler: slog.NewJSONHandler(io.Discard, nil),
	})
	server.Mount(srv, server.Deps{Research: &server.ResearchDeps{Runner: fake, EvalClientID: opts.EvalClientID}})
	return srv
}

func TestResearchEvalClientMapsOwnerAndExemptsLimits(t *testing.T) {
	fake := &researchFake{view: research.View{ID: uuid.New(), State: "awaiting_review", Method: "literature-review"}}
	srv := researchServerWithOptions(fake, api.ResearchOptions{EvalClientID: "tributary-eval"})
	body := strings.NewReader(`{"question":"How did the term change?"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/research", body)
	req.Header.Set("Authorization", "Bearer eval")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("eval create %d %s", rec.Code, rec.Body.String())
	}
	if fake.lastOwner != research.EvalOwnerPrefix+"tributary-eval@clients" {
		t.Fatalf("owner = %q, want eval-tributary-eval@clients", fake.lastOwner)
	}
	if fake.startExempt == nil || !*fake.startExempt {
		t.Fatal("an eval client research create reached the runner unmarked")
	}
}

func TestResearchUnknownEvalClientKeepsRawOwner(t *testing.T) {
	fake := &researchFake{view: research.View{ID: uuid.New(), State: "awaiting_review", Method: "literature-review"}}
	srv := researchServerWithOptions(fake, api.ResearchOptions{EvalClientID: "tributary-eval"})
	req := httptest.NewRequest(http.MethodPost, "/v1/research", strings.NewReader(`{"question":"q"}`))
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("research create %d %s", rec.Code, rec.Body.String())
	}
	if fake.lastOwner != "owner" {
		t.Fatalf("owner = %q, want raw subject", fake.lastOwner)
	}
	if fake.startExempt == nil || *fake.startExempt {
		t.Fatal("a non-admin non-eval client was marked limit exempt")
	}
}

func TestResearchAdminMarksLimitExempt(t *testing.T) {
	fake := &researchFake{view: research.View{ID: uuid.New(), State: "done", Method: "simple-retrieval"}}
	srv := researchServer(fake)
	req := httptest.NewRequest(http.MethodPost, "/v1/research", strings.NewReader(`{"question":"q","method":"simple-retrieval"}`))
	req.Header.Set("Authorization", "Bearer admin")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin create %d %s", rec.Code, rec.Body.String())
	}
	if fake.startExempt == nil || !*fake.startExempt {
		t.Fatal("an admin research create reached the runner unmarked")
	}
}

type researchTokens struct{}

func (researchTokens) Authenticate(_ context.Context, token string) (auth.Identity, error) {
	switch token {
	case "research":
		return auth.Identity{Subject: "owner", Permissions: []auth.Permission{auth.ResearchRun}}, nil
	case "admin":
		return auth.Identity{Subject: "owner", Permissions: []auth.Permission{auth.ResearchRun, auth.AdminManage}}, nil
	case "other":
		return auth.Identity{Subject: "someone-else", Permissions: []auth.Permission{auth.ResearchRun}}, nil
	case "eval":
		return auth.Identity{Subject: "tributary-eval@clients", Permissions: []auth.Permission{auth.ResearchRun}}, nil
	default:
		return auth.Identity{}, auth.ErrInvalidToken
	}
}

type researchFake struct {
	view research.View
	err  error
	// followUp records the parent a follow-up named, so a test can assert the route
	// used it rather than creating a first question.
	followUp uuid.UUID
	asked    string
	// compiled records that the thread's reports were merged into one turn.
	compiled         bool
	scope            store.JobScope
	scopeRequest     research.JobScopeRequest
	scopeErr         error
	scopeWorks       []string
	scopeFocusOnly   bool
	sourceKinds      []string
	sourceQuery      research.SourceQuery
	planningQuestion string
	planningExtra    research.PlanningStatusContext
	startExempt      *bool
	lastOwner        string
	relationRows     []map[string]any
}

func (f *researchFake) Start(context.Context, string, *uuid.UUID, bool, string, string) (research.View, error) {
	return f.view, f.err
}

func (f *researchFake) StartScoped(ctx context.Context, owner string, _ *uuid.UUID, _ bool, question, _ string, focusWorks []string, focusOnly bool, scope store.JobScope) (research.View, error) {
	f.scope, f.scopeWorks, f.asked, f.scopeFocusOnly = scope, focusWorks, question, focusOnly
	f.lastOwner = owner
	exempt := auth.LimitExempt(ctx)
	f.startExempt = &exempt
	return f.view, f.err
}

func (f *researchFake) ResolveJobScopeRequest(_ context.Context, req research.JobScopeRequest) (store.JobScope, error) {
	f.scopeRequest = req
	return f.scope, f.scopeErr
}

func (f *researchFake) CheckScopeRequirement(string, store.JobScope) error {
	return f.scopeErr
}

func (f *researchFake) StartFollowUp(_ context.Context, _ string, req research.FollowUp) (research.View, error) {
	f.followUp = req.Parent
	f.asked = req.Question
	return f.view, f.err
}

func (f *researchFake) List(_ context.Context, owner string, _ int) ([]research.Summary, error) {
	if owner != "owner" {
		return nil, nil
	}
	return []research.Summary{{ID: f.view.ID, Question: "How did the term change?", State: f.view.State, Method: f.view.Method}}, nil
}

func (f *researchFake) MethodSummaries() []map[string]any {
	return []map[string]any{{"name": "literature-review"}}
}

func (f *researchFake) UpdatePlan(_ context.Context, owner string, id uuid.UUID, revision int, _ research.Plan) (research.View, error) {
	if owner != "owner" || id != f.view.ID {
		return research.View{}, research.ErrNotFound
	}
	if revision != 1 {
		return research.View{}, store.ErrStalePlan
	}
	return f.view, f.err
}

func (f *researchFake) SaveOpenQuestionEdits(_ context.Context, owner string, id uuid.UUID, edit research.OpenQuestionEdit) (research.OpenQuestionEdit, error) {
	if owner != "owner" || id != f.view.ID {
		return research.OpenQuestionEdit{}, research.ErrNotFound
	}
	if f.err != nil {
		return research.OpenQuestionEdit{}, f.err
	}
	out := research.OpenQuestionEdit{Edited: map[string]string{}, Dismissed: []string{}}
	for from, to := range edit.Edited {
		out.Edited[from] = to
	}
	out.Dismissed = append(out.Dismissed, edit.Dismissed...)
	return out, nil
}

func (f *researchFake) EditPlan(context.Context, string, uuid.UUID, string, string) (research.View, string, error) {
	return f.view, "I did not change the questions", f.err
}

func (f *researchFake) SearchSources(_ context.Context, q research.SourceQuery) (research.SourceSearch, error) {
	if f.err != nil {
		return research.SourceSearch{}, f.err
	}
	if q.Text == "" {
		return research.SourceSearch{Sources: []research.SourceOption{}, Page: 1, PerPage: research.SourcePageSize}, nil
	}
	f.sourceKinds = q.Kinds
	f.sourceQuery = q
	return research.SourceSearch{
		Sources: []research.SourceOption{{ID: 7, Title: "How Europe Underdeveloped Africa", Year: 1972}},
		Total:   1, Matched: 1, Page: q.Page, PerPage: research.SourcePageSize,
	}, nil
}

func (f *researchFake) PlanningStatus(_ context.Context, question string, extra research.PlanningStatusContext) []string {
	f.planningQuestion = question
	f.planningExtra = extra
	if f.err != nil {
		return []string{"Initializing..."}
	}
	return []string{"Tracing what shapes " + question}
}

func (f *researchFake) Approve(_ context.Context, owner string, id uuid.UUID) (research.View, error) {
	if owner != "owner" || id != f.view.ID {
		return research.View{}, research.ErrNotFound
	}
	if f.view.State != "awaiting_review" {
		return research.View{}, store.ErrWrongState
	}
	f.view.State = "harvesting"
	return f.view, nil
}

func (f *researchFake) Export(_ context.Context, owner string, id uuid.UUID) (report.Report, error) {
	if owner != "owner" || id != f.view.ID || f.view.State != "done" {
		if owner != "owner" || id != f.view.ID {
			return report.Report{}, research.ErrNotFound
		}
		return report.Report{}, store.ErrReportNotFound
	}
	return report.Report{Question: "How did the term change?", Summary: "It narrowed."}, nil
}

func (f *researchFake) Report(_ context.Context, owner string, id uuid.UUID) (research.ReportView, error) {
	if owner != "owner" || id != f.view.ID || f.view.State != "done" {
		return research.ReportView{}, research.ErrNotFound
	}
	return research.ReportView{Summary: "It narrowed.", Partial: false, Relations: f.relationRows}, nil
}

func (f *researchFake) Compile(_ context.Context, owner string, id uuid.UUID) (report.Report, error) {
	if owner != "owner" || id != f.view.ID || f.view.State != "done" {
		return report.Report{}, research.ErrNotFound
	}
	return report.Report{Question: "How did the term change?", Summary: "It narrowed."}, nil
}

func (f *researchFake) CompileIntoThread(_ context.Context, owner string, id uuid.UUID) error {
	if owner != "owner" || id != f.view.ID || f.view.State != "done" {
		return research.ErrNotFound
	}
	f.compiled = true
	return nil
}

func (f *researchFake) Subscribe(string) (<-chan research.Event, func()) {
	ch := make(chan research.Event)
	return ch, func() { close(ch) }
}

func (f *researchFake) Cancel(_ context.Context, owner string, id uuid.UUID) (research.View, error) {
	if owner != "owner" || id != f.view.ID {
		return research.View{}, research.ErrNotFound
	}
	f.view.State = "cancelled"
	return f.view, nil
}

func (f *researchFake) Stop(_ context.Context, owner string, id uuid.UUID) (research.View, error) {
	if owner != "owner" || id != f.view.ID {
		return research.View{}, research.ErrNotFound
	}
	if f.view.State != "harvesting" && f.view.State != "planning" {
		return research.View{}, store.ErrWrongState
	}
	f.view.State = "awaiting_review"
	return f.view, nil
}

func (f *researchFake) ClearCheckpoint(_ context.Context, owner string, id uuid.UUID) error {
	if owner != "owner" || id != f.view.ID {
		return research.ErrNotFound
	}
	if f.view.State != "awaiting_review" {
		return store.ErrWrongState
	}
	return nil
}

func (f *researchFake) Get(_ context.Context, owner string, id uuid.UUID) (research.View, error) {
	if owner != "owner" || id != f.view.ID {
		return research.View{}, research.ErrNotFound
	}
	if f.err != nil && !errors.Is(f.err, research.ErrPlanInvalid) {
		return research.View{}, f.err
	}
	return f.view, nil
}

func TestAStoppedJobGivesTheReaderASentenceAndTheOperatorRedactedDetail(t *testing.T) {
	jobID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	fake := &researchFake{view: research.View{
		ID: jobID, State: "failed", Method: "literature-review",
		Plan:  json.RawMessage(`{"version":"v1","method":"literature-review"}`),
		Error: "research: report json: unexpected end of JSON input Authorization: Bearer sk-live-1",
	}}
	srv := researchServer(fake)

	req := httptest.NewRequest(http.MethodGet, "/v1/research/"+jobID.String(), nil)
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get %d %s", rec.Code, rec.Body.String())
	}

	var body struct {
		ErrorMessage string `json:"error_message"`
		Error        string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.ErrorMessage == "" {
		t.Fatal("no sentence for the reader")
	}
	if !strings.HasPrefix(body.ErrorMessage, "The ") || !strings.HasSuffix(body.ErrorMessage, ".") {
		t.Fatalf("not a sentence: %q", body.ErrorMessage)
	}
	if strings.Contains(body.ErrorMessage, "research:") {
		t.Fatalf("the engine's prefix reached the reader: %q", body.ErrorMessage)
	}
	if strings.Contains(body.Error, "sk-live-1") {
		t.Fatalf("a credential survived into the detail: %q", body.Error)
	}
	if !strings.Contains(body.Error, "unexpected end of JSON") {
		t.Fatalf("the detail lost the cause: %q", body.Error)
	}
}

func TestPostResearch_missingKeyRefused(t *testing.T) {
	fake := &researchFake{err: model.ErrSubjectKeyMissing}
	srv := researchServer(fake)
	req := httptest.NewRequest(http.MethodPost, "/v1/research", strings.NewReader(`{"question":"why?"}`))
	req.Header.Set("Authorization", "Bearer research")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out["error"] != "key_missing" {
		t.Fatalf("error = %v", out)
	}
}

func TestReportIncludesPlanRelationsWhenPresent(t *testing.T) {
	jobID := uuid.MustParse("12121212-1212-1212-1212-121212121212")
	fake := &researchFake{
		view: research.View{ID: jobID, State: "done", Method: "literature-review"},
		relationRows: []map[string]any{{
			"from": "value", "to": "labour", "predicate": "presupposes",
			"why": "Value is the product of labour.", "status": "confirmed",
			"evidence": []int{1}, "note": "State-it passage.",
		}},
	}
	srv := researchServer(fake)
	req := httptest.NewRequest(http.MethodGet, "/v1/research/"+jobID.String()+"/report", nil)
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("report %d %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Relations []map[string]any `json:"relations"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Relations) != 1 || body.Relations[0]["status"] != "confirmed" || body.Relations[0]["predicate"] != "presupposes" {
		t.Fatalf("relations = %+v, want the disposition the report carried", body.Relations)
	}
}

func TestResearchJobExposesPostHarvestCheckpointCoverage(t *testing.T) {
	jobID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	fake := &researchFake{view: research.View{
		ID: jobID, State: "awaiting_review", Method: "literature-review",
		Plan:       json.RawMessage(`{"version":"v1","method":"literature-review"}`),
		Checkpoint: store.CheckpointPostHarvest,
		Coverage: &research.Coverage{
			Evidence:   1,
			Unanswered: []string{"What later formulation revises it?"},
			SubQuestions: []research.CoverageSubQuestion{{
				ID: "q1", Text: "How is the term introduced?", Evidence: 1, Answered: true,
				Titles: []string{"River Notes"}, Quotes: []string{"rises in spring"}, Notes: []string{"the seasonal claim"},
			}},
		},
	}}
	srv := researchServer(fake)
	req := httptest.NewRequest(http.MethodGet, "/v1/research/"+jobID.String(), nil)
	req.Header.Set("Authorization", "Bearer research")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get %d %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["checkpoint"] != store.CheckpointPostHarvest {
		t.Fatalf("checkpoint = %v, want post_harvest", body["checkpoint"])
	}
	coverage, ok := body["coverage"].(map[string]any)
	if !ok {
		t.Fatalf("coverage missing from job JSON: %s", rec.Body.String())
	}
	if coverage["evidence_count"] != float64(1) {
		t.Fatalf("coverage evidence_count = %v", coverage["evidence_count"])
	}
	subs, ok := coverage["sub_questions"].([]any)
	if !ok || len(subs) != 1 {
		t.Fatalf("coverage sub_questions = %v", coverage["sub_questions"])
	}
	sub := subs[0].(map[string]any)
	if sub["text"] != "How is the term introduced?" {
		t.Fatalf("sub-question text = %v", sub["text"])
	}
}
