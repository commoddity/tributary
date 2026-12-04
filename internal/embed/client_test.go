package embed

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/commoddity/tributary/internal/logx"
)

const testKey = "canary-api-key"

type wireRequest struct {
	Model          string   `json:"model"`
	Input          []string `json:"input"`
	EncodingFormat string   `json:"encoding_format"`
}

type wireItem struct {
	Index     *int      `json:"index,omitempty"`
	Embedding []float32 `json:"embedding"`
}

// scaled returns the fake hash vector for text times 3, so the client must normalize it.
func scaled(text string) []float32 {
	v := hashVector(text)
	for i := range v {
		v[i] *= 3
	}
	return v
}

func idx(i int) *int { return &i }

func slogJSON(w io.Writer) slog.Handler { return logx.NewHandler(w, slog.LevelDebug) }

// okItems answers every input with its scaled vector, in order.
func okItems(inputs []string) []wireItem {
	items := make([]wireItem, len(inputs))
	for i, in := range inputs {
		items[i] = wireItem{Index: idx(i), Embedding: scaled(in)}
	}
	return items
}

type recorder struct {
	mu       sync.Mutex
	paths    []string
	auth     []string
	bodies   []map[string]any
	requests []wireRequest
}

func (r *recorder) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.requests)
}

// newServer answers each POST with respond(inputs) as the data array.
func newServer(t *testing.T, respond func(inputs []string) any) (*httptest.Server, *recorder) {
	t.Helper()
	rec := &recorder{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var raw map[string]any
		var req wireRequest
		body := new(bytes.Buffer)
		_, _ = body.ReadFrom(r.Body)
		_ = json.Unmarshal(body.Bytes(), &raw)
		_ = json.Unmarshal(body.Bytes(), &req)
		rec.mu.Lock()
		rec.paths = append(rec.paths, r.Method+" "+r.URL.Path)
		rec.auth = append(rec.auth, r.Header.Get("Authorization"))
		rec.bodies = append(rec.bodies, raw)
		rec.requests = append(rec.requests, req)
		rec.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": respond(req.Input)})
	}))
	t.Cleanup(srv.Close)
	return srv, rec
}

func newTestClient(t *testing.T, baseURL string, mod func(*Settings)) (*Client, *bytes.Buffer) {
	t.Helper()
	logs := new(bytes.Buffer)
	s := Settings{
		BaseURL: baseURL, Model: "test-model", BatchSize: 32, Concurrency: 4,
		RequestTimeout: 5 * time.Second, MaxRetries: 3, MaxInputTokens: 3072,
		QueryInstruction: "Find it", LogHandler: slogJSON(logs),
	}
	if mod != nil {
		mod(&s)
	}
	c, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	return c, logs
}

func TestClientPathJoin(t *testing.T) {
	for _, prefix := range []string{"/v1", "/v1/openai", "/v1/"} {
		t.Run(prefix, func(t *testing.T) {
			srv, rec := newServer(t, func(in []string) any { return okItems(in) })
			c, _ := newTestClient(t, srv.URL+prefix, nil)
			if _, err := c.EmbedDocuments(t.Context(), []string{"a"}); err != nil {
				t.Fatal(err)
			}
			want := "POST " + strings.TrimSuffix(prefix, "/") + "/embeddings"
			if !slices.Equal(rec.paths, []string{want}) {
				t.Fatalf("paths = %v, want %q", rec.paths, want)
			}
		})
	}
}

func TestClientRequestBody(t *testing.T) {
	srv, rec := newServer(t, func(in []string) any { return okItems(in) })
	c, _ := newTestClient(t, srv.URL+"/v1", nil)
	if _, err := c.EmbedDocuments(t.Context(), []string{"only one"}); err != nil {
		t.Fatal(err)
	}
	body := rec.bodies[0]
	if body["model"] != "test-model" || body["encoding_format"] != "float" {
		t.Fatalf("body = %v", body)
	}
	if in, ok := body["input"].([]any); !ok || len(in) != 1 || in[0] != "only one" {
		t.Fatalf("input = %#v, want a one-element array", body["input"])
	}
	// The width is sent explicitly so truncation is a stated choice rather than
	// whatever the endpoint defaults to. A Matryoshka model truncates cleanly;
	// a model that cannot produce this width fails here, not later.
	if got, ok := body["dimensions"].(float64); !ok || int(got) != Dimensions {
		t.Fatalf("dimensions = %#v, want %d", body["dimensions"], Dimensions)
	}
}

