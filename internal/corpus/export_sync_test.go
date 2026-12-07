package corpus

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/commoddity/tributary/internal/chunk"
	"github.com/commoddity/tributary/internal/contract"
)

// exportItemsServer serves /export/items with a fixed corpus, so a run can be
// driven from the endpoint the contract describes rather than a manifest file.
//
// `since` filters by `updated_at`, exactly as the contract promises, which is
// what lets a test prove that a sync run touches only what the export reported
// as changed.
func exportItemsServer(t *testing.T, items []map[string]any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path != "/export/items" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		since := r.URL.Query().Get("since")
		out := make([]map[string]any, 0, len(items))
		for _, item := range items {
			if since != "" {
				updated, _ := item["updated_at"].(string)
				if updated < since {
					continue
				}
			}
			out = append(out, item)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": out, "next_cursor": nil})
	}))
}

func exportItem(externalID, url, updatedAt string) map[string]any {
	return map[string]any{
		"provider":     "example-org",
		"external_id":  externalID,
		"url":          url,
		"kind":         "article",
		"title":        "Article " + externalID,
		"published_at": "2020-01-02",
		"updated_at":   updatedAt,
		"source":       map[string]any{"name": "Example Gazette", "url": "https://example.org"},
	}
}

// deleteRecorder is a fake ingest server that records DELETE calls, so a
// tombstone can be asserted without a database.
type deleteRecorder struct {
	mu      sync.Mutex
	deleted []string
}

