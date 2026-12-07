// An adapter for an operator's existing search service.
//
// It exists so a report can answer "is Tributary better than the search we already
// run?" without the repository knowing what that service is. Two rules shape it:
// the endpoint and its credentials are private material that never reaches a report
// or a log line, and a failure is reported as that question's failure rather than
// scored as an empty result — an unreachable endpoint and a search that found
// nothing are different findings.
package evals

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ExternalSearchRequest is what the adapter POSTs to the endpoint.
//
// A single field, because a search service's own query syntax is not this
// repository's business: the operator's adapter decides how to interpret it.
type ExternalSearchRequest struct {
	Query string `json:"query"`
	Limit int    `json:"limit,omitempty"`
}

// ExternalSearchItem is one result the endpoint returns.
//
// The order of the items is the ranking. A score field is accepted and ignored: the
// metrics read rank, and trusting a vendor's score scale would make two adapters
// incomparable.
type ExternalSearchItem struct {
	Provider   string  `json:"provider"`
	ExternalID string  `json:"external_id"`
	Score      float64 `json:"score,omitempty"`
}

// ExternalSearchResponse is the endpoint's reply.
type ExternalSearchResponse struct {
	Items []ExternalSearchItem `json:"items"`
}

// ExternalSearchSettings configures one endpoint.
type ExternalSearchSettings struct {
	// URL is the endpoint to POST to. Never recorded in a report.
	URL string
	// APIKey, when set, is sent as a bearer token. Never recorded.
	APIKey string
	// Timeout bounds one query. A hung endpoint must fail the question rather than
	// stall the run.
	Timeout time.Duration
	// Limit is how many results to ask for. Zero lets the endpoint decide.
	Limit int
	// Client is injectable so a test can control transport; nil uses a client with
	// the configured timeout.
	Client *http.Client
}

// ExternalSearch queries an operator-configured search endpoint.
type ExternalSearch struct {
	settings ExternalSearchSettings
	client   *http.Client
}

// NewExternalSearch returns an adapter over one endpoint.
func NewExternalSearch(s ExternalSearchSettings) *ExternalSearch {
	client := s.Client
	if client == nil {
		timeout := s.Timeout
		if timeout <= 0 {
			timeout = 10 * time.Second
		}
		client = &http.Client{Timeout: timeout}
	}
	return &ExternalSearch{settings: s, client: client}
}

// Search runs one query and returns the results in the endpoint's order.
func (e *ExternalSearch) Search(ctx context.Context, query string) ([]ExternalSearchItem, error) {
	if e.settings.URL == "" {
		return nil, fmt.Errorf("evals: external search has no endpoint configured")
	}
	body, err := json.Marshal(ExternalSearchRequest{Query: query, Limit: e.settings.Limit})
	if err != nil {
		return nil, fmt.Errorf("evals: encode external search request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.settings.URL, bytes.NewReader(body))
	if err != nil {
		// The error from NewRequest can carry the URL, which is private. Report the
		// shape of the problem without the address.
		return nil, fmt.Errorf("evals: external search endpoint is not a usable URL")
	}
	req.Header.Set("Content-Type", "application/json")
	if e.settings.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+e.settings.APIKey)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		// Name the failure class, never the address: a URL with a query string can
		// carry a key, and this error reaches a report.
		return nil, fmt.Errorf("evals: external search unreachable: %s", transportErrorClass(err))
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("evals: external search returned %d", resp.StatusCode)
	}
	var out ExternalSearchResponse
	dec := json.NewDecoder(io.LimitReader(resp.Body, 8<<20))
	if err := dec.Decode(&out); err != nil {
		return nil, fmt.Errorf("evals: parse external search response: %w", err)
	}
	for i, item := range out.Items {
		if item.ExternalID == "" || item.Provider == "" {
			return nil, fmt.Errorf("evals: external search item %d has no provider or external_id", i)
		}
	}
	return out.Items, nil
}

// Describe states what the adapter is, for a report's configuration block.
//
// It names the host and nothing else: the path and query can carry a tenant or a
// key, and the host is enough for a reader to identify which service was used.
func (e *ExternalSearch) Describe() string {
	if e.settings.URL == "" {
		return "external search (unconfigured)"
	}
	u, err := url.Parse(e.settings.URL)
	if err != nil || u.Host == "" {
		return "external search"
	}
	return "external search at " + u.Host
}

// transportErrorClass reduces a transport error to something safe to print.
//
// net/http errors embed the URL, so the raw message is not safe: it is the value
// that would leak a tenant or a key into a report.
func transportErrorClass(err error) string {
	if err == nil {
		return ""
	}
	// The class that matters is whether it was a timeout, a refusal, or something
	// else, and none of those need the address.
	if timeout, ok := err.(interface{ Timeout() bool }); ok && timeout.Timeout() {
		return "timeout"
	}
	msg := strings.ToLower(err.Error())
	for _, class := range []string{"connection refused", "no such host", "context canceled", "context deadline exceeded"} {
		if strings.Contains(msg, class) {
			return class
		}
	}
	return "transport error"
}
