package api

import (
	"encoding/json"
	"net/http"

	"github.com/commoddity/tributary/backend/config"
)

// AuthConfigHandler serves GET /v1/auth/config.
func AuthConfigHandler(cfg config.WebAuthConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":              cfg.Issuer,
			"client_id":           cfg.ClientID,
			"audience":            cfg.Audience,
			"redirect_uri":        cfg.RedirectURI,
			"logout_redirect_uri": cfg.LogoutRedirectURI,
		})
	})
}
