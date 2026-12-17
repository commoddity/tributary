package cli

import (
	"fmt"

	"github.com/commoddity/tributary/backend/config"
	"github.com/commoddity/tributary/backend/corpus"
	"github.com/commoddity/tributary/backend/identity"
)

func pushTokenSource(cfg config.Config) (corpus.TokenSource, error) {
	if cfg.PushToken != "" {
		return nil, nil
	}
	if cfg.AuthClientSecret == "" && cfg.IngestClientID == "" {
		return nil, nil
	}
	if cfg.AuthClientSecret == "" {
		return nil, fmt.Errorf("TRIBUTARY_AUTH__CLIENT_SECRET is required with identity.ingest_client_id")
	}
	if cfg.IngestClientID == "" {
		return nil, fmt.Errorf("identity.ingest_client_id is required with TRIBUTARY_AUTH__CLIENT_SECRET")
	}
	if cfg.IdentityIssuer == "" || cfg.IdentityAudience == "" {
		return nil, fmt.Errorf("identity.issuer and identity.audience are required to mint an ingest token")
	}
	client, err := identity.NewHTTPClient(cfg.IdentityCAFile)
	if err != nil {
		return nil, fmt.Errorf("identity.ca_file: %w", err)
	}
	c, err := identity.NewClientCredentials(identity.ClientCredentialsSettings{
		Issuer: cfg.IdentityIssuer, Audience: cfg.IdentityAudience,
		ClientID: cfg.IngestClientID, ClientSecret: cfg.AuthClientSecret,
		Scope: "ingest:write", Client: client,
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}
