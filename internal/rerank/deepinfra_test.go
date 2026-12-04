package rerank

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/internal/logx"
)

func deepInfraSettings(baseURL string) DeepInfraSettings {
	return DeepInfraSettings{
		BaseURL: baseURL, Model: "Qwen/Qwen3-Reranker-8B", APIKey: "secret-key",
		Timeout: DefaultTimeout, MaxDocTokens: DefaultMaxDocTokens, MaxQueryTokens: DefaultMaxQueryTokens,
	}
}

// newDeepInfra builds a client pointed at a test server.
func newDeepInfra(t *testing.T, baseURL string, logs *bytes.Buffer, edit func(*DeepInfraSettings)) *DeepInfraClient {
	t.Helper()
	s := deepInfraSettings(baseURL)
	if edit != nil {
		edit(&s)
	}
	if logs != nil {
		s.LogHandler = logx.NewHandler(logs, slog.LevelInfo)
	}
	c, err := NewDeepInfra(s)
	if err != nil {
		t.Fatalf("NewDeepInfra: %v", err)
	}
	return c
}

func TestDeepInfra(t *testing.T) {
	t.Run("new rejects bad settings", func(t *testing.T) {
		tests := []struct {
			name string
			edit func(*DeepInfraSettings)
			want string
		}{
			{name: "empty key", edit: func(s *DeepInfraSettings) { s.APIKey = "" }, want: "rerank: missing api key"},
			{name: "empty model", edit: func(s *DeepInfraSettings) { s.Model = "" }, want: "rerank: invalid settings"},
			{name: "timeout over max", edit: func(s *DeepInfraSettings) { s.Timeout = MaxTimeout + time.Second }, want: "rerank: invalid settings"},
			{name: "bad base url", edit: func(s *DeepInfraSettings) { s.BaseURL = "ftp://example.com" }, want: "rerank: invalid base URL"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				s := deepInfraSettings(DefaultBaseURL)
				tt.edit(&s)
				_, err := NewDeepInfra(s)
				if err == nil || err.Error() != tt.want {
					t.Fatalf("NewDeepInfra error %v, want %s", err, tt.want)
				}
				if strings.Contains(err.Error(), "secret-key") {
					t.Fatalf("error leaks the key: %v", err)
				}
			})
		}
	})

	// The native route puts the model in the path and takes one query broadcast
	// across documents, so both the URL and the body differ from Voyage's.
	t.Run("posts native shape to the model path", func(t *testing.T) {
		var method, path, auth string
		var body map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			method, path, auth = r.Method, r.URL.Path, r.Header.Get("Authorization")
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &body)
			_, _ = w.Write([]byte(`{"scores":[0.9,0.1],"input_tokens":42}`))
		}))
		defer srv.Close()

		c := newDeepInfra(t, srv.URL+"/v1", nil, func(s *DeepInfraSettings) {
			s.Instruction = "Given a research question, retrieve passages that answer it"
		})
		got, err := c.Rerank(context.Background(), "question", []Candidate{{ChunkID: 7, Text: "a"}, {ChunkID: 9, Text: "b"}})
		if err != nil {
			t.Fatalf("Rerank: %v", err)
		}
		if method != http.MethodPost {
			t.Fatalf("method = %s", method)
		}
		if path != "/v1/inference/Qwen/Qwen3-Reranker-8B" {
			t.Fatalf("path = %s, want the model in the path", path)
		}
		if auth != "Bearer secret-key" {
			t.Fatalf("auth = %q", auth)
		}
		if q, ok := body["queries"].([]any); !ok || len(q) != 1 || q[0] != "question" {
			t.Fatalf("queries = %v, want one broadcast query", body["queries"])
		}
		if d, ok := body["documents"].([]any); !ok || len(d) != 2 {
			t.Fatalf("documents = %v", body["documents"])
		}
		if body["instruction"] != "Given a research question, retrieve passages that answer it" {
			t.Fatalf("instruction = %v", body["instruction"])
		}
		// Positional scores map onto candidates in order.
		if len(got) != 2 || got[0].ChunkID != 7 || got[1].ChunkID != 9 {
			t.Fatalf("scored = %+v", got)
		}
		if got[0].Score != 0.9 || got[1].Score != 0.1 {
			t.Fatalf("scores = %v", got)
		}
	})

	// A short score list would silently drop a candidate, and a long one would
	// attach a score to a document that was never sent.
	t.Run("rejects a score count mismatch", func(t *testing.T) {
		for _, payload := range []string{`{"scores":[0.9]}`, `{"scores":[0.9,0.1,0.2]}`} {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(payload))
			}))
			c := newDeepInfra(t, srv.URL+"/v1", nil, nil)
			if _, err := c.Rerank(context.Background(), "q", []Candidate{{ChunkID: 1, Text: "a"}, {ChunkID: 2, Text: "b"}}); err == nil {
				t.Fatalf("payload %s accepted", payload)
			}
			srv.Close()
		}
	})

	t.Run("status error degrades", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		defer srv.Close()
		c := newDeepInfra(t, srv.URL+"/v1", nil, nil)
		if _, err := c.Rerank(context.Background(), "q", []Candidate{{ChunkID: 1, Text: "a"}}); err == nil {
			t.Fatal("429 accepted")
		}
	})

	t.Run("no candidates makes no request", func(t *testing.T) {
		var hits int
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits++
		}))
		defer srv.Close()
		c := newDeepInfra(t, srv.URL+"/v1", nil, nil)
		got, err := c.Rerank(context.Background(), "q", nil)
		if err != nil || got != nil {
			t.Fatalf("got %v err %v", got, err)
		}
		if hits != 0 {
			t.Fatalf("dialled %d times for no candidates", hits)
		}
	})

	t.Run("logs counts never the passages", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"scores":[0.5],"input_tokens":7}`))
		}))
		defer srv.Close()
		logs := new(bytes.Buffer)
		c := newDeepInfra(t, srv.URL+"/v1", logs, nil)
		if _, err := c.Rerank(context.Background(), "secret query", []Candidate{{ChunkID: 1, Text: "passage body"}}); err != nil {
			t.Fatalf("Rerank: %v", err)
		}
		out := logs.String()
		for _, leak := range []string{"secret query", "passage body", "secret-key"} {
			if strings.Contains(out, leak) {
				t.Fatalf("log leaked %q: %s", leak, out)
			}
		}
		if !strings.Contains(out, "total_tokens") {
			t.Fatalf("log missing token count: %s", out)
		}
	})
}