func TestClientAuthorization(t *testing.T) {
	tests := []struct {
		name, key, want string
	}{
		{name: "empty key sends no header", key: "", want: ""},
		{name: "key sends bearer", key: testKey, want: "Bearer " + testKey},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, rec := newServer(t, func(in []string) any { return okItems(in) })
			c, _ := newTestClient(t, srv.URL+"/v1", func(s *Settings) { s.APIKey = tt.key })
			if _, err := c.EmbedDocuments(t.Context(), []string{"a"}); err != nil {
				t.Fatal(err)
			}
			if rec.auth[0] != tt.want {
				t.Fatalf("Authorization = %q, want %q", rec.auth[0], tt.want)
			}
		})
	}
}

func TestClientBatching(t *testing.T) {
	srv, rec := newServer(t, func(in []string) any { return okItems(in) })
	c, _ := newTestClient(t, srv.URL+"/v1", nil)
	texts := make([]string, 33)
	for i := range texts {
		texts[i] = fmt.Sprintf("text %d", i)
	}
	got, err := c.EmbedDocuments(t.Context(), texts)
	if err != nil {
		t.Fatal(err)
	}
	var sizes []int
	for _, r := range rec.requests {
		sizes = append(sizes, len(r.Input))
	}
	slices.Sort(sizes)
	if !slices.Equal(sizes, []int{1, 32}) {
		t.Fatalf("batch sizes = %v, want [1 32]", sizes)
	}
	for i, text := range texts {
		assertVector(t, got[i], text)
	}
}

func TestClientConcurrency(t *testing.T) {
	var inFlight, peak atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := inFlight.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		inFlight.Add(-1)
		var req wireRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": okItems(req.Input)})
	}))
	t.Cleanup(srv.Close)
	c, _ := newTestClient(t, srv.URL+"/v1", func(s *Settings) { s.BatchSize, s.Concurrency = 1, 4 })
	texts := make([]string, 12)
	for i := range texts {
		texts[i] = fmt.Sprintf("t%d", i)
	}
	if _, err := c.EmbedDocuments(t.Context(), texts); err != nil {
		t.Fatal(err)
	}
	if p := peak.Load(); p > 4 || p < 2 {
		t.Fatalf("peak in flight = %d, want 2..4", p)
	}
}

func TestClientShuffledIndex(t *testing.T) {
	srv, _ := newServer(t, func(in []string) any {
		items := okItems(in)
		slices.Reverse(items)
		return items
	})
	c, _ := newTestClient(t, srv.URL+"/v1", nil)
	texts := []string{"a", "b", "c", "d"}
	got, err := c.EmbedDocuments(t.Context(), texts)
	if err != nil {
		t.Fatal(err)
	}
	for i, text := range texts {
		assertVector(t, got[i], text)
	}
}

func TestClientInvalidResponse(t *testing.T) {
	zero := make([]float32, Dimensions)
	tests := []struct {
		name    string
		respond func(in []string) any
	}{
		{name: "missing index", respond: func(in []string) any {
			items := okItems(in)
			items[1].Index = nil
			return items
		}},
		{name: "duplicate index", respond: func(in []string) any {
			items := okItems(in)
			items[1].Index = idx(0)
			return items
		}},
		{name: "index out of range", respond: func(in []string) any {
			items := okItems(in)
			items[1].Index = idx(len(in))
			return items
		}},
		{name: "extra item", respond: func(in []string) any {
			return append(okItems(in), wireItem{Index: idx(len(in)), Embedding: scaled("x")})
		}},
		{name: "too few items", respond: func(in []string) any { return okItems(in)[:1] }},
		{name: "wrong length", respond: func(in []string) any {
			items := okItems(in)
			items[0].Embedding = items[0].Embedding[:Dimensions-1]
			return items
		}},
		{name: "zero vector", respond: func(in []string) any {
			items := okItems(in)
			items[0].Embedding = zero
			return items
		}},
		{name: "non-JSON number", respond: func(in []string) any {
			return json.RawMessage(`[{"index":0,"embedding":[NaN]},{"index":1,"embedding":[1]}]`)
		}},
		{name: "response over 8 MiB", respond: func(in []string) any {
			return json.RawMessage(`[` + strings.Repeat(" ", maxResponseBytes) + `]`)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := newServer(t, tt.respond)
			c, logs := newTestClient(t, srv.URL+"/v1", nil)
			_, err := c.EmbedDocuments(t.Context(), []string{"canary text one", "canary text two"})
			if err == nil {
				t.Fatal("err = nil, want an invalid response error")
			}
			if !strings.HasPrefix(err.Error(), "embed: ") || strings.Contains(err.Error(), "canary") {
				t.Fatalf("err = %q", err)
			}
			if strings.Contains(logs.String(), "canary") {
				t.Fatalf("logs leak input: %s", logs)
			}
		})
	}
}

