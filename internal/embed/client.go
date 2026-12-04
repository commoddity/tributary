package embed

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strconv"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/commoddity/tributary/internal/chunk"
	"github.com/commoddity/tributary/internal/logx"
)

const maxResponseBytes = 8 << 20

// Settings configures a Client. APIKey may be empty: no Authorization header is sent.
type Settings struct {
	BaseURL          string
	Model            string
	APIKey           string
	BatchSize        int
	Concurrency      int
	RequestTimeout   time.Duration
	MaxRetries       int
	MaxInputTokens   int
	QueryInstruction string
	// Dimensions is the vector width to request from the endpoint. Zero means
	// Dimensions (1024), the only width the schema stores.
	Dimensions int
	LogHandler slog.Handler
}

// Client is an Embedder over an OpenAI-compatible /embeddings endpoint.
// HTTPClient, Sleep and Rand may be replaced before first use.
type Client struct {
	HTTPClient *http.Client
	Sleep      func(ctx context.Context, d time.Duration) error
	Rand       func() float64

	s        Settings
	endpoint string
	log      *slog.Logger
}

// New validates s and returns a Client.
func New(s Settings) (*Client, error) {
	base, err := ParseBaseURL(s.BaseURL)
	if err != nil || base == "" {
		return nil, errInvalidBaseURL
	}
	if _, err := FormatQuery(s.QueryInstruction, "q"); err != nil {
		return nil, err
	}
	if s.Model == "" || s.BatchSize < 1 || s.Concurrency < 1 || s.RequestTimeout <= 0 || s.MaxRetries < 0 || s.MaxInputTokens < 1 {
		return nil, errors.New("embed: invalid settings")
	}
	if s.Dimensions == 0 {
		s.Dimensions = Dimensions
	}
	if s.Dimensions != Dimensions {
		return nil, errWrongDimensions
	}
	h := s.LogHandler
	if h == nil {
		h = slog.DiscardHandler
	}
	r := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	var mu sync.Mutex
	return &Client{
		HTTPClient: &http.Client{},
		Sleep:      sleep,
		Rand: func() float64 {
			mu.Lock()
			defer mu.Unlock()
			return r.Float64()
		},
		s:        s,
		endpoint: base + "/embeddings",
		log:      logx.WithComponent(h, "embed"),
	}, nil
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// EmbedDocuments embeds texts as given, in batches of at most BatchSize with
// at most Concurrency requests in flight. Results keep input order.
func (c *Client) EmbedDocuments(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return [][]float32{}, nil
	}
	if err := c.guard(texts); err != nil {
		return nil, err
	}
	out := make([][]float32, len(texts))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(c.s.Concurrency)
	for start := 0; start < len(texts) && gctx.Err() == nil; start += c.s.BatchSize {
		end := min(start+c.s.BatchSize, len(texts))
		g.Go(func() error {
			vecs, err := c.embedBatch(gctx, texts[start:end])
			if err != nil {
				return err
			}
			copy(out[start:end], vecs)
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return out, nil
}

// EmbedQuery formats query with the instruction and embeds that one string.
func (c *Client) EmbedQuery(ctx context.Context, query string) ([]float32, error) {
	text, err := FormatQuery(c.s.QueryInstruction, query)
	if err != nil {
		return nil, err
	}
	vecs, err := c.EmbedDocuments(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	return vecs[0], nil
}

// guard rejects the call before any request when an input is over MaxInputTokens.
func (c *Client) guard(texts []string) error {
	for _, text := range texts {
		n, err := chunk.Count(text)
		if err != nil {
			return fmt.Errorf("embed: count tokens: %w", err)
		}
		if n > c.s.MaxInputTokens {
			c.logBatch(len(texts), 0, 0, &batchError{class: "context_length", err: errTooLong})
			return errTooLong
		}
	}
	return nil
}

var errTooLong = errors.New("embed: input exceeds max tokens")

// batchError carries the log class of a failed batch.
type batchError struct {
	class      string
	status     int
	retryAfter time.Duration
	err        error
}

func (e *batchError) Error() string { return e.err.Error() }
func (e *batchError) Unwrap() error { return e.err }

// embedBatch makes up to MaxRetries+1 attempts, retrying 429 and 5xx.
func (c *Client) embedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	start := time.Now()
	for retry := 0; ; retry++ {
		vecs, err := c.attempt(ctx, texts)
		be := (*batchError)(nil)
		if err == nil || retry == c.s.MaxRetries || !errors.As(err, &be) || !retryable(be.status) {
			c.logBatch(len(texts), time.Since(start), retry, err)
			return vecs, err
		}
		delay := be.retryAfter
		if delay <= 0 {
			delay = time.Duration(float64(min(maxBackoff, baseBackoff<<retry)) * (0.8 + 0.4*c.Rand()))
		}
		if err := c.Sleep(ctx, delay); err != nil {
			err = transportError(ctx, err)
			c.logBatch(len(texts), time.Since(start), retry, err)
			return nil, err
		}
	}
}

const (
	baseBackoff   = 200 * time.Millisecond
	maxBackoff    = 5 * time.Second
	maxRetryAfter = 30 * time.Second
)

func retryable(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

// parseRetryAfter reads delay-seconds or an HTTP date, capped at maxRetryAfter.
// A missing, invalid or non-positive value returns 0.
func parseRetryAfter(h string, now time.Time) time.Duration {
	if h == "" {
		return 0
	}
	var d time.Duration
	if s, err := strconv.ParseInt(h, 10, 64); err == nil {
		d = time.Duration(min(s, int64(maxRetryAfter/time.Second))) * time.Second
	} else if t, err := http.ParseTime(h); err == nil {
		d = t.Sub(now)
	}
	return min(d, maxRetryAfter)
}

func (c *Client) logBatch(n int, latency time.Duration, retries int, err error) {
	attrs := []slog.Attr{
		slog.String("operation", "embed_batch"),
		slog.Int("input_count", n),
		slog.Int64("latency_ms", latency.Milliseconds()),
		slog.Int("retry_count", retries),
	}
	if err == nil {
		c.log.LogAttrs(context.Background(), slog.LevelInfo, "embed_batch", append(attrs, slog.String("outcome", "ok"))...)
		return
	}
	attrs = append(attrs, slog.String("outcome", "error"))
	if be := (*batchError)(nil); errors.As(err, &be) {
		attrs = append(attrs, slog.String("error_class", be.class))
		if be.status != 0 {
			attrs = append(attrs, slog.Int("status", be.status))
		}
	}
	c.log.LogAttrs(context.Background(), slog.LevelError, "embed_batch", attrs...)
}

type embeddingRequest struct {
	Model          string   `json:"model"`
	Input          []string `json:"input"`
	EncodingFormat string   `json:"encoding_format"`
	// Dimensions is sent explicitly, because models differ in their native
	// width and an OpenAI-compatible endpoint need not default to the width the
	// schema stores. Asking for it turns truncation into a stated choice: a
	// Matryoshka model truncates cleanly, and a model that cannot produce the
	// width fails here rather than at the next step.
	Dimensions int `json:"dimensions"`
}

type embeddingResponse struct {
	Data []struct {
		Index     *int      `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

// attempt makes one request with its own timeout.
func (c *Client) attempt(ctx context.Context, texts []string) ([][]float32, error) {
	ctx, cancel := context.WithTimeout(ctx, c.s.RequestTimeout)
	defer cancel()
	body, err := json.Marshal(embeddingRequest{
		Model:          c.s.Model,
		Input:          texts,
		EncodingFormat: "float",
		Dimensions:     c.s.Dimensions,
	})
	if err != nil {
		return nil, fmt.Errorf("embed: encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("embed: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.s.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.s.APIKey)
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, transportError(ctx, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return nil, transportError(ctx, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &batchError{
			class: "status", status: resp.StatusCode,
			retryAfter: parseRetryAfter(resp.Header.Get("Retry-After"), time.Now()),
			err:        fmt.Errorf("embed: status %d", resp.StatusCode),
		}
	}
	if len(data) > maxResponseBytes {
		return nil, invalid("response too large")
	}
	return decode(data, len(texts))
}

func transportError(ctx context.Context, err error) error {
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return &batchError{class: "canceled", err: fmt.Errorf("embed: %w", context.Canceled)}
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return &batchError{class: "timeout", err: fmt.Errorf("embed: %w", context.DeadlineExceeded)}
	}
	return &batchError{class: "transport", err: fmt.Errorf("embed: request: %w", err)}
}

func invalid(what string) error {
	return &batchError{class: "invalid_response", err: errors.New("embed: invalid response: " + what)}
}

// decode checks the response shape and returns n normalized vectors in index order.
func decode(data []byte, n int) ([][]float32, error) {
	var resp embeddingResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, invalid("not an embeddings object")
	}
	if len(resp.Data) != n {
		return nil, invalid("wrong number of vectors")
	}
	out := make([][]float32, n)
	for _, item := range resp.Data {
		if item.Index == nil || *item.Index < 0 || *item.Index >= n || out[*item.Index] != nil {
			return nil, invalid("missing, duplicate or out-of-range index")
		}
		if len(item.Embedding) != Dimensions {
			return nil, invalid("wrong dimensions")
		}
		if err := normalize(item.Embedding); err != nil {
			return nil, invalid("zero or non-finite vector")
		}
		out[*item.Index] = item.Embedding
	}
	return out, nil
}
