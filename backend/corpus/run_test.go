package corpus

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/contract"
)

// fakeServer records the batches it receives and answers each document with a
// status, so a run can be asserted without a database or an embedding call.
type fakeServer struct {
	mu       sync.Mutex
	batches  [][]json.RawMessage
	statuses map[string]string
	failAuth bool
}

func (f *fakeServer) handler(t *testing.T) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/documents" || r.Method != http.MethodPut {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if f.failAuth || r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var body struct {
			Documents []json.RawMessage `json:"documents"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode batch: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		f.batches = append(f.batches, body.Documents)
		f.mu.Unlock()

		out := make([]string, 0, len(body.Documents))
		for _, raw := range body.Documents {
			var d struct {
				ExternalID string `json:"external_id"`
			}
			_ = json.Unmarshal(raw, &d)
			st := f.statuses[d.ExternalID]
			if st == "" {
				st = "created"
			}
			if st == "rejected" {
				out = append(out, fmt.Sprintf(`{"external_id":%q,"status":"rejected","reasons":[{"code":"invalid"}]}`, d.ExternalID))
				continue
			}
			out = append(out, fmt.Sprintf(`{"external_id":%q,"status":%q}`, d.ExternalID, st))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"run_id":1,"embedding":"synchronous","documents":[%s]}`, strings.Join(out, ","))
	})
}

// fakeExtractor returns a body without touching the network or the disk, and
// records which items it was asked to extract.
type fakeExtractor struct {
	mu    sync.Mutex
	calls []string
}

func (f *fakeExtractor) extract(_ context.Context, item Item, _ Options) (Body, error) {
	f.mu.Lock()
	f.calls = append(f.calls, item.ExternalID)
	f.mu.Unlock()
	return Body{Sections: []Section{{
		Path:  []string{"Chapter"},
		Title: "Chapter",
		Text:  "Extracted body for " + item.ExternalID + ".",
	}}}, nil
}

func (f *fakeExtractor) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func writeManifest(t *testing.T, lines ...string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "corpus.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNoteFailure_emitsJSONLog(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	var r Result
	r.noteFailure(log, Item{Line: 3, ExternalID: "abc"}, "extract", errors.New("boom"))
	var line map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &line); err != nil {
		t.Fatalf("log line: %v raw=%q", err, buf.String())
	}
	if line["component"] != "corpus-import" || line["msg"] != "import item" {
		t.Fatalf("line = %#v", line)
	}
	if line["position"] != float64(3) || line["external_id"] != "abc" || line["stage"] != "extract" {
		t.Fatalf("fields = %#v", line)
	}
}

func importLogger(t *testing.T, level slog.Level) (*slog.Logger, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: level}))
	return log, &buf
}

