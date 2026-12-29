package keys

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// CheckRequest is one provider key to prove against its balance endpoint.
type CheckRequest struct {
	ProviderKind string
	BaseURL      string
	Key          string
	Client       *http.Client
}

const checkTimeout = 10 * time.Second

// CheckKey proves a submitted key against its provider's balance endpoint.
//
// A 401 or 403 means the key is wrong and returns ErrInvalidKey. Any other
// failure returns ErrKeyUnverified with verified false, so an operator can still
// store a key while a provider is down. A provider with no balance endpoint
// returns (false, nil): it cannot be checked, and that is not an error.
func CheckKey(ctx context.Context, req CheckRequest) (bool, error) {
	url, ok := balanceURL(req.ProviderKind, req.BaseURL)
	if !ok {
		return false, nil
	}
	client := req.Client
	if client == nil {
		client = &http.Client{Timeout: checkTimeout}
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrKeyUnverified, err)
	}
	httpReq.Header.Set("Authorization", "Bearer "+req.Key)
	resp, err := client.Do(httpReq)
	if err != nil {
		return false, fmt.Errorf("%w: %v", ErrKeyUnverified, err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))

	switch {
	case resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusForbidden:
		return false, ErrInvalidKey
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return true, nil
	}
	return false, fmt.Errorf("%w: status %d", ErrKeyUnverified, resp.StatusCode)
}

func balanceURL(providerKind, baseURL string) (string, bool) {
	base := strings.TrimSuffix(strings.TrimSpace(baseURL), "/")
	switch strings.ToLower(strings.TrimSpace(providerKind)) {
	case "deepseek":
		return "https://api.deepseek.com/user/balance", true
	case "openai_compatible":
		if base == "" {
			return "", false
		}
		return base + "/credits", true
	}
	return "", false
}
