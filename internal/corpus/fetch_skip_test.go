package corpus

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetcherSkipsHostAfterRepeatedFailures(t *testing.T) {
	f := NewFetcher(FetchOptions{Timeout: 2 * time.Second, MaxHostFailures: 2})
	report := ""
	for i := 1; i <= 4; i++ {
		hit := f.noteFailure("dead.example")
		report += fmt.Sprintf("attempt %d -> skipped=%v\n", i, hit)
	}
	if !strings.Contains(report, "attempt 2 -> skipped=true") {
		t.Fatalf("host should be skipped at attempt 2:\n%s", report)
	}
	if !f.skipped("dead.example") {
		t.Fatal("host should report skipped")
	}
	if f.skipped("alive.example") {
		t.Fatal("an unrelated host must not be skipped")
	}
}

// A host that answers, even with an error status, is reachable: only a transport
// failure counts toward skipping.
func TestFetcherDoesNotSkipOnHTTPStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer srv.Close()

	f := NewFetcher(FetchOptions{Timeout: 2 * time.Second, MaxHostFailures: 1})
	if _, err := f.Get(context.Background(), srv.URL, 1<<20); err == nil {
		t.Fatal("want a fetch error for a 404")
	}
	if f.skipped(strings.TrimPrefix(srv.URL, "http://")) {
		t.Fatal("a 404 must not cause a host to be skipped")
	}
}

// A success clears the count, so a transient blip does not accumulate.
func TestFetcherSuccessResetsFailures(t *testing.T) {
	f := NewFetcher(FetchOptions{Timeout: 2 * time.Second, MaxHostFailures: 3})
	f.noteFailure("flaky.example")
	f.noteFailure("flaky.example")
	f.noteSuccess("flaky.example")
	if f.skipped("flaky.example") {
		t.Fatal("a success should clear the failure count")
	}
}