func (d *deleteRecorder) handler(t *testing.T) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodDelete && r.URL.Path == "/v1/documents" {
			var body struct {
				Documents []struct {
					ExternalID string `json:"external_id"`
				} `json:"documents"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode delete: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			d.mu.Lock()
			for _, item := range body.Documents {
				d.deleted = append(d.deleted, item.ExternalID)
			}
			d.mu.Unlock()
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Method == http.MethodPut && r.URL.Path == "/v1/documents" {
			var body struct {
				Documents []json.RawMessage `json:"documents"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			d.mu.Lock()
			d.deleted = append(d.deleted, "<<put>>")
			d.mu.Unlock()
			out := make([]string, 0, len(body.Documents))
			for range body.Documents {
				out = append(out, `{"status":"created"}`)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"run_id":1,"documents":[` + joinStrings(out, ",") + `]}`))
			return
		}
		t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	})
}

// runExport drives one export-mode run against the two fakes.
func runExport(t *testing.T, exportURL, serverURL, statePath, cacheDir string, extract ExtractFunc) error {
	t.Helper()
	_, err := Run(context.Background(), RunOptions{
		ExportURL:  exportURL,
		ServerURL:  serverURL,
		Token:      "test-token",
		Kind:       contract.KindArticle,
		StatePath:  statePath,
		CacheDir:   cacheDir,
		Extract:    extract,
		HTTPClient: http.DefaultClient,
	})
	return err
}

// A second run over the same export makes no extraction call and sends no
// document, because every item's fingerprint is already recorded. Without this
// the importer would re-extract a whole corpus on every scheduled run.
func TestExportRunSecondPassExtractsNothing(t *testing.T) {
	export := exportItemsServer(t, []map[string]any{
		exportItem("one", "https://example.org/articles/one", "2026-12-01T00:00:00Z"),
		exportItem("two", "https://example.org/articles/two", "2026-12-01T00:00:00Z"),
	})
	defer export.Close()

	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")
	cacheDir := filepath.Join(dir, "cache")
	extractor := &fakeExtractor{}

	first := &fakeServer{}
	firstSrv := httptest.NewServer(first.handler(t))
	defer firstSrv.Close()
	if err := runExport(t, export.URL+"/export/items", firstSrv.URL, statePath, cacheDir, extractor.extract); err != nil {
		t.Fatalf("first run: %v", err)
	}
	if extractor.count() != 2 {
		t.Fatalf("first run extracted %d items, want 2", extractor.count())
	}

	second := &fakeServer{}
	secondSrv := httptest.NewServer(second.handler(t))
	defer secondSrv.Close()
	if err := runExport(t, export.URL+"/export/items", secondSrv.URL, statePath, cacheDir, extractor.extract); err != nil {
		t.Fatalf("second run: %v", err)
	}
	if got := extractor.count(); got != 2 {
		t.Fatalf("second run extracted again: %d calls total, want 2", got)
	}
	if len(second.batches) != 0 {
		t.Fatalf("second run sent %d batches, want none", len(second.batches))
	}
}

// A sync run given the bulk run's watermark touches only the items the export
// reports as changed.
func TestExportSyncFromWatermarkTouchesOnlyChanges(t *testing.T) {
	export := exportItemsServer(t, []map[string]any{
		exportItem("one", "https://example.org/articles/one", "2026-11-01T00:00:00Z"),
		exportItem("two", "https://example.org/articles/two", "2026-12-03T00:00:00Z"),
	})
	defer export.Close()

	dir := t.TempDir()
	extractor := &fakeExtractor{}
	server := &fakeServer{}
	srv := httptest.NewServer(server.handler(t))
	defer srv.Close()

	// The watermark sits between the two items' updated_at values, so exactly
	// one is in scope.
	if _, err := Run(context.Background(), RunOptions{
		ExportURL:  export.URL + "/export/items",
		ServerURL:  srv.URL,
		Token:      "test-token",
		Kind:       contract.KindArticle,
		Since:      time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		StatePath:  filepath.Join(dir, "state.json"),
		CacheDir:   filepath.Join(dir, "cache"),
		Extract:    extractor.extract,
		HTTPClient: srv.Client(),
	}); err != nil {
		t.Fatalf("sync run: %v", err)
	}
	if extractor.count() != 1 {
		t.Fatalf("sync extracted %d items, want 1 (the changed one)", extractor.count())
	}
	if len(server.batches) != 1 || len(server.batches[0]) != 1 {
		t.Fatalf("sync sent %d batches, want 1 batch of 1", len(server.batches))
	}
}

// A tombstone in the export deletes the named document, and a failed fetch does
// not. Both arrive through the same endpoint, which is the input shape the
// contract now describes.
func TestExportTombstoneDeletesWhileFailedFetchDoesNot(t *testing.T) {
	export := exportItemsServer(t, []map[string]any{
		{"provider": "example-org", "external_id": "retired", "deleted": true},
		exportItem("flaky", "https://example.org/articles/flaky", "2026-12-01T00:00:00Z"),
	})
	defer export.Close()

	rec := &deleteRecorder{}
	srv := httptest.NewServer(rec.handler(t))
	defer srv.Close()

	dir := t.TempDir()
	failing := func(context.Context, Item, Options) (Body, error) {
		return Body{}, errors.New("extract failed")
	}
	if _, err := Run(context.Background(), RunOptions{
		ExportURL:  export.URL + "/export/items",
		ServerURL:  srv.URL,
		Token:      "test-token",
		Kind:       contract.KindArticle,
		StatePath:  filepath.Join(dir, "state.json"),
		CacheDir:   filepath.Join(dir, "cache"),
		Extract:    failing,
		HTTPClient: srv.Client(),
	}); err != nil {
		t.Fatalf("run: %v", err)
	}

	rec.mu.Lock()
	defer rec.mu.Unlock()
	if len(rec.deleted) != 1 || rec.deleted[0] != "retired" {
		t.Fatalf("deleted = %v, want exactly [retired]", rec.deleted)
	}
}

// One synthetic manifest item walks the path the importer owns: load, extract,
// resume state, a contract-valid document, and chunks of that document. The
// live corpus stays out of the repo. The server that receives the document is
// a fake, so the test also chunks the payload the importer would have sent.
func TestASyntheticItemWalksTheImporterPath(t *testing.T) {
	fake := &fakeServer{}
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()

	dir := t.TempDir()
	statePath := filepath.Join(dir, "state.json")
	cacheDir := filepath.Join(dir, "cache")
	manifest := writeManifest(t,
		`{"url":"https://example.org/articles/one","kind":"article","title":"River Notes","external_id":"one","authors":["A. Writer"],"published_at":"2020-01-02","canonical_url":"https://example.org/articles/one","source":{"name":"Example Gazette","url":"https://example.org"}}`,
	)
	fx := &fakeExtractor{}
	res, err := Run(context.Background(), RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindArticle,
		StatePath:    statePath,
		CacheDir:     cacheDir,
		Extract:      fx.extract,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Created != 1 || fx.count() != 1 {
		t.Fatalf("created=%d extracted=%d, want 1 and 1", res.Created, fx.count())
	}
	if res.CacheDir != cacheDir {
		t.Fatalf("cache dir = %q, want %q", res.CacheDir, cacheDir)
	}
	if len(loadState(statePath)) != 1 {
		t.Fatal("resume state is empty")
	}
	if len(fake.batches) != 1 || len(fake.batches[0]) != 1 {
		t.Fatalf("batches = %d", len(fake.batches))
	}
	doc, verr := contract.Validate(fake.batches[0][0], 1<<20)
	if verr != nil {
		t.Fatalf("validate: %v", verr)
	}
	if doc.CanonicalURL == nil || *doc.CanonicalURL != "https://example.org/articles/one" {
		t.Fatalf("canonical = %v", doc.CanonicalURL)
	}
	chunks, err := chunk.Split(contract.Normalize(doc), chunk.Config{MaxTokens: 400, Window: 90 * time.Second})
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	if len(chunks) != 1 || !strings.Contains(chunks[0].Text, "Extracted body for one") {
		t.Fatalf("chunks = %#v", chunks)
	}
}
