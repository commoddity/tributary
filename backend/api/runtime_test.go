package api_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/server"
)

func getRuntimeBody(t *testing.T) map[string]any {
	t.Helper()
	const token = "dev"
	srv := server.New(server.Options{
		Auth:    authtest.DevToken(token),
		Handler: slog.NewJSONHandler(io.Discard, nil),
	})
	runtime := api.RuntimeDeps{Chat: model.ChatDescribe{Mode: "fake", Ready: true}}
	server.Mount(srv, server.Deps{Runtime: &runtime})

	req := httptest.NewRequest(http.MethodGet, "/v1/runtime", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var body map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestGetRuntime_fakeChat(t *testing.T) {
	body := getRuntimeBody(t)
	chat, _ := body["chat"].(map[string]any)
	if chat["mode"] != "fake" {
		t.Fatalf("mode %v", chat["mode"])
	}
}

func TestGetRuntime_omitsTheDebugSwitch(t *testing.T) {
	body := getRuntimeBody(t)
	if _, ok := body["debug"]; ok {
		t.Fatalf("runtime still reports a debug switch: %v", body)
	}
}

func TestGetRuntime_reportsTheBuildVersion(t *testing.T) {
	body := getRuntimeBody(t)
	if body["version"] != "dev" {
		t.Fatalf("version %v, want dev", body["version"])
	}
}
