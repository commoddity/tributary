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
	"github.com/commoddity/tributary/backend/router"
	"github.com/commoddity/tributary/backend/server"
)

func TestGetRuntime_fakeChat(t *testing.T) {
	token := "dev"
	srv := server.New(server.Options{
		Auth:    authtest.DevToken(token),
		Handler: slog.NewJSONHandler(io.Discard, nil),
	})
	router.MountRuntime(srv, api.RuntimeDeps{Chat: model.ChatDescribe{Mode: "fake", Ready: true}})

	req := httptest.NewRequest(http.MethodGet, "/v1/runtime", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var body struct {
		Chat model.ChatDescribe `json:"chat"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Chat.Mode != "fake" {
		t.Fatalf("mode %q", body.Chat.Mode)
	}
}
