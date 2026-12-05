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

// TestOffsetMarkersRenumbersProse pins conversation-wide numbering: the model
// writes slots 1..n for this answer, and the reader expects [4] to keep meaning
// the passage it meant earlier in the thread.
func TestOffsetMarkersRenumbersProse(t *testing.T) {
	if got := offsetMarkers("See [1] and [3].", 4); got != "See [5] and [7]." {
		t.Fatalf("got %q", got)
	}
	// Offset zero is the first answer: pass it through untouched.
	if got := offsetMarkers("See [1].", 0); got != "See [1]." {
		t.Fatalf("zero offset changed the text: %q", got)
	}
	// A bracket that is not a marker is left alone.
	if got := offsetMarkers("a [note] and [12]", 2); got != "a [note] and [14]" {
		t.Fatalf("got %q", got)
	}
}

// TestOffsetStreamingTokenHoldsASplitMarker is the case a naive per-token
// rewrite gets wrong: a marker can arrive in pieces, and renumbering a partial
// one would emit "[1" and then have to correct it.
func TestOffsetStreamingTokenHoldsASplitMarker(t *testing.T) {
	show, hold := offsetStreamingToken("The river rose [1", 5)
	if hold != "[1" {
		t.Fatalf("hold = %q, want the incomplete marker", hold)
	}
	if strings.Contains(show, "[") {
		t.Fatalf("show = %q, leaked a partial marker", show)
	}
	// The next token completes it, and the joined text renumbers correctly.
	show2, hold2 := offsetStreamingToken(hold+"2]", 5)
	if show2 != "[17]" || hold2 != "" {
		t.Fatalf("show2 = %q hold2 = %q", show2, hold2)
	}
}

// TestOffsetStreamingTokenHoldsOnlyTheOpenBracket keeps a lone "[" that may
// begin a marker, which is the same hazard one token earlier.
func TestOffsetStreamingTokenHoldsOnlyTheOpenBracket(t *testing.T) {
	show, hold := offsetStreamingToken("done [", 3)
	if show != "done " || hold != "[" {
		t.Fatalf("show = %q hold = %q", show, hold)
	}
}
