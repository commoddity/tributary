package admin_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/admin"
	"github.com/commoddity/tributary/backend/auth"
	"github.com/commoddity/tributary/backend/auth/authtest"
	"github.com/commoddity/tributary/backend/server"
)

type fakeChatChain struct {
	provider string
	model    string
	fallback string
	choices  []string
	setCalls int
	setErr   error
}

func (f *fakeChatChain) ChatHead() (string, string) { return f.provider, f.model }

func (f *fakeChatChain) ChatModels() []string {
	if f.fallback == "" {
		return []string{f.model}
	}
	return []string{f.model, f.fallback}
}

func (f *fakeChatChain) PricedChatModels() []string { return f.choices }

func (f *fakeChatChain) SetChatModel(name string) error {
	f.setCalls++
	f.model = name
	return f.setErr
}

func TestGetSettingsIncludesChatChain(t *testing.T) {
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("admin", auth.AdminManage),
	})
	read := admin.Deps{
		Usage: &fakeUsage{daily: 5, cap: 10},
		Chat: &fakeChatChain{
			provider: "openuncensored", model: "glm-5.3-flash-uncensored",
			fallback: "deepseek-v4.1-flash-uncensored",
			choices:  []string{"glm-5.3-flash-uncensored", "deepseek-v4.1-flash-uncensored"},
		},
		Log: slog.New(slog.DiscardHandler),
	}
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Read: &read}})

	req := httptest.NewRequest(http.MethodGet, "/v1/admin/settings", nil)
	req.Header.Set("Authorization", "Bearer admin")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var body admin.UsageSettings
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.ChatModel != "glm-5.3-flash-uncensored" || body.ChatFallback != "deepseek-v4.1-flash-uncensored" {
		t.Fatalf("chat fields = %+v", body)
	}
	if len(body.ChatChoices) != 2 {
		t.Fatalf("chat_choices = %v", body.ChatChoices)
	}
}

func TestSaveSettingsChangesChatModel(t *testing.T) {
	chat := &fakeChatChain{provider: "openuncensored", model: "glm-5.3-flash-uncensored"}
	st := &fakeSettings{}
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("admin-token", auth.AdminManage),
	})
	write := admin.WriteDeps{
		Writer: &fakeWriter{}, Overrides: &fakeOverrides{}, Settings: st,
		Chat: chat, Log: slog.New(slog.DiscardHandler),
	}
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Write: &write}})

	rec := do(t, srv, http.MethodPut, "/v1/admin/settings",
		`{"chat_model":"deepseek-v4.1-flash-1214-uncensored"}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	if chat.setCalls != 1 || chat.model != "deepseek-v4.1-flash-1214-uncensored" {
		t.Fatalf("chat = %+v", chat)
	}
}

func TestSaveSettingsAcceptsReadOnlyChatFields(t *testing.T) {
	chat := &fakeChatChain{provider: "openuncensored", model: "glm-5.3-flash-uncensored"}
	st := &fakeSettings{}
	write := admin.WriteDeps{
		Writer: &fakeWriter{}, Overrides: &fakeOverrides{}, Settings: st,
		Chat: chat, Log: slog.New(slog.DiscardHandler),
	}
	srv := server.New(server.Options{
		Handler: slog.DiscardHandler, Auth: authtest.Token("admin-token", auth.AdminManage),
	})
	server.Mount(srv, server.Deps{Admin: &server.AdminDeps{Write: &write}})
	body := `{"monthly_cap_usd":30,"chat_provider":"openuncensored","chat_fallback":"x","chat_choices":["a"]}`
	rec := do(t, srv, http.MethodPut, "/v1/admin/settings", body)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
}

func TestSaveSettingsRejectsUnknownKeys(t *testing.T) {
	srv := writeServer(t, &fakeWriter{}, &fakeOverrides{}, &fakeSettings{})
	rec := do(t, srv, http.MethodPut, "/v1/admin/settings", `{"chat_provider_extra":"x"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "invalid_body") {
		t.Fatalf("body %s", rec.Body.String())
	}
}