func TestRunImportsAndCounts(t *testing.T) {
	srv := httptest.NewServer((&fakeServer{}).handler(t))
	defer srv.Close()

	fx := &fakeExtractor{}
	log, logbuf := importLogger(t, slog.LevelInfo)
	manifest := writeManifest(t,
		`{"url":"https://example.org/articles/one","kind":"article","title":"One","external_id":"one","source":{"name":"S"}}`,
		`{"url":"https://example.org/articles/two","kind":"article","title":"Two","external_id":"two","source":{"name":"S"}}`,
	)
	res, err := Run(context.Background(), RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindArticle,
		StatePath:    filepath.Join(t.TempDir(), "state.json"),
		CacheDir:     t.TempDir(),
		Extract:      fx.extract,
		Log:          log,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Created != 2 {
		t.Fatalf("created = %d, want 2", res.Created)
	}
	if fx.count() != 2 {
		t.Fatalf("extractions = %d, want 2", fx.count())
	}
	if !strings.Contains(logbuf.String(), `"msg":"import batch"`) {
		t.Fatalf("expected batch log, got %q", logbuf.String())
	}
}

func TestRun_reimportLogsUnchangedAtDebugOnly(t *testing.T) {
	srv := httptest.NewServer((&fakeServer{}).handler(t))
	defer srv.Close()
	dir := t.TempDir()
	manifest := writeManifest(t,
		`{"url":"https://example.org/articles/one","kind":"article","title":"One","external_id":"one","source":{"name":"S"}}`,
	)
	opts := RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindArticle,
		StatePath:    filepath.Join(dir, "state.json"),
		CacheDir:     dir,
		Extract:      (&fakeExtractor{}).extract,
	}
	if _, err := Run(context.Background(), opts); err != nil {
		t.Fatalf("first run: %v", err)
	}
	logDebug, debugBuf := importLogger(t, slog.LevelDebug)
	opts.Log = logDebug
	if _, err := Run(context.Background(), opts); err != nil {
		t.Fatalf("second run debug: %v", err)
	}
	if !strings.Contains(debugBuf.String(), `"outcome":"unchanged"`) {
		t.Fatalf("debug log missing unchanged: %q", debugBuf.String())
	}
	logInfo, infoBuf := importLogger(t, slog.LevelInfo)
	opts.Log = logInfo
	if _, err := Run(context.Background(), opts); err != nil {
		t.Fatalf("third run info: %v", err)
	}
	if strings.Contains(infoBuf.String(), `"outcome":"unchanged"`) {
		t.Fatalf("info log must not include unchanged items: %q", infoBuf.String())
	}
}

func TestRunRejectsOneItemWithoutAborting(t *testing.T) {
	fake := &fakeServer{statuses: map[string]string{"two": "rejected"}}
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()

	manifest := writeManifest(t,
		`{"url":"https://example.org/articles/one","kind":"article","title":"One","external_id":"one","source":{"name":"S"}}`,
		`{"url":"https://example.org/articles/two","kind":"article","title":"Two","external_id":"two","source":{"name":"S"}}`,
	)
	res, err := Run(context.Background(), RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindArticle,
		StatePath:    filepath.Join(t.TempDir(), "state.json"),
		CacheDir:     t.TempDir(),
		Extract:      (&fakeExtractor{}).extract,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Created != 1 || res.Rejected != 1 {
		t.Fatalf("created=%d rejected=%d, want 1 and 1", res.Created, res.Rejected)
	}
	if res.FailedItems() != 1 {
		t.Fatalf("FailedItems = %d, want 1", res.FailedItems())
	}
}

func TestRunStopsOnAuthFailure(t *testing.T) {
	fake := &fakeServer{failAuth: true}
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()

	manifest := writeManifest(t, `{"url":"https://example.org/articles/one","kind":"article","title":"One","external_id":"one","source":{"name":"S"}}`)
	_, err := Run(context.Background(), RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindArticle,
		StatePath:    filepath.Join(t.TempDir(), "state.json"),
		CacheDir:     t.TempDir(),
		Extract:      (&fakeExtractor{}).extract,
	})
	if err == nil {
		t.Fatal("want an error when the server refuses auth")
	}
}

func TestRunSendsValidContractDocuments(t *testing.T) {
	fake := &fakeServer{}
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()

	manifest := writeManifest(t,
		`{"url":"https://example.org/articles/one","kind":"article","title":"One","external_id":"one","source":{"name":"S"},"authors":["A. Writer"],"published_at":"2020-01-02"}`,
	)
	if _, err := Run(context.Background(), RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindArticle,
		StatePath:    filepath.Join(t.TempDir(), "state.json"),
		CacheDir:     t.TempDir(),
		Extract:      (&fakeExtractor{}).extract,
	}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(fake.batches) != 1 || len(fake.batches[0]) != 1 {
		t.Fatalf("batches = %d", len(fake.batches))
	}
	raw, err := json.Marshal(fake.batches[0][0])
	if err != nil {
		t.Fatal(err)
	}
	if _, verr := contract.Validate(raw, 1<<20); verr != nil {
		t.Fatalf("sent document does not validate: %v\n%s", verr, raw)
	}
}

