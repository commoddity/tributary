package clarify

import "testing"

func TestShiftNumbersRenumbersProse(t *testing.T) {
	if got := shiftNumbers("See [1] and [3].", 4); got != "See [5] and [7]." {
		t.Fatalf("got %q", got)
	}
	if got := shiftNumbers("See [1].", 0); got != "See [1]." {
		t.Fatalf("zero offset changed the text: %q", got)
	}
	if got := shiftNumbers("a [note] and [12]", 2); got != "a [note] and [14]" {
		t.Fatalf("got %q", got)
	}
}
