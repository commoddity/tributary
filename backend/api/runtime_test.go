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

func getRuntimeBody(t *testing.T, debug api.DebugRuntime) map[string]any {
	t.Helper()
	const token = "dev"
	srv := server.New(server.Options{
		Auth:    authtest.DevToken(token),
		Handler: slog.NewJSONHandler(io.Discard, nil),
	})
	runtime := api.RuntimeDeps{Chat: model.ChatDescribe{Mode: "fake", Ready: true}, Debug: debug}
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
	body := getRuntimeBody(t, api.DebugRuntime{})
	chat, _ := body["chat"].(map[string]any)
	if chat["mode"] != "fake" {
		t.Fatalf("mode %v", chat["mode"])
	}
}

func TestGetRuntime_reportsTheDebugSwitch(t *testing.T) {
	tests := []struct {
		name  string
		debug api.DebugRuntime
		want  bool
	}{
		{name: "off", debug: api.DebugRuntime{ResearchExport: false}, want: false},
		{name: "on", debug: api.DebugRuntime{ResearchExport: true}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := getRuntimeBody(t, tt.debug)
			debug, ok := body["debug"].(map[string]any)
			if !ok {
				t.Fatalf("debug block missing: %v", body)
			}
			if got, _ := debug["research_export"].(bool); got != tt.want {
				t.Fatalf("research_export = %v, want %v", debug["research_export"], tt.want)
			}
		})
	}
}