func TestClientTokenGuard(t *testing.T) {
	srv, rec := newServer(t, func(in []string) any { return okItems(in) })
	c, _ := newTestClient(t, srv.URL+"/v1", func(s *Settings) { s.MaxInputTokens = 256 })
	long := strings.Repeat("word ", 400)
	if _, err := c.EmbedDocuments(t.Context(), []string{"short", long}); err == nil || !strings.Contains(err.Error(), "embed: input exceeds max tokens") {
		t.Fatalf("err = %v", err)
	}
	if _, err := c.EmbedQuery(t.Context(), long); err == nil || !strings.Contains(err.Error(), "embed: input exceeds max tokens") {
		t.Fatalf("query err = %v", err)
	}
	if n := rec.count(); n != 0 {
		t.Fatalf("requests = %d, want 0", n)
	}
}

func TestClientEmbedQuery(t *testing.T) {
	srv, rec := newServer(t, func(in []string) any { return okItems(in) })
	c, _ := newTestClient(t, srv.URL+"/v1", nil)
	got, err := c.EmbedQuery(t.Context(), "Where?")
	if err != nil {
		t.Fatal(err)
	}
	want := "Instruct: Find it\nQuery: Where?"
	if !slices.Equal(rec.requests[0].Input, []string{want}) {
		t.Fatalf("input = %q, want %q", rec.requests[0].Input, want)
	}
	assertVector(t, got, want)
}

func TestClientEmptyInput(t *testing.T) {
	srv, rec := newServer(t, func(in []string) any { return okItems(in) })
	c, _ := newTestClient(t, srv.URL+"/v1", nil)
	got, err := c.EmbedDocuments(t.Context(), nil)
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
	if rec.count() != 0 {
		t.Fatal("empty input made a request")
	}
}

func TestClientSuccessLog(t *testing.T) {
	srv, _ := newServer(t, func(in []string) any { return okItems(in) })
	c, logs := newTestClient(t, srv.URL+"/v1", func(s *Settings) { s.APIKey = testKey })
	if _, err := c.EmbedDocuments(t.Context(), []string{"canary passage"}); err != nil {
		t.Fatal(err)
	}
	line := logLine(t, logs)
	for key, want := range map[string]any{
		"msg": "embed_batch", "component": "embed", "operation": "embed_batch",
		"outcome": "ok", "input_count": 1.0, "retry_count": 0.0,
	} {
		if line[key] != want {
			t.Fatalf("log %s = %v, want %v (line %v)", key, line[key], want, line)
		}
	}
	if _, ok := line["latency_ms"]; !ok {
		t.Fatalf("log has no latency_ms: %v", line)
	}
	if strings.Contains(logs.String(), "canary") {
		t.Fatalf("logs leak input or key: %s", logs)
	}
}

func TestNewRejectsBadSettings(t *testing.T) {
	tests := []struct {
		name string
		mod  func(*Settings)
	}{
		{name: "empty base url", mod: func(s *Settings) { s.BaseURL = "" }},
		{name: "base url ends in embeddings", mod: func(s *Settings) { s.BaseURL = "http://127.0.0.1/v1/embeddings" }},
		{name: "empty model", mod: func(s *Settings) { s.Model = "" }},
		{name: "zero batch", mod: func(s *Settings) { s.BatchSize = 0 }},
		{name: "zero concurrency", mod: func(s *Settings) { s.Concurrency = 0 }},
		{name: "zero timeout", mod: func(s *Settings) { s.RequestTimeout = 0 }},
		{name: "negative retries", mod: func(s *Settings) { s.MaxRetries = -1 }},
		{name: "zero max tokens", mod: func(s *Settings) { s.MaxInputTokens = 0 }},
		{name: "bad instruction", mod: func(s *Settings) { s.QueryInstruction = "a\nb" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Settings{
				BaseURL: "http://127.0.0.1/v1", Model: "m", BatchSize: 1, Concurrency: 1,
				RequestTimeout: time.Second, MaxInputTokens: 256, QueryInstruction: "Find it",
			}
			tt.mod(&s)
			if _, err := New(s); err == nil {
				t.Fatal("New accepted bad settings")
			}
		})
	}
}

func assertVector(t *testing.T, got []float32, text string) {
	t.Helper()
	want := hashVector(text)
	if len(got) != Dimensions {
		t.Fatalf("len = %d", len(got))
	}
	if math.Abs(norm(got)-1) > 1e-5 {
		t.Fatalf("norm = %v", norm(got))
	}
	for i := range want {
		if math.Abs(float64(got[i]-want[i])) > 1e-6 {
			t.Fatalf("vector for %q differs at %d: %v vs %v", text, i, got[i], want[i])
		}
	}
}

// logLine returns the last JSON log line.
func logLine(t *testing.T, logs *bytes.Buffer) map[string]any {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	var line map[string]any
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &line); err != nil {
		t.Fatalf("log line %q: %v", lines[len(lines)-1], err)
	}
	return line
}
