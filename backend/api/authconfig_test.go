package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/api"
	"github.com/commoddity/tributary/backend/config"
)

// The web app is a confidential client, so WebAuthConfig now carries a secret.
func TestAuthConfigNeverServesTheClientSecret(t *testing.T) {
	t.Parallel()
	cfg := config.WebAuthConfig{
		Issuer:            "https://auth.example.test/",
		ClientID:          "tributary-web",
		ClientSecret:      "super-secret-value",
		Audience:          "https://api.example.test",
		RedirectURI:       "https://app.example.test/v1/auth/callback",
		LogoutRedirectURI: "https://app.example.test/",
	}

	rec := httptest.NewRecorder()
	api.AuthConfigHandler(cfg).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/auth/config", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if strings.Contains(body, cfg.ClientSecret) {
		t.Fatalf("the public config served the client secret: %s", body)
	}
	if strings.Contains(strings.ToLower(body), "secret") {
		t.Fatalf("the public config carries a secret field: %s", body)
	}
	for _, want := range []string{"tributary-web", "https://app.example.test/v1/auth/callback"} {
		if !strings.Contains(body, want) {
			t.Fatalf("config is missing %q: %s", want, body)
		}
	}
}
