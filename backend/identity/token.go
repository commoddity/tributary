package identity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// ClientCredentialsSettings configure a token source that minting tokens using
// the OAuth 2.0 client credentials grant. The CLI uses it for ingest:write.
type ClientCredentialsSettings struct {
	Issuer       string
	Audience     string
	ClientID     string
	ClientSecret string
	Scope        string
	Client       *http.Client
	Now          func() time.Time
}

// ClientCredentials caches a client-credentials access token and refreshes it
// before expiry, so a long-running import or sync never needs a pasted token.
type ClientCredentials struct {
	issuer   string
	audience string
	clientID string
	secret   string
	scope    string
	client   *http.Client
	now      func() time.Time

	mu     sync.Mutex
	token  string
	expiry time.Time
}

// NewClientCredentials validates settings and returns a token source.
func NewClientCredentials(s ClientCredentialsSettings) (*ClientCredentials, error) {
	if s.Issuer == "" {
		return nil, errors.New("identity: client credentials issuer is required")
	}
	if s.Audience == "" {
		return nil, errors.New("identity: client credentials audience is required")
	}
	if s.ClientID == "" {
		return nil, errors.New("identity: client credentials client id is required")
	}
	if s.ClientSecret == "" {
		return nil, errors.New("identity: client credentials client secret is required")
	}
	if s.Client == nil {
		s.Client = &http.Client{Timeout: fetchTimeout}
	}
	if s.Now == nil {
		s.Now = time.Now
	}
	return &ClientCredentials{
		issuer: s.Issuer, audience: s.Audience, clientID: s.ClientID, secret: s.ClientSecret,
		scope: s.Scope, client: s.Client, now: s.Now,
	}, nil
}

// Token returns a usable access token, minting or refreshing it as needed.
func (c *ClientCredentials) Token(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token != "" && c.now().Add(tokenMargin).Before(c.expiry) {
		return c.token, nil
	}
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", c.clientID)
	form.Set("client_secret", c.secret)
	form.Set("audience", c.audience)
	if c.scope != "" {
		form.Set("scope", c.scope)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimSuffix(c.issuer, "/")+"/oauth/token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("identity: client credentials token: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("identity: client credentials token: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("identity: client credentials token: status %d", res.StatusCode)
	}
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("identity: client credentials token: %w", err)
	}
	if out.AccessToken == "" {
		return "", errors.New("identity: client credentials token: empty token")
	}
	c.token = out.AccessToken
	c.expiry = c.now().Add(time.Duration(out.ExpiresIn) * time.Second)
	return c.token, nil
}
