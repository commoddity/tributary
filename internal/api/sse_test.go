package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// flusherRecorder is a writer that records each flush, so a test can tell a
// flushed event from one still sitting in a buffer.
type flusherRecorder struct {
	*httptest.ResponseRecorder
	flushes int
}

func (f *flusherRecorder) Flush() { f.flushes++ }

// unwrappable is the access-log wrapper's shape: it embeds a ResponseWriter and
// deliberately does not re-export Flush. A wrapper like this is what made every
// research progress event invisible: the type assertion to http.Flusher failed,
// the writer fell back to a no-op, and nothing reached the browser until the
// handler returned.
type unwrappable struct {
	http.ResponseWriter
}

func (u *unwrappable) Unwrap() http.ResponseWriter { return u.ResponseWriter }

// TestSSEWriterFlushesThroughAWrapper pins the bug that hid all research
// progress: events must be on the wire as they are written, not at close.
func TestSSEWriterFlushesThroughAWrapper(t *testing.T) {
	rec := &flusherRecorder{ResponseRecorder: httptest.NewRecorder()}
	wrapped := &unwrappable{ResponseWriter: rec}
	sw, err := newSSEWriter(wrapped, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer sw.close()
	if err := sw.WriteEvent("status", map[string]string{"state": "harvesting"}); err != nil {
		t.Fatal(err)
	}
	if rec.flushes == 0 {
		t.Fatal("the event was written but never flushed: a wrapped writer swallowed the flush")
	}
	if !strings.Contains(rec.Body.String(), "event: status") {
		t.Fatalf("body = %q", rec.Body.String())
	}
}

// TestSSEWriterFlushesEachEvent checks the count, not just the presence: a
// stream that only flushes at the end is indistinguishable from a stalled one.
func TestSSEWriterFlushesEachEvent(t *testing.T) {
	rec := &flusherRecorder{ResponseRecorder: httptest.NewRecorder()}
	sw, err := newSSEWriter(rec, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer sw.close()
	for _, state := range []string{"harvesting", "writing"} {
		if err := sw.WriteEvent("status", map[string]string{"state": state}); err != nil {
			t.Fatal(err)
		}
	}
	if rec.flushes < 2 {
		t.Fatalf("flushes = %d, want one per event", rec.flushes)
	}
	if got := bytes.Count(rec.Body.Bytes(), []byte("event: status")); got != 2 {
		t.Fatalf("events = %d", got)
	}
}
