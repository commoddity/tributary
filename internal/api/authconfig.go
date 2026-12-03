package api

import (
	"encoding/json"
	"net/http"

	"github.com/commoddity/tributary/internal/config"
)

// RegisterAuthConfig mounts GET /v1/auth/config.
//
// It is public on purpose: the browser needs the issuer, client id and callback
// URLs before it holds any token, and none of them is a secret (an SPA client id
// is public by OpenID Connect design). It is registered through HandlePublic so
// the route map shows it is deliberately open.
func RegisterAuthConfig(srv publicRouter, cfg config.WebAuthConfig) {
	srv.HandlePublic("GET /v1/auth/config", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		// Never cache: an operator can change these between deploys.
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":              cfg.Issuer,
			"client_id":           cfg.ClientID,
			"audience":            cfg.Audience,
			"redirect_uri":        cfg.RedirectURI,
			"logout_redirect_uri": cfg.LogoutRedirectURI,
		})
	}))
}

// publicRouter is the one method the auth config needs.
type publicRouter interface {
	HandlePublic(pattern string, h http.Handler)
}
