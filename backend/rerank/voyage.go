package rerank

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/logx"
)

var _ Reranker = (*Client)(nil)

const maxResponseBytes = 1 << 20

// Settings configures a Voyage rerank client.
type Settings struct {
	BaseURL        string
	Model          string
	APIKey         string
	Timeout        time.Duration
	MaxDocTokens   int
	MaxQueryTokens int
	LogHandler     slog.Handler
}

// Client calls POST {base}/rerank once per Rerank.
type Client struct {
	HTTPClient *http.Client

	endpoint string
	model    string
	apiKey   string
	timeout  time.Duration
	maxDoc   int
	maxQuery int
	log      *slog.Logger
}

type rerankError struct {
	class  string
	status int
	err    error
}

func (e *rerankError) Error() string { return e.err.Error() }

func (e *rerankError) Unwrap() error { return e.err }

type voyageRequest struct {
	Query           string   `json:"query"`
	Documents       []string `json:"documents"`
	Model           string   `json:"model"`
	Truncation      bool     `json:"truncation"`
	ReturnDocuments bool     `json:"return_documents"`
}

type voyageResponse struct {
	Data []struct {
		Index          *int    `json:"index"`
		RelevanceScore float64 `json:"relevance_score"`
	} `json:"data"`
	Usage *struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

// New validates settings and returns a client. The error does not include the key or the URL.
func New(s Settings) (*Client, error) {
	if s.APIKey == "" {
		return nil, errors.New("rerank: missing api key")
	}
	base, err := ParseBaseURL(s.BaseURL)
	if err != nil {
		return nil, errInvalidBaseURL
	}
	if s.Model == "" || s.Timeout <= 0 || s.Timeout > MaxTimeout ||
		s.MaxDocTokens < MinDocTokens || s.MaxDocTokens > MaxDocTokens ||
		s.MaxQueryTokens < MinQueryTokens || s.MaxQueryTokens > MaxQueryTokens {
		return nil, errors.New("rerank: invalid settings")
	}
	h := s.LogHandler
	if h == nil {
		h = slog.DiscardHandler
	}
	return &Client{
		HTTPClient: &http.Client{},
		endpoint:   base + "/rerank",
		model:      s.Model,
		apiKey:     s.APIKey,
		timeout:    s.Timeout,
		maxDoc:     s.MaxDocTokens,
		maxQuery:   s.MaxQueryTokens,
		log:        logx.WithComponent(h, "rerank"),
	}, nil
}

// Rerank scores candidates in input order. It does not dial when candidates is empty.
func (c *Client) Rerank(ctx context.Context, query string, candidates []Candidate) ([]Scored, error) {
	start := time.Now()
	if len(candidates) == 0 {
		return nil, nil
	}
	seen := make(map[int64]struct{}, len(candidates))
	for _, cand := range candidates {
		if _, ok := seen[cand.ChunkID]; ok {
			return nil, c.fail(start, len(candidates), &rerankError{class: "index", err: errors.New("rerank: index")})
		}
		seen[cand.ChunkID] = struct{}{}
	}
	q, err := chunk.Prefix(query, c.maxQuery)
	if err != nil {
		return nil, c.fail(start, len(candidates), &rerankError{class: "malformed", err: errors.New("rerank: malformed")})
	}
	docs := make([]string, len(candidates))
	for i, cand := range candidates {
		docs[i], err = chunk.Prefix(cand.Text, c.maxDoc)
		if err != nil {
			return nil, c.fail(start, len(candidates), &rerankError{class: "malformed", err: errors.New("rerank: malformed")})
		}
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	if ctx.Err() != nil {
		return nil, c.fail(start, len(candidates), &rerankError{class: "timeout", err: errors.New("rerank: timeout")})
	}
	payload, err := json.Marshal(voyageRequest{
		Query: q, Documents: docs, Model: c.model, Truncation: true, ReturnDocuments: false,
	})
	if err != nil {
		return nil, c.fail(start, len(candidates), &rerankError{class: "malformed", err: errors.New("rerank: malformed")})
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, c.fail(start, len(candidates), &rerankError{class: "transport", err: errors.New("rerank: transport")})
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		class := "transport"
		msg := "rerank: transport"
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(ctx.Err(), context.Canceled) {
			class = "timeout"
			msg = "rerank: timeout"
		}
		return nil, c.fail(start, len(candidates), &rerankError{class: class, err: errors.New(msg)})
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		class := "transport"
		msg := "rerank: transport"
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(ctx.Err(), context.Canceled) {
			class = "timeout"
			msg = "rerank: timeout"
		}
		return nil, c.fail(start, len(candidates), &rerankError{class: class, err: errors.New(msg)})
	}
	if resp.StatusCode != http.StatusOK {
		return nil, c.fail(start, len(candidates), &rerankError{
			class: "status", status: resp.StatusCode, err: fmt.Errorf("rerank: status %d", resp.StatusCode),
		})
	}
	if len(body) > maxResponseBytes {
		return nil, c.fail(start, len(candidates), &rerankError{class: "malformed", err: errors.New("rerank: malformed")})
	}
	scored, tokens, callErr := decodeVoyage(body, candidates)
	if callErr != nil {
		return nil, c.fail(start, len(candidates), callErr)
	}
	c.log.Info("rerank",
		"operation", "rerank",
		"outcome", "ok",
		"documents", len(candidates),
		"latency_ms", time.Since(start).Milliseconds(),
		"total_tokens", tokens,
	)
	return scored, nil
}

func (c *Client) fail(start time.Time, docs int, callErr *rerankError) error {
	c.log.Info("rerank",
		"operation", "rerank",
		"outcome", "failure",
		"documents", docs,
		"latency_ms", time.Since(start).Milliseconds(),
		"error_class", callErr.class,
		"status", callErr.status,
	)
	return callErr
}

func decodeVoyage(body []byte, candidates []Candidate) ([]Scored, int, *rerankError) {
	var resp voyageResponse
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Data) != len(candidates) {
		return nil, 0, &rerankError{class: "malformed", err: errors.New("rerank: malformed")}
	}
	out := make([]Scored, len(candidates))
	seen := make([]bool, len(candidates))
	for _, item := range resp.Data {
		if item.Index == nil || *item.Index < 0 || *item.Index >= len(candidates) || seen[*item.Index] {
			return nil, 0, &rerankError{class: "index", err: errors.New("rerank: index")}
		}
		seen[*item.Index] = true
		out[*item.Index] = Scored{ChunkID: candidates[*item.Index].ChunkID, Score: item.RelevanceScore}
	}
	tokens := 0
	if resp.Usage != nil {
		tokens = resp.Usage.TotalTokens
	}
	return out, tokens, nil
}
