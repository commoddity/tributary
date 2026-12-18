package search

import "testing"

func TestPageParagraphStarts(t *testing.T) {
	starts := []int{0, 10, 25, 40}
	got := pageParagraphStarts(starts, 10, 20)
	if len(got) != 2 || got[0] != 0 || got[1] != 15 {
		t.Fatalf("got=%v", got)
	}
	if got := pageParagraphStarts(starts, 30, 5); got != nil {
		t.Fatalf("expected nil for page without boundaries, got %v", got)
	}
}

func TestPageParagraphStartsPrependsZero(t *testing.T) {
	got := pageParagraphStarts([]int{5, 20}, 10, 20)
	if len(got) != 2 || got[0] != 0 || got[1] != 10 {
		t.Fatalf("got=%v", got)
	}
}
