package api

import "testing"

func TestClipParagraphStarts(t *testing.T) {
	got := clipParagraphStarts([]int{0, 5, 12}, 20)
	if got == nil || len(*got) != 3 {
		t.Fatalf("got=%v", got)
	}
	if x := clipParagraphStarts([]int{0, 25}, 20); x != nil {
		t.Fatalf("expected nil when offset past body, got %v", *x)
	}
	if x := clipParagraphStarts([]int{5, 10}, 20); x != nil {
		t.Fatalf("expected nil when first offset is not 0, got %v", *x)
	}
	if x := clipParagraphStarts([]int{0}, 20); x != nil {
		t.Fatalf("expected nil for single boundary, got %v", *x)
	}
	if x := clipParagraphStarts(nil, 20); x != nil {
		t.Fatalf("expected nil for empty starts, got %v", *x)
	}
}

func TestRebaseParagraphStarts(t *testing.T) {
	got := rebaseParagraphStarts("one two three four", "two three four", []int{0, 8})
	if len(got) != 2 || got[0] != 0 || got[1] != 4 {
		t.Fatalf("got=%v", got)
	}
	if got := rebaseParagraphStarts("one two three four", "one two three four", []int{0, 8}); len(got) != 2 || got[1] != 8 {
		t.Fatalf("got=%v", got)
	}
	if got := rebaseParagraphStarts("one two three four", "two three four", []int{0}); len(got) != 1 || got[0] != 0 {
		t.Fatalf("got=%v", got)
	}
}

func TestRebaseHeadingStartsDoesNotInventOffsetZero(t *testing.T) {
	got := rebaseHeadingStarts("one two three four", "two three four", []int{0})
	if len(got) != 0 {
		t.Fatalf("got=%v, want no heading when the offset-0 heading was clipped off the page", got)
	}
	got = rebaseHeadingStarts("one two three four", "two three four", []int{8})
	if len(got) != 1 || got[0] != 4 {
		t.Fatalf("got=%v, want heading shifted to 4", got)
	}
}