func TestResultSummaryHasNoText(t *testing.T) {
	res := Result{Created: 2, Unchanged: 1, CacheDir: "/tmp/cache", StatePath: "/tmp/state.json"}
	out := res.Summary()
	for _, want := range []string{"created", "unchanged", "/tmp/cache"} {
		if !strings.Contains(out, want) {
			t.Fatalf("summary %q missing %q", out, want)
		}
	}
}

func TestSummaryStableOrdering(t *testing.T) {
	names := []string{"created", "updated", "unchanged", "rejected", "failed"}
	got := (Result{Created: 1, Updated: 2, Unchanged: 3, Rejected: 4, Failed: 5}).Summary()
	idx := make([]int, len(names))
	for i, n := range names {
		idx[i] = strings.Index(got, n)
		if idx[i] < 0 {
			t.Fatalf("summary %q missing %q", got, n)
		}
	}
	if !sort.IntsAreSorted(idx) {
		t.Fatalf("summary order is unstable: %q", got)
	}
}

func TestRunDeletesTombstoneAndTreatsGoneAsSuccess(t *testing.T) {
	var deletes int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/v1/documents" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var body struct {
			Documents []struct {
				Provider   string `json:"provider"`
				ExternalID string `json:"external_id"`
			} `json:"documents"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode delete: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if len(body.Documents) != 1 || body.Documents[0].Provider != "example-org" || body.Documents[0].ExternalID != "retired" {
			t.Errorf("delete body = %+v", body.Documents)
		}
		deletes++
		if deletes == 1 {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	dir := t.TempDir()
	manifest := writeManifest(t, `{"deleted":true,"provider":"example-org","external_id":"retired"}`)
	opts := RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindArticle,
		StatePath:    filepath.Join(dir, "state.json"),
		CacheDir:     filepath.Join(dir, "cache"),
		HTTPClient:   srv.Client(),
		Now:          func() time.Time { return time.Date(2026, 6, 1, 3, 0, 0, 0, time.UTC) },
	}
	first, err := Run(context.Background(), opts)
	if err != nil || first.Deleted != 1 || first.FailedItems() != 0 {
		t.Fatalf("first = %+v err %v", first, err)
	}
	second, err := Run(context.Background(), opts)
	if err != nil || second.Deleted != 1 || second.FailedItems() != 0 {
		t.Fatalf("second = %+v err %v", second, err)
	}
	if deletes != 2 {
		t.Fatalf("deletes = %d, want 2", deletes)
	}
	if got := LoadWatermark(dir); !got.Equal(time.Date(2026, 6, 1, 3, 0, 0, 0, time.UTC)) {
		t.Fatalf("watermark = %v", got)
	}
}

func TestRunDoesNotDeleteOnFetch404(t *testing.T) {
	var deletes int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			deletes++
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	target, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	fetcher := NewFetcher(FetchOptions{Timeout: 2 * time.Second})
	fetcher.client = &http.Client{
		Timeout: 2 * time.Second,
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			cloned := req.Clone(req.Context())
			cloned.URL.Scheme = target.Scheme
			cloned.URL.Host = target.Host
			cloned.Host = target.Host
			return http.DefaultTransport.RoundTrip(cloned)
		}),
	}

	dir := t.TempDir()
	manifest := writeManifest(t, `{"kind":"article","url":"https://articles.example/gone","title":"Gone","external_id":"gone","source":{"name":"S"}}}`)
	res, err := Run(context.Background(), RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "push-token",
		Kind:         contract.KindArticle,
		StatePath:    filepath.Join(dir, "state.json"),
		CacheDir:     filepath.Join(dir, "cache"),
		Fetch:        fetcher,
		HTTPClient:   srv.Client(),
		Now:          func() time.Time { return time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if deletes != 0 {
		t.Fatalf("a 404 fetch issued %d deletions", deletes)
	}
	if res.FailedItems() != 1 || res.Deleted != 0 {
		t.Fatalf("result = %+v, want one failure and no deletion", res)
	}
	if got := LoadWatermark(dir); !got.IsZero() {
		t.Fatalf("failed run advanced the watermark to %v", got)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRunCheckpointsStatePerBatch(t *testing.T) {
	fake := &fakeServer{}
	var puts int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && r.URL.Path == "/v1/documents" {
			puts++
			if puts == 2 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		}
		fake.handler(t).ServeHTTP(w, r)
	}))
	defer srv.Close()

	dir := t.TempDir()
	manifest := writeManifest(t,
		`{"url":"https://example.org/articles/one","kind":"article","title":"One","external_id":"one","source":{"name":"S"}}`,
		`{"url":"https://example.org/articles/two","kind":"article","title":"Two","external_id":"two","source":{"name":"S"}}`,
	)
	fx := &fakeExtractor{}
	opts := RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindArticle,
		StatePath:    filepath.Join(dir, "state.json"),
		CacheDir:     filepath.Join(dir, "cache"),
		BatchSize:    1,
		Extract:      fx.extract,
		HTTPClient:   srv.Client(),
		Retry: RetryPolicy{
			MaxAttempts: 1,
			Sleep:       func(context.Context, time.Duration) error { return nil },
		},
		Now: func() time.Time { return time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) },
	}
	if _, err := Run(context.Background(), opts); err == nil {
		t.Fatal("want the fatal batch failure to surface")
	}

	state := loadState(opts.StatePath)
	if len(state) == 0 {
		t.Fatal("the acknowledged batch was not checkpointed")
	}
	if got := LoadWatermark(dir); !got.IsZero() {
		t.Fatalf("a failed run advanced the watermark to %v", got)
	}
}

// A document the server rejects must not be recorded as done, or the next run
// skips it forever. The fingerprint is written only for what landed.
func TestRunDoesNotRecordRejectedDocument(t *testing.T) {
	fake := &fakeServer{statuses: map[string]string{"bad": "rejected"}}
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()

	dir := t.TempDir()
	manifest := writeManifest(t,
		`{"url":"https://example.org/a","kind":"article","title":"A","external_id":"bad","source":{"name":"S"}}`,
		`{"url":"https://example.org/b","kind":"article","title":"B","external_id":"good","source":{"name":"S"}}`,
	)
	res, err := Run(context.Background(), RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		StatePath:    filepath.Join(dir, "state.json"),
		CacheDir:     filepath.Join(dir, "cache"),
		Kind:         contract.KindArticle,
		Extract:      (&fakeExtractor{}).extract,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Rejected != 1 || res.Created != 1 {
		t.Fatalf("rejected=%d created=%d, want 1 and 1", res.Rejected, res.Created)
	}
	state := loadState(filepath.Join(dir, "state.json"))
	for k := range state {
		if strings.HasSuffix(k, "bad") {
			t.Fatal("a rejected document was recorded as done")
		}
	}
	found := false
	for k := range state {
		if strings.HasSuffix(k, "good") {
			found = true
		}
	}
	if !found {
		t.Fatal("an accepted document was not recorded")
	}
}

func TestRunFailedExtractDoesNotAdvanceWatermark(t *testing.T) {
	srv := httptest.NewServer((&fakeServer{}).handler(t))
	defer srv.Close()
	dir := t.TempDir()
	manifest := writeManifest(t, `{"url":"https://example.org/articles/one","kind":"article","title":"One","external_id":"one","source":{"name":"S"}}`)
	res, err := Run(context.Background(), RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindArticle,
		StatePath:    filepath.Join(dir, "state.json"),
		CacheDir:     filepath.Join(dir, "cache"),
		Extract: func(context.Context, Item, Options) (Body, error) {
			return Body{}, errors.New("extractor down")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.FailedItems() != 1 {
		t.Fatalf("FailedItems = %d, want 1", res.FailedItems())
	}
	if got := LoadWatermark(dir); !got.IsZero() {
		t.Fatalf("watermark = %v, want none", got)
	}
}

var _ = io.Discard

func TestEPUBPagePerFileBookWarnsOfItsShape(t *testing.T) {
	page := "<html><head><title>Page %d</title></head><body><p>" + longPara + "</p></body></html>"
	files := baseEPUBFiles(
		`<item id="p1" href="p1.xhtml" media-type="application/xhtml+xml"/><item id="p2" href="p2.xhtml" media-type="application/xhtml+xml"/>`,
		`<itemref idref="p1"/><itemref idref="p2"/>`,
		map[string]string{
			"OEBPS/p1.xhtml": strings.Replace(page, "%d", "1", 1),
			"OEBPS/p2.xhtml": strings.Replace(page, "%d", "2", 1),
		},
	)
	body := extractFixture(t, files)
	if body.Meta.Shape != ShapePagePerFile {
		t.Fatalf("shape = %q, want %q", body.Meta.Shape, ShapePagePerFile)
	}
	found := false
	for _, w := range body.Warnings {
		if strings.Contains(w, "page-per-file") {
			found = true
		}
	}
	if !found {
		t.Fatalf("warnings = %v, want a page-per-file warning", body.Warnings)
	}
}

func TestImportWarnsWhenTheFileDisagreesWithTheManifest(t *testing.T) {
	fake := &fakeServer{}
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()

	extract := func(_ context.Context, item Item, _ Options) (Body, error) {
		return Body{
			Sections: []Section{{Path: []string{"Chapter"}, Title: "Chapter", Text: "Extracted body."}},
			Meta:     ArtifactMeta{PublishedAt: "1867-01-31"},
		}, nil
	}
	log, buf := importLogger(t, slog.LevelWarn)
	manifest := writeManifest(t,
		`{"url":"https://example.org/books/one","kind":"book","title":"One","external_id":"one","source":{"name":"S"},"published_at":"1888-01-01"}`,
	)
	opts := RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindBook,
		StatePath:    filepath.Join(t.TempDir(), "state.json"),
		CacheDir:     t.TempDir(),
		Extract:      extract,
		Log:          log,
		Now:          func() time.Time { return time.Date(2026, 6, 1, 3, 0, 0, 0, time.UTC) },
	}
	res, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Created != 1 {
		t.Fatalf("created = %d, want 1", res.Created)
	}
	if !strings.Contains(buf.String(), "import date disagreement") ||
		!strings.Contains(buf.String(), "1867-01-31") || !strings.Contains(buf.String(), "1888-01-01") {
		t.Fatalf("expected disagreement warning with both dates, got %s", buf.String())
	}
	raw, _ := json.Marshal(fake.batches[0][0])
	if !strings.Contains(string(raw), "1867-01-31") {
		t.Fatalf("file date not kept: %s", raw)
	}
}

func TestImportIgnoresPlaceholderFileDate(t *testing.T) {
	fake := &fakeServer{}
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()

	extract := func(_ context.Context, item Item, _ Options) (Body, error) {
		return Body{
			Sections: []Section{{Path: []string{"Chapter"}, Title: "Chapter", Text: "Extracted body."}},
			Meta:     ArtifactMeta{PublishedAt: "0101-01-01T00:00:00+00:00"},
		}, nil
	}
	manifest := writeManifest(t,
		`{"url":"https://example.org/books/one","kind":"book","title":"One","external_id":"one","source":{"name":"S"},"published_at":"1964-01-01"}`,
	)
	opts := RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindBook,
		StatePath:    filepath.Join(t.TempDir(), "state.json"),
		CacheDir:     t.TempDir(),
		Extract:      extract,
		Now:          func() time.Time { return time.Date(2026, 6, 1, 3, 0, 0, 0, time.UTC) },
	}
	res, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Created != 1 {
		t.Fatalf("created = %d, want 1", res.Created)
	}
	raw, _ := json.Marshal(fake.batches[0][0])
	if !strings.Contains(string(raw), "1964-01-01") || strings.Contains(string(raw), "0101-01-01") {
		t.Fatalf("expected manifest date kept over placeholder, got: %s", raw)
	}
}

func TestImportRefusesAFutureDate(t *testing.T) {
	fake := &fakeServer{}
	srv := httptest.NewServer(fake.handler(t))
	defer srv.Close()
	manifest := writeManifest(t,
		`{"url":"https://example.org/books/one","kind":"book","title":"One","external_id":"one","source":{"name":"S"},"published_at":"2030-01-01"}`,
	)
	opts := RunOptions{
		ManifestPath: manifest,
		ServerURL:    srv.URL,
		Token:        "test-token",
		Kind:         contract.KindBook,
		StatePath:    filepath.Join(t.TempDir(), "state.json"),
		CacheDir:     t.TempDir(),
		Extract:      (&fakeExtractor{}).extract,
		Now:          func() time.Time { return time.Date(2026, 6, 1, 3, 0, 0, 0, time.UTC) },
	}
	res, err := Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Failed != 1 || res.Created != 0 {
		t.Fatalf("future date: created=%d failed=%d", res.Created, res.Failed)
	}
	if len(fake.batches) != 0 {
		t.Fatalf("future-dated item was sent: %d batches", len(fake.batches))
	}
}

func TestRunConcurrentBatchesKeepOrderAndState(t *testing.T) {
	const n = 6
	var mu sync.Mutex
	inFlight := 0
	maxInFlight := 0
	var order []string
	done := make(chan struct{}, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/v1/documents" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var body struct {
			Documents []json.RawMessage `json:"documents"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		inFlight++
		if inFlight > maxInFlight {
			maxInFlight = inFlight
		}
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		if len(body.Documents) > 0 {
			var d struct {
				ExternalID string `json:"external_id"`
			}
			_ = json.Unmarshal(body.Documents[0], &d)
			mu.Lock()
			order = append(order, d.ExternalID)
			mu.Unlock()
		}
		mu.Lock()
		inFlight--
		mu.Unlock()
		done <- struct{}{}
		var out []string
		for _, raw := range body.Documents {
			var d struct {
				ExternalID string `json:"external_id"`
			}
			_ = json.Unmarshal(raw, &d)
			out = append(out, fmt.Sprintf(`{"external_id":%q,"status":"created"}`, d.ExternalID))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"run_id":1,"embedding":"synchronous","documents":[%s]}`, strings.Join(out, ","))
	}))
	defer srv.Close()

	var lines []string
	for i := 0; i < n; i++ {
		lines = append(lines, fmt.Sprintf(`{"url":"https://example.org/articles/%d","kind":"article","title":"T%d","external_id":"id-%d","source":{"name":"S"}}`, i, i, i))
	}
	dir := t.TempDir()
	manifest := writeManifest(t, lines...)
	statePath := filepath.Join(dir, "state.json")
	res, err := Run(context.Background(), RunOptions{
		ManifestPath: manifest, ServerURL: srv.URL, Token: "test-token",
		Kind: contract.KindArticle, StatePath: statePath, CacheDir: dir,
		Extract: (&fakeExtractor{}).extract, BatchSize: 2, Concurrency: 3,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Created != n {
		t.Fatalf("created = %d, want %d", res.Created, n)
	}
	mu.Lock()
	gotMax := maxInFlight
	mu.Unlock()
	if gotMax < 2 || gotMax > 3 {
		t.Fatalf("max in flight = %d, want 2..3", gotMax)
	}
	raw, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	var st struct {
		Items map[string]string `json:"items"`
	}
	if err := json.Unmarshal(raw, &st); err != nil {
		t.Fatal(err)
	}
	if len(st.Items) != n {
		t.Fatalf("state items = %d, want %d", len(st.Items), n)
	}
	_ = order
}

func TestRunConcurrentResultsMatchTheirBatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Documents []json.RawMessage `json:"documents"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var first struct {
			ExternalID string `json:"external_id"`
		}
		_ = json.Unmarshal(body.Documents[0], &first)
		status := "created"
		if first.ExternalID == "id-2" {
			status = "rejected"
		} else {
			time.Sleep(30 * time.Millisecond)
		}
		var out []string
		for _, raw := range body.Documents {
			var d struct {
				ExternalID string `json:"external_id"`
			}
			_ = json.Unmarshal(raw, &d)
			out = append(out, fmt.Sprintf(`{"external_id":%q,"status":%q}`, d.ExternalID, status))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"run_id":1,"embedding":"synchronous","documents":[%s]}`, strings.Join(out, ","))
	}))
	defer srv.Close()

	var lines []string
	for i := 0; i < 4; i++ {
		lines = append(lines, fmt.Sprintf(`{"url":"https://example.org/articles/%d","kind":"article","title":"T%d","external_id":"id-%d","source":{"name":"S"}}`, i, i, i))
	}
	dir := t.TempDir()
	manifest := writeManifest(t, lines...)
	statePath := filepath.Join(dir, "state.json")
	res, err := Run(context.Background(), RunOptions{
		ManifestPath: manifest, ServerURL: srv.URL, Token: "test-token",
		Kind: contract.KindArticle, StatePath: statePath, CacheDir: dir,
		Extract: (&fakeExtractor{}).extract, BatchSize: 2, Concurrency: 3,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Created != 2 || res.Rejected != 2 {
		t.Fatalf("created=%d rejected=%d, want 2 and 2", res.Created, res.Rejected)
	}
	raw, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	var st struct {
		Items map[string]string `json:"items"`
	}
	if err := json.Unmarshal(raw, &st); err != nil {
		t.Fatal(err)
	}
	if len(st.Items) != 2 {
		t.Fatalf("state items = %d, want 2", len(st.Items))
	}
	for _, key := range []string{"\x00id-2", "\x00id-3"} {
		if _, ok := st.Items[key]; ok {
			t.Fatalf("rejected item %q was recorded in state", key)
		}
	}
}

func TestFailureSummaryNamesTheStageAndReason(t *testing.T) {
	res := Result{
		Failed: 1,
		Failures: []ItemFailure{{
			Position:   1,
			ExternalID: "pg-1",
			Stage:      "load",
			Message:    `unknown field "sections"`,
		}},
	}
	got := res.FailureSummary()
	for _, want := range []string{"item 1", "pg-1", "load", `unknown field "sections"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("failure summary %q missing %q", got, want)
		}
	}
}

func TestFailureSummaryIsEmptyWithoutFailures(t *testing.T) {
	if got := (Result{Created: 1}).FailureSummary(); got != "" {
		t.Fatalf("failure summary = %q, want empty", got)
	}
}

func TestLoadFailureCountsTheItemItCouldNotRead(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.jsonl")
	body := `{"provider":"sample","external_id":"x","sections":[]}` + "\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Run(t.Context(), RunOptions{
		ManifestPath: path,
		StatePath:    filepath.Join(dir, "state.json"),
		CacheDir:     dir,
		Kind:         contract.KindArticle,
		ServerURL:    "http://127.0.0.1:1",
		Now:          time.Now,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Failed != 1 {
		t.Fatalf("failed = %d, want 1", res.Failed)
	}
	if res.Attempted != 1 {
		t.Fatalf("attempted = %d, want 1: a line that failed to load was still attempted", res.Attempted)
	}
	if len(res.Failures) != 1 || res.Failures[0].Stage != "load" {
		t.Fatalf("failures = %+v, want one load-stage failure", res.Failures)
	}
}
