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
	"strings"
	"time"

	"github.com/commoddity/tributary/internal/chunk"
	"github.com/commoddity/tributary/internal/logx"
)

// DeepInfra serving is not one OpenAI-compatible surface.
//
// Its chat and embedding routes speak the OpenAI API, so those clients are a
// base URL and a model id. Rerank is the exception: it is served from the native
// inference route, one path per model, with its own request and response shape.
// That is why this is a separate client rather than a second base URL.
//
//	POST {base}/inference/{model}
//	{"queries": ["..."], "documents": ["...", "..."]}
//	{"scores": [0.94, 0.01], "input_tokens": 348}
//
// The scores are positional: element i is document i's score. There is no index
// field to map, so a short or long list is a malformed response rather than
// something to reconcile.

// deepInfraRequest is the native inference body. A single query is broadcast
// across every document, which is the shape this caller always sends.
type deepInfraRequest struct {
	Queries     []string `json:"queries"`
	Documents   []string `json:"documents"`
	Instruction string   `json:"instruction,omitempty"`
}

type deepInfraResponse struct {
	Scores      []float64 `json:"scores"`
	InputTokens *int      `json:"input_tokens"`
}

// DeepInfraSettings configures a DeepInfra rerank client.
type DeepInfraSettings struct {
	// BaseURL is the API root, e.g. https://api.deepinfra.com/v1. The client
	// appends /inference/{model}.
	BaseURL        string
	Model          string
	APIKey         string
	Timeout        time.Duration
	MaxDocTokens   int
	MaxQueryTokens int
	// Instruction steers the ranking task. Qwen3 rerankers honour it and other
	// models ignore it, so it stays optional.
	Instruction string
	LogHandler  slog.Handler
}

// DeepInfraClient calls the native inference route once per Rerank.
type DeepInfraClient struct {
	HTTPClient *http.Client

	endpoint    string
	apiKey      string
	timeout     time.Duration
	maxDoc      int
	maxQuery    int
	instruction string
	log         *slog.Logger
}

// NewDeepInfra validates settings and returns a client. The error never carries
// the key or the URL.
func NewDeepInfra(s DeepInfraSettings) (*DeepInfraClient, error) {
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
	// A model id is a path segment on this route, so it must not be able to
	// change the endpoint it lands on.
	if strings.ContainsAny(s.Model, "/?#") && !strings.Contains(s.Model, "/") {
		return nil, errors.New("rerank: invalid model")
	}
	h := s.LogHandler
	if h == nil {
		h = slog.DiscardHandler
	}
	return &DeepInfraClient{
		HTTPClient:  &http.Client{},
		endpoint:    base + "/inference/" + s.Model,
		apiKey:      s.APIKey,
		timeout:     s.Timeout,
		maxDoc:      s.MaxDocTokens,
		maxQuery:    s.MaxQueryTokens,
		instruction: s.Instruction,
		log:         logx.WithComponent(h, "rerank"),
	}, nil
}

// Rerank scores candidates in input order. It does not dial when candidates is
// empty.
func (c *DeepInfraClient) Rerank(ctx context.Context, query string, candidates []Candidate) ([]Scored, error) {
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
	payload, err := json.Marshal(deepInfraRequest{
		Queries: []string{q}, Documents: docs, Instruction: c.instruction,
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
		class, msg := "transport", "rerank: transport"
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(ctx.Err(), context.Canceled) {
			class, msg = "timeout", "rerank: timeout"
		}
		return nil, c.fail(start, len(candidates), &rerankError{class: class, err: errors.New(msg)})
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		class, msg := "transport", "rerank: transport"
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(ctx.Err(), context.Canceled) {
			class, msg = "timeout", "rerank: timeout"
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
	scored, tokens, callErr := decodeDeepInfra(body, candidates)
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

func (c *DeepInfraClient) fail(start time.Time, docs int, callErr *rerankError) error {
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

// decodeDeepInfra maps positional scores onto the candidates.
//
// A length mismatch is malformed, not something to pad or truncate: guessing
// which document a score belongs to would rank the wrong passage first.
func decodeDeepInfra(body []byte, candidates []Candidate) ([]Scored, int, *rerankError) {
	var resp deepInfraResponse
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Scores) != len(candidates) {
		return nil, 0, &rerankError{class: "malformed", err: errors.New("rerank: malformed")}
	}
	out := make([]Scored, len(candidates))
	for i, score := range resp.Scores {
		out[i] = Scored{ChunkID: candidates[i].ChunkID, Score: score}
	}
	tokens := 0
	if resp.InputTokens != nil {
		tokens = *resp.InputTokens
	}
	return out, tokens, nil
}
