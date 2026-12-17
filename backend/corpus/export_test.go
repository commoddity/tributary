package corpus

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/contract"
)

// exportServer serves a paginated export in the documented shape. It honours the
// caller's limit, as the contract requires, so a bounded walk is testable.
func exportServer(t *testing.T, pageSize int, total int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		size := pageSize
		if l := r.URL.Query().Get("limit"); l != "" {
			var got int
			if _, err := fmt.Sscanf(l, "%d", &got); err != nil || got < 1 {
				t.Errorf("limit = %q, want a positive integer", l)
			} else if got > 500 {
				t.Errorf("limit = %d exceeds the contract maximum of 500", got)
			} else {
				size = got
			}
		}
		start := 0
		if c := r.URL.Query().Get("cursor"); c != "" {
			if _, err := fmt.Sscanf(c, "%d", &start); err != nil {
				t.Fatalf("bad cursor %q", c)
			}
		}
		end := start + size
		if end > total {
			end = total
		}
		docs := make([]string, 0, end-start)
		for i := start; i < end; i++ {
			docs = append(docs, fmt.Sprintf(
				`{"url":"https://example.org/articles/%d","kind":"article","title":"Item %d","external_id":"item-%d","source":{"name":"Example Gazette"},"updated_at":"2026-12-03T10:00:00Z"}`, i, i, i))
		}
		next := "null"
		if end < total {
			next = fmt.Sprintf("%q", fmt.Sprint(end))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"items":[%s],"next_cursor":%s,"total":%d}`,
			joinStrings(docs, ","), next, total)
	}))
}

func joinStrings(in []string, sep string) string {
	out := ""
	for i, s := range in {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}

func TestWalkExportFollowsCursor(t *testing.T) {
	srv := exportServer(t, 2, 5)
	defer srv.Close()

	walked, err := walkExport(context.Background(), RunOptions{
		ExportURL:      srv.URL,
		Token:          "test-token",
		ExportToken:    "test-token",
		HTTPClient:     &http.Client{Timeout: 5 * time.Second},
		ExportPageSize: 2,
	})
	if err != nil {
		t.Fatalf("walkExport: %v", err)
	}
	if len(walked.Errors) != 0 {
		t.Fatalf("unexpected item errors: %v", walked.Errors)
	}
	if len(walked.Items) != 5 {
		t.Fatalf("items = %d, want 5 across pages", len(walked.Items))
	}
	if walked.Items[0].ExternalID == walked.Items[4].ExternalID {
		t.Fatal("pages were not appended; every item looks the same")
	}
}

// A bounded walk must take exactly N items and hand back a cursor the next batch
// can resume from, without skipping or repeating.
func TestWalkExportResumesFromCursor(t *testing.T) {
	srv := exportServer(t, 2, 7)
	defer srv.Close()

	seen := map[string]bool{}
	cursor := ""
	for batch := 0; batch < 10; batch++ {
		walked, err := walkExport(context.Background(), RunOptions{
			ExportURL:      srv.URL,
			Token:          "test-token",
			ExportToken:    "test-token",
			HTTPClient:     &http.Client{Timeout: 5 * time.Second},
			ExportPageSize: 2,
			MaxItems:       3,
			ResumeCursor:   cursor,
		})
		if err != nil {
			t.Fatalf("batch %d: %v", batch, err)
		}
		if len(walked.Items) > 3 {
			t.Fatalf("batch %d took %d items, want at most 3", batch, len(walked.Items))
		}
		for _, it := range walked.Items {
			if seen[it.ExternalID] {
				t.Fatalf("batch %d repeated %s", batch, it.ExternalID)
			}
			seen[it.ExternalID] = true
		}
		if walked.NextCursor == "" {
			return
		}
		if walked.NextCursor == cursor {
			t.Fatal("cursor did not advance between batches")
		}
		cursor = walked.NextCursor
	}
	t.Fatalf("batched walk did not finish: saw %d of 7", len(seen))
}

// An unbounded walk still reads to the end in one pass.
func TestWalkExportUnboundedReadsEverything(t *testing.T) {
	srv := exportServer(t, 3, 7)
	defer srv.Close()
	walked, err := walkExport(context.Background(), RunOptions{
		ExportURL:      srv.URL,
		Token:          "test-token",
		ExportToken:    "test-token",
		HTTPClient:     &http.Client{Timeout: 5 * time.Second},
		ExportPageSize: 3,
	})
	if err != nil {
		t.Fatalf("walkExport: %v", err)
	}
	if len(walked.Items) != 7 || walked.Truncated {
		t.Fatalf("items=%d truncated=%v, want 7 and false", len(walked.Items), walked.Truncated)
	}
}

func TestCursorRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if got := LoadCursor(dir); got != "" {
		t.Fatalf("a fresh directory has no cursor, got %q", got)
	}
	if err := saveCursor(dir, "abc"); err != nil {
		t.Fatalf("saveCursor: %v", err)
	}
	if got := LoadCursor(dir); got != "abc" {
		t.Fatalf("cursor = %q, want abc", got)
	}
	if err := saveCursor(dir, ""); err != nil {
		t.Fatalf("saveCursor: %v", err)
	}
	if got := LoadCursor(dir); got != "" {
		t.Fatalf("cursor = %q, want empty", got)
	}
}

func TestWalkExportAuthFailureIsFatal(t *testing.T) {
	srv := exportServer(t, 2, 4)
	defer srv.Close()

	_, err := walkExport(context.Background(), RunOptions{
		ExportURL:   srv.URL,
		Token:       "wrong-token",
		ExportToken: "wrong-token",
		HTTPClient:  &http.Client{Timeout: 5 * time.Second},
	})
	if err == nil {
		t.Fatal("want a fatal error when the export refuses the token")
	}
}

func TestWalkExportRejectsMissingKind(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"items":[{"url":"https://example.org/a"}],"next_cursor":null}`)
	}))
	defer srv.Close()

	walked, err := walkExport(context.Background(), RunOptions{
		ExportURL:   srv.URL,
		Token:       "t",
		ExportToken: "t",
		HTTPClient:  &http.Client{Timeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatalf("walkExport: %v", err)
	}
	if len(walked.Items) != 0 || len(walked.Errors) != 1 {
		t.Fatalf("items=%d errs=%d, want 0 and 1", len(walked.Items), len(walked.Errors))
	}
}

// The window and single-item filters are query parameters, not client-side
// filtering: the export decides what matches.
func TestExportURLForSendsFilters(t *testing.T) {
	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	until := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	got, err := exportURLFor(RunOptions{
		ExportURL:  "https://example.org/export/items?kind=article",
		Since:      since,
		Until:      until,
		ExternalID: " 48213 ",
	}, "abc", 50)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	for k, want := range map[string]string{
		"limit":       "50",
		"cursor":      "abc",
		"since":       "2026-12-01T00:00:00Z",
		"until":       "2026-12-02T00:00:00Z",
		"external_id": "48213",
		"kind":        "article",
	} {
		if got := q.Get(k); got != want {
			t.Fatalf("%s = %q, want %q", k, got, want)
		}
	}
}

func TestExportURLForOmitsEmptyFilters(t *testing.T) {
	got, err := exportURLFor(RunOptions{ExportURL: "https://example.org/export/items"}, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(got)
	for _, k := range []string{"since", "until", "external_id", "cursor"} {
		if u.Query().Has(k) {
			t.Fatalf("%s should be absent, got %q", k, u.Query().Get(k))
		}
	}
}

// A 429 with Retry-After is retried inside the run; the alternative is losing a
// whole window to one blip.
func TestWalkExportRetries429(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"items":[{"url":"https://example.org/a","kind":"article","title":"A","external_id":"a","source":{"name":"S"}}],"next_cursor":null}`)
	}))
	defer srv.Close()

	walked, err := walkExport(context.Background(), RunOptions{
		ExportURL:   srv.URL,
		Token:       "t",
		ExportToken: "t",
		HTTPClient:  srv.Client(),
		Retry: RetryPolicy{
			MaxAttempts: 3,
			BaseDelay:   time.Millisecond,
			Sleep:       func(context.Context, time.Duration) error { return nil },
		},
	})
	if err != nil {
		t.Fatalf("walkExport: %v", err)
	}
	if len(walked.Errors) != 0 {
		t.Fatalf("errors = %v", walked.Errors)
	}
	if len(walked.Items) != 1 || calls != 2 {
		t.Fatalf("items=%d calls=%d, want 1 and 2", len(walked.Items), calls)
	}
}

// A kind-scoped run asks the export for only that kind, and still refuses any
// item that comes back with a different one.
func TestExportURLForSendsKind(t *testing.T) {
	got, err := exportURLFor(RunOptions{
		ExportURL: "https://example.org/export/items",
		Kind:      contract.KindBook,
	}, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(got)
	if got := u.Query().Get("kind"); got != "book" {
		t.Fatalf("kind = %q, want book", got)
	}
}

// A single-item request must stop after one page even if the export offers a
// cursor, because a filter for one id cannot have a second page.
func TestWalkExportStopsAfterOnePageForExternalID(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"items":[{"url":"https://example.org/a","kind":"article","title":"A","external_id":"a","source":{"name":"S"}}],"next_cursor":"more"}`)
	}))
	defer srv.Close()

	walked, err := walkExport(context.Background(), RunOptions{
		ExportURL:   srv.URL,
		Token:       "t",
		ExportToken: "t",
		ExternalID:  "a",
		HTTPClient:  srv.Client(),
	})
	if err != nil {
		t.Fatalf("walkExport: %v", err)
	}
	if len(walked.Items) != 1 || calls != 1 {
		t.Fatalf("items=%d calls=%d, want 1 and 1", len(walked.Items), calls)
	}
}

func TestWalkExportExternalIDIgnoresResumeCursor(t *testing.T) {
	var gotCursor string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCursor = r.URL.Query().Get("cursor")
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"items":[{"url":"https://example.org/a","kind":"article","title":"A","external_id":"a","source":{"name":"S"}}],"next_cursor":null}`)
	}))
	defer srv.Close()

	_, err := walkExport(context.Background(), RunOptions{
		ExportURL:    srv.URL,
		Token:        "t",
		ExportToken:  "t",
		ExternalID:   "a",
		ResumeCursor: "some-saved-cursor",
		HTTPClient:   srv.Client(),
	})
	if err != nil {
		t.Fatalf("walkExport: %v", err)
	}
	if gotCursor != "" {
		t.Fatalf("cursor = %q, want none for an external-id request", gotCursor)
	}
}
