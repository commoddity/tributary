package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type seen struct {
	mu    sync.Mutex
	posts []string
	auth  []string
}

// embedServer answers every input with a unit vector along axis.
//
// Only POSTs are recorded. With `-tags integration` the package also runs its corpus
// import tests, and one of those leaves a fetch goroutine whose HEAD request can land on
// a reused httptest port; counting it made this test fail about one run in four with
// `[HEAD / POST POST POST]`, on `main` as well as here. What the test measures is how
// many embedding batches went out, and only a POST is one.
func embedServer(t *testing.T, axis int) (*httptest.Server, *seen) {
	t.Helper()
	s := &seen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Input []string `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if r.Method == http.MethodPost {
			s.mu.Lock()
			s.posts = append(s.posts, r.Method+" "+r.URL.Path)
			s.auth = append(s.auth, r.Header.Get("Authorization"))
			s.mu.Unlock()
		}
		data := make([]map[string]any, len(req.Input))
		for i := range req.Input {
			v := make([]float32, 1024)
			v[axis] = 1
			data[i] = map[string]any{"index": i, "embedding": v}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	t.Cleanup(srv.Close)
	return srv, s
}

func TestEmbedCheck(t *testing.T) {
	tests := []struct {
		name     string
		bulkAxis int
		code     int
		outcome  string
	}{
		{name: "identical vectors pass", bulkAxis: 0, code: 0, outcome: "pass"},
		{name: "different vectors refuse", bulkAxis: 1, code: 1, outcome: "refused"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TRIBUTARY_CONFIG", "")
			t.Setenv("TRIBUTARY_DB__URL", "")
			t.Setenv("TRIBUTARY_EMBED__API_KEY", "canary-process-key")
			t.Setenv("TRIBUTARY_EMBED__LOCAL_API_KEY", "")
			t.Setenv("TRIBUTARY_EMBED__BULK_API_KEY", "canary-bulk-key")
			cfg := filepath.Join(t.TempDir(), "tributary.yaml")
			if err := os.WriteFile(cfg, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			local, localSeen := embedServer(t, 0)
			bulk, bulkSeen := embedServer(t, tt.bulkAxis)
			var stdout, stderr bytes.Buffer
			code := Execute([]string{
				"embed", "check", "--config", cfg,
				"--local-base-url", local.URL + "/v1", "--local-model", "local-model",
				"--bulk-base-url", bulk.URL + "/v1", "--bulk-model", "bulk-model",
			}, &stdout, &stderr)
			if code != tt.code {
				t.Fatalf("code = %d, want %d; stderr %q", code, tt.code, stderr.String())
			}
			var out map[string]any
			dec := json.NewDecoder(&stdout)
			if err := dec.Decode(&out); err != nil {
				t.Fatalf("stdout is not JSON: %v", err)
			}
			if dec.More() {
				t.Fatal("stdout has more than one JSON value")
			}
			if out["outcome"] != tt.outcome || out["threshold"] != 0.99 || out["pairs"] != 5.0 {
				t.Fatalf("stdout = %v", out)
			}
			if _, ok := out["min_cosine"]; !ok {
				t.Fatalf("stdout has no min_cosine: %v", out)
			}
			for name, s := range map[string]*seen{"local": localSeen, "bulk": bulkSeen} {
				if len(s.posts) != 3 {
					t.Fatalf("%s posts = %v, want 3", name, s.posts)
				}
				for _, p := range s.posts {
					if p != "POST /v1/embeddings" {
						t.Fatalf("%s request = %q", name, p)
					}
				}
			}
			for _, a := range localSeen.auth {
				if a != "" {
					t.Fatalf("local server got Authorization %q", a)
				}
			}
			for _, a := range bulkSeen.auth {
				if a != "Bearer canary-bulk-key" {
					t.Fatalf("bulk server got Authorization %q", a)
				}
			}
			if strings.Contains(stderr.String(), "canary") || strings.Contains(stdout.String(), "canary") {
				t.Fatalf("output leaks a key: stdout %q stderr %q", stdout.String(), stderr.String())
			}
		})
	}
}
