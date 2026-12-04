package corpus

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// exportServer serves two pages of the documented export shape.
func exportServer(t *testing.T, pageSize int, total int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Query().Get("limit") != "" && r.URL.Query().Get("limit") != fmt.Sprint(pageSize) {
			t.Errorf("limit = %q, want %d", r.URL.Query().Get("limit"), pageSize)
		}
		start := 0
		if c := r.URL.Query().Get("cursor"); c != "" {
			if _, err := fmt.Sscanf(c, "%d", &start); err != nil {
				t.Fatalf("bad cursor %q", c)
			}
		}
		end := start + pageSize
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

	items, errs, err := walkExport(context.Background(), RunOptions{
		ExportURL:      srv.URL,
		Token:          "test-token",
		HTTPClient:     &http.Client{Timeout: 5 * time.Second},
		ExportPageSize: 2,
	})
	if err != nil {
		t.Fatalf("walkExport: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("unexpected item errors: %v", errs)
	}
	if len(items) != 5 {
		t.Fatalf("items = %d, want 5 across pages", len(items))
	}
	if items[0].ExternalID == items[4].ExternalID {
		t.Fatal("pages were not appended; every item looks the same")
	}
}

func TestWalkExportAuthFailureIsFatal(t *testing.T) {
	srv := exportServer(t, 2, 4)
	defer srv.Close()

	_, _, err := walkExport(context.Background(), RunOptions{
		ExportURL:  srv.URL,
		Token:      "wrong-token",
		HTTPClient: &http.Client{Timeout: 5 * time.Second},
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

	items, errs, err := walkExport(context.Background(), RunOptions{
		ExportURL:  srv.URL,
		Token:      "t",
		HTTPClient: &http.Client{Timeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatalf("walkExport: %v", err)
	}
	if len(items) != 0 || len(errs) != 1 {
		t.Fatalf("items=%d errs=%d, want 0 and 1", len(items), len(errs))
	}
}
