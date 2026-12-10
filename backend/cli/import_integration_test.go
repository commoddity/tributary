package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/commoddity/tributary/backend/corpus"
)

func TestImportManifest_fakeServerSummaryAndJSONLog(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/v1/documents" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var body struct {
			Documents []json.RawMessage `json:"documents"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		var docs []string
		for _, raw := range body.Documents {
			var d struct {
				ExternalID string `json:"external_id"`
			}
			_ = json.Unmarshal(raw, &d)
			docs = append(docs, fmt.Sprintf(`{"external_id":%q,"status":"created"}`, d.ExternalID))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"run_id":1,"embedding":"synchronous","documents":[%s]}`, strings.Join(docs, ","))
	}))
	defer srv.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "one.html"), []byte(`<!DOCTYPE html><html><body><p>`+strings.Repeat("English article text. ", 40)+`</p></body></html>`), 0o600); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(dir, "one.jsonl")
	line := `{"file":"one.html","kind":"article","title":"One","external_id":"one","canonical_url":"https://example.org/one","source":{"name":"S"}}`
	if err := os.WriteFile(manifest, []byte(line+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if items, errs, err := corpus.LoadManifestFile(manifest); err != nil || len(errs) != 0 || len(items) != 1 {
		t.Fatalf("manifest: items=%d errs=%v err=%v", len(items), errs, err)
	}
	setToken(t)
	cfg := writeConfig(t)
	t.Setenv("TRIBUTARY_EMBED__API_KEY", "fake")
	var stdout, stderr bytes.Buffer
	code := Execute([]string{
		"import", "manifest", manifest,
		"--config", cfg, "--url", srv.URL,
		"--kind", "article", "--cache", dir, "--state", filepath.Join(dir, "state.json"),
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "created 1") {
		t.Fatalf("stdout=%q", stdout.String())
	}
	if !strings.Contains(stderr.String(), `"component":"corpus-import"`) {
		t.Fatalf("stderr JSON missing component: %q", stderr.String())
	}
	if strings.Contains(stderr.String(), "FAILURES") {
		t.Fatalf("plain-text failure dump present: %q", stderr.String())
	}
}
