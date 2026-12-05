package api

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

	"github.com/commoddity/tributary/internal/auth"
	"github.com/commoddity/tributary/internal/research"
	"github.com/commoddity/tributary/internal/server"
	"github.com/commoddity/tributary/internal/store"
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

	req = httptest.NewRequest(http.MethodPost, "/v1/research", strings.NewReader(`{"question":"How did the term change?","filters":{"topics":[""]}}`))
	req.Header.Set("Authorization", "Bearer research")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("blank topic %d %s", rec.Code, rec.Body.String())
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

func researchServer(fake *researchFake) *server.Server {
	srv := server.New(server.Options{
		Auth:    researchTokens{},
		Handler: slog.NewJSONHandler(io.Discard, nil),
	})
	RegisterResearch(srv, fake, nil)
	return srv
}

type researchTokens struct{}

func (researchTokens) Authenticate(_ context.Context, token string) (auth.Identity, error) {
	switch token {
	case "research":
		return auth.Identity{Subject: "owner", Permissions: []auth.Permission{auth.ResearchRun}}, nil
	case "other":
		return auth.Identity{Subject: "someone-else", Permissions: []auth.Permission{auth.ResearchRun}}, nil
	default:
		return auth.Identity{}, auth.ErrInvalidToken
	}
}

type researchFake struct {
	view research.View
	err  error
}

func (f *researchFake) Start(context.Context, string, string, string) (research.View, error) {
	return f.view, f.err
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
