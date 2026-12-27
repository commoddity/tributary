package api_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/policy"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/server"
)

type fakeDebug struct {
	owner string
	conv  uuid.UUID
	b     research.Bundle
}

func (f fakeDebug) DebugBundle(_ context.Context, owner string, id uuid.UUID) (research.Bundle, error) {
	if owner != f.owner || id != f.conv {
		return research.Bundle{}, research.ErrNotFound
	}
	return f.b, nil
}

func debugServer(t *testing.T, deps api.ClarifyDeps) *server.Server {
	t.Helper()
	return debugServerAuth(t, deps, authtest.DevToken("dev-token"))
}

func debugServerAuth(t *testing.T, deps api.ClarifyDeps, authenticator auth.Authenticator) *server.Server {
	t.Helper()
	deps.Store = newMemChatStore()
	deps.Policy = policy.Settings{FullText: policy.All, QuoteWords: 60}
	deps.Prompts = prompts.Loader{}
	srv := server.New(server.Options{Auth: authenticator, Handler: slog.NewJSONHandler(io.Discard, nil)})
	server.Mount(srv, server.Deps{Chat: &deps})
	return srv
}

func getDebug(t *testing.T, srv *server.Server, id uuid.UUID) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v1/conversations/"+id.String()+"/debug.json", nil)
	req.Header.Set("Authorization", "Bearer dev-token")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func TestDebugExport_refusesAReaderWithoutAdmin(t *testing.T) {
	id := uuid.New()
	debug := fakeDebug{owner: "dev", conv: id, b: research.Bundle{}}
	srv := debugServerAuth(t, api.ClarifyDeps{Debug: debug}, authtest.Token("dev-token", auth.ChatUse))

	rec := getDebug(t, srv, id)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("code=%d body=%s: a reader without admin:manage must not download the bundle", rec.Code, rec.Body.String())
	}
}

func TestDebugExport_refusesAnotherOwnersConversation(t *testing.T) {
	id := uuid.New()
	debug := fakeDebug{owner: "someone-else", conv: id, b: research.Bundle{}}
	srv := debugServer(t, api.ClarifyDeps{Debug: debug})

	rec := getDebug(t, srv, id)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestDebugExport_servesTheWholeBundle(t *testing.T) {
	id := uuid.New()
	bundle := research.Bundle{
		Meta: research.BundleMeta{Version: "dev", Conversation: id.String(), Owner: "dev"},
		Conversation: research.BundleConversation{
			ID:       id.String(),
			Messages: []research.BundleMessage{{ID: uuid.NewString(), Role: "user", Content: "a question"}},
		},
		Jobs: []research.BundleJob{{
			Question: "a question", State: "done",
			Evidence: []research.BundleEvidence{},
			Reports:  []research.BundleReport{},
			Events:   []research.BundleEvent{},
			Trace:    []research.BundleTrace{},
		}},
		Prompts: []research.BundlePrompt{{File: "research_plan.prompt", Version: "v13", Text: "plan"}},
	}
	srv := debugServer(t, api.ClarifyDeps{
		Debug: fakeDebug{owner: "dev", conv: id, b: bundle},
	})

	rec := getDebug(t, srv, id)
	if rec.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Disposition"); got != `attachment; filename="debug-`+id.String()+`.json"` {
		t.Fatalf("Content-Disposition = %q", got)
	}
	var body struct {
		Meta struct {
			Version string `json:"version"`
		} `json:"meta"`
		Jobs    []map[string]any `json:"jobs"`
		Prompts []map[string]any `json:"prompts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Meta.Version != "dev" || len(body.Jobs) != 1 || len(body.Prompts) != 1 {
		t.Fatalf("bundle is incomplete: %+v", body)
	}
}

func TestDebugExport_reportsAMissingResearchService(t *testing.T) {
	id := uuid.New()
	srv := debugServer(t, api.ClarifyDeps{})

	rec := getDebug(t, srv, id)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body.String())
	}
}
