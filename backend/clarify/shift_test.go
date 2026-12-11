package clarify

import "testing"

// TestShiftNumbersRenumbersProse pins conversation-wide numbering: the model writes
// slots 1..n for this answer, and the reader expects [4] to keep meaning the passage it
// meant earlier in the thread.
//
// The shift happens on the whole verified answer before it is chunked, which is why a
// marker split across two tokens cannot arrive with a stale number.
func TestShiftNumbersRenumbersProse(t *testing.T) {
	if got := shiftNumbers("See [1] and [3].", 4); got != "See [5] and [7]." {
		t.Fatalf("got %q", got)
	}
	// Offset zero is the first answer: pass it through untouched.
	if got := shiftNumbers("See [1].", 0); got != "See [1]." {
		t.Fatalf("zero offset changed the text: %q", got)
	}
	// A bracket that is not a marker is left alone.
	if got := shiftNumbers("a [note] and [12]", 2); got != "a [note] and [14]" {
		t.Fatalf("got %q", got)
	}
}
