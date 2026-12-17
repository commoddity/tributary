package cli

import (
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/config"
)

func loadConfigForTest(t *testing.T) config.Config {
	t.Helper()
	cfg, err := config.Load(writeConfig(t))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestPushTokenSourceAbsentWithoutCredentials(t *testing.T) {
	t.Setenv("TRIBUTARY_AUTH__PUSH_TOKEN", "")
	src, err := pushTokenSource(loadConfigForTest(t))
	if err != nil {
		t.Fatal(err)
	}
	if src != nil {
		t.Fatal("want nil source when no client credentials are configured")
	}
}

func TestPushTokenSourceRefusesHalfConfigured(t *testing.T) {
	cfg := loadConfigForTest(t)
	cfg.IngestClientID = "tributary-ingest"
	t.Setenv("TRIBUTARY_AUTH__PUSH_TOKEN", "")
	if _, err := pushTokenSource(cfg); err == nil || !strings.Contains(err.Error(), "CLIENT_SECRET") {
		t.Fatalf("err = %v", err)
	}
}

func TestPushTokenSourceMintsClientCredentials(t *testing.T) {
	var asked bool
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = true
		_ = r.ParseForm()
		if r.Form.Get("grant_type") != "client_credentials" || r.Form.Get("scope") != "ingest:write" ||
			r.Form.Get("client_id") != "tributary-ingest" {
			t.Errorf("form = %v", r.Form)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "minted", "expires_in": 3600})
	}))
	t.Cleanup(srv.Close)

	cfg := loadConfigForTest(t)
	cfg.IdentityIssuer = srv.URL
	cfg.IdentityAudience = "https://api.example.test"
	cfg.IdentityCAFile = caFileFor(t, srv)
	cfg.IngestClientID = "tributary-ingest"
	cfg.AuthClientSecret = "s"
	t.Setenv("TRIBUTARY_AUTH__PUSH_TOKEN", "")
	src, err := pushTokenSource(cfg)
	if err != nil {
		t.Fatal(err)
	}
	got, err := src.Token(t.Context())
	if err != nil || got != "minted" || !asked {
		t.Fatalf("token=%q asked=%v err=%v", got, asked, err)
	}
}

func caFileFor(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "ca.pem")
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	if err := os.WriteFile(path, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
