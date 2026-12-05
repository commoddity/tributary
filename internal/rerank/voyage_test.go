package rerank

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/commoddity/tributary/internal/logx"
)

func TestVoyage(t *testing.T) {
	t.Run("new rejects bad settings", func(t *testing.T) {
		valid := Settings{
			BaseURL: DefaultBaseURL, Model: DefaultModel, APIKey: "secret-key",
			Timeout: DefaultTimeout, MaxDocTokens: DefaultMaxDocTokens, MaxQueryTokens: DefaultMaxQueryTokens,
		}
		tests := []struct {
			name string
			s    Settings
			want string
		}{
			{name: "empty key", s: func() Settings { s := valid; s.APIKey = ""; return s }(), want: "rerank: missing api key"},
			{name: "timeout over the ceiling", s: func() Settings { s := valid; s.Timeout = MaxTimeout + time.Second; return s }(), want: "rerank: invalid settings"},
			{name: "base ends in rerank", s: func() Settings { s := valid; s.BaseURL = "https://example.com/v1/rerank"; return s }(), want: "rerank: invalid base URL"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				_, err := New(tt.s)
				if err == nil || err.Error() != tt.want {
					t.Fatalf("New error %v, want %s", err, tt.want)
				}
				if strings.Contains(err.Error(), "secret-key") || strings.Contains(err.Error(), "example.com") {
					t.Fatalf("error leaks input: %v", err)
				}
			})
		}
	})

	t.Run("success maps by index", func(t *testing.T) {
		var hits int
		var method, path, auth string
		var raw map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits++
			method = r.Method
			path = r.URL.Path
			auth = r.Header.Get("Authorization")
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &raw)
			payload, err := os.ReadFile(filepath.Join("testdata", "success.json"))
			if err != nil {
				http.Error(w, "missing fixture", http.StatusInternalServerError)
				return
			}
			_, _ = w.Write(payload)
		}))
		defer srv.Close()
		logs := new(bytes.Buffer)
		c := newVoyage(t, srv.URL+"/v1", logs, func(s *Settings) {})
		got, err := c.Rerank(t.Context(), "alpha", []Candidate{{ChunkID: 1, Text: "alpha"}, {ChunkID: 2, Text: "beta"}})
		if err != nil {
			t.Fatal(err)
		}
		if hits != 1 || method != http.MethodPost || path != "/v1/rerank" {
			t.Fatalf("request hits %d method %s path %s", hits, method, path)
		}
		if auth != "Bearer secret-key" {
			t.Fatalf("authorization %q", auth)
		}
		if raw["model"] != DefaultModel || raw["truncation"] != true || raw["return_documents"] != false {
			t.Fatalf("body model %v truncation %v return_documents %v", raw["model"], raw["truncation"], raw["return_documents"])
		}
		if _, ok := raw["top_k"]; ok {
			t.Fatal("body contains top_k")
		}
		if len(got) != 2 || got[0].ChunkID != 1 || got[0].Score != 0.1 || got[1].ChunkID != 2 || got[1].Score != 0.9 {
			t.Fatalf("got %+v, want alpha 0.1 then beta 0.9", got)
		}
		line := logs.String()
		if !strings.Contains(line, "total_tokens") || !strings.Contains(line, `"component":"rerank"`) {
			t.Fatalf("log %s", line)
		}
		if strings.Contains(line, "alpha") || strings.Contains(line, "secret-key") {
			t.Fatalf("log leaks input: %s", line)
		}
	})

	t.Run("status hides the body", func(t *testing.T) {
		for _, code := range []int{http.StatusTooManyRequests, http.StatusInternalServerError} {
			t.Run(http.StatusText(code), func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(code)
					_, _ = io.WriteString(w, "nope")
				}))
				defer srv.Close()
				logs := new(bytes.Buffer)
				c := newVoyage(t, srv.URL+"/v1", logs, nil)
				_, err := c.Rerank(t.Context(), "alpha", []Candidate{{ChunkID: 1, Text: "alpha"}})
				if err == nil || err.Error() != "rerank: status "+strconv.Itoa(code) || strings.Contains(err.Error(), "nope") {
					t.Fatalf("error %v", err)
				}
				if classOf(err) != "status" || !strings.Contains(logs.String(), `"error_class":"status"`) {
					t.Fatalf("class %s log %s", classOf(err), logs.String())
				}
			})
		}
	})

	t.Run("malformed body", func(t *testing.T) {
		bodies := []struct {
			name string
			body string
			file string
		}{
			{name: "not json", body: "not-json"},
			{name: "short data", file: "malformed.json"},
		}
		for _, tt := range bodies {
			t.Run(tt.name, func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					payload := []byte(tt.body)
					if tt.file != "" {
						var err error
						payload, err = os.ReadFile(filepath.Join("testdata", tt.file))
						if err != nil {
							http.Error(w, "missing fixture", http.StatusInternalServerError)
							return
						}
					}
					_, _ = w.Write(payload)
				}))
				defer srv.Close()
				c := newVoyage(t, srv.URL+"/v1", new(bytes.Buffer), nil)
				_, err := c.Rerank(t.Context(), "alpha", []Candidate{{ChunkID: 1, Text: "alpha"}, {ChunkID: 2, Text: "beta"}})
				if classOf(err) != "malformed" {
					t.Fatalf("class %s err %v", classOf(err), err)
				}
			})
		}
	})

	t.Run("duplicate index", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.WriteString(w, `{"data":[{"index":0,"relevance_score":0.2},{"index":0,"relevance_score":0.1}]}`)
		}))
		defer srv.Close()
		c := newVoyage(t, srv.URL+"/v1", new(bytes.Buffer), nil)
		_, err := c.Rerank(t.Context(), "alpha", []Candidate{{ChunkID: 1, Text: "alpha"}, {ChunkID: 2, Text: "beta"}})
		if classOf(err) != "index" {
			t.Fatalf("class %s err %v", classOf(err), err)
		}
	})

	t.Run("document is capped", func(t *testing.T) {
		full := strings.Repeat("gamma ", 30)
		var posted string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var raw struct {
				Documents []string `json:"documents"`
			}
			_ = json.NewDecoder(r.Body).Decode(&raw)
			if len(raw.Documents) == 1 {
				posted = raw.Documents[0]
			}
			_, _ = io.WriteString(w, `{"data":[{"index":0,"relevance_score":0.4}],"usage":{"total_tokens":1}}`)
		}))
		defer srv.Close()
		c := newVoyage(t, srv.URL+"/v1", new(bytes.Buffer), func(s *Settings) { s.MaxDocTokens = 1 })
		if _, err := c.Rerank(t.Context(), "alpha", []Candidate{{ChunkID: 1, Text: full}}); err != nil {
			t.Fatal(err)
		}
		if posted == "" || posted == full {
			t.Fatalf("posted %q", posted)
		}
	})

	t.Run("canceled context", func(t *testing.T) {
		var hits int
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits++
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()
		c := newVoyage(t, srv.URL+"/v1", new(bytes.Buffer), nil)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, err := c.Rerank(ctx, "alpha", []Candidate{{ChunkID: 1, Text: "alpha"}})
		if classOf(err) != "timeout" || hits != 0 {
			t.Fatalf("class %s hits %d err %v", classOf(err), hits, err)
		}
	})
}

func newVoyage(t *testing.T, base string, logs *bytes.Buffer, mod func(*Settings)) *Client {
	t.Helper()
	s := Settings{
		BaseURL: base, Model: DefaultModel, APIKey: "secret-key",
		Timeout: DefaultTimeout, MaxDocTokens: DefaultMaxDocTokens, MaxQueryTokens: DefaultMaxQueryTokens,
		LogHandler: logx.NewHandler(logs, slog.LevelInfo),
	}
	if mod != nil {
		mod(&s)
	}
	c, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func classOf(err error) string {
	var ce *rerankError
	if errors.As(err, &ce) {
		return ce.class
	}
	return ""
}
