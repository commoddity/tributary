package api

import (
	"encoding/json"
	"net/http"

	"github.com/commoddity/tributary/backend/config"
)

// AuthConfigHandler serves GET /v1/auth/config.
//
// It is public on purpose: the browser needs the issuer, client id and callback
// URLs before it holds any session, and none of them is a secret. The web app is
// a confidential client, so WebAuthConfig also carries a client secret — the
// fields are named individually here rather than encoding the struct, so that
// secret cannot be served by accident. The router registers this through
// HandlePublic so the route map shows it is deliberately open.
func AuthConfigHandler(cfg config.WebAuthConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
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
	})
}
