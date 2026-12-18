package contract

import (
	"reflect"
	"testing"
)

func TestParagraphStartsFromParagraphs(t *testing.T) {
	text := "First paragraph. Second paragraph."
	got := ParagraphStartsFromParagraphs(text, []string{"First paragraph.", "Second paragraph."})
	if !reflect.DeepEqual(got, []int{0, 17}) {
		t.Fatalf("got=%v", got)
	}
}

func TestParagraphStartsFromParagraphsRejectsMismatch(t *testing.T) {
	if got := ParagraphStartsFromParagraphs("alpha beta", []string{"alpha", "gamma"}); got != nil {
		t.Fatalf("got=%v", got)
	}
}

func TestParagraphStartsFromParagraphsSingle(t *testing.T) {
	if got := ParagraphStartsFromParagraphs("alpha beta", []string{"alpha beta"}); got != nil {
		t.Fatalf("got=%v", got)
	}
	if got := ParagraphStartsFromParagraphs("alpha beta", []string{"alpha", " "}); got != nil {
		t.Fatalf("got=%v", got)
	}
}

func TestParagraphStartsFromBlankLines(t *testing.T) {
	text := "First paragraph.\n\nSecond paragraph."
	got := ParagraphStarts(text)
	if !reflect.DeepEqual(got, []int{0, 18}) {
		t.Fatalf("got=%v", got)
	}
}

func TestParagraphStartsUnicodeRunes(t *testing.T) {
	text := "😀 first. second."
	got := ParagraphStartsFromParagraphs(text, []string{"😀 first.", "second."})
	if !reflect.DeepEqual(got, []int{0, 9}) {
		t.Fatalf("got=%v", got)
	}
}

func TestValidateParagraphStarts(t *testing.T) {
	if got := ValidateParagraphStarts("0123456789", []int{0, 5}); !reflect.DeepEqual(got, []int{0, 5}) {
		t.Fatalf("got=%v", got)
	}
	if got := ValidateParagraphStarts("0123456789", []int{0, 10}); got != nil {
		t.Fatalf("expected nil for offset == length, got %v", got)
	}
	if got := ValidateParagraphStarts("0123456789", []int{5, 5}); got != nil {
		t.Fatalf("expected nil for duplicate offsets, got %v", got)
	}
	if got := ValidateParagraphStarts("0123456789", []int{5, 2}); got != nil {
		t.Fatalf("expected nil for decreasing offsets, got %v", got)
	}
	if got := ValidateParagraphStarts("0123456789", []int{-1, 2}); got != nil {
		t.Fatalf("expected nil for negative offset, got %v", got)
	}
	if got := ValidateParagraphStarts("0123456789", []int{2, 5}); got != nil {
		t.Fatalf("expected nil when first offset is not 0, got %v", got)
	}
	if got := ValidateParagraphStarts("0123456789", []int{0}); got != nil {
		t.Fatalf("expected nil for single offset, got %v", got)
	}
}

func TestNormalizeDerivesParagraphStarts(t *testing.T) {
	doc := Document{
		Provider: "p",
		Sections: []Section{{
			Path: []string{"Intro"}, Text: "First   paragraph. Second\nparagraph.",
			Paragraphs: []string{"First paragraph.", "Second paragraph."},
		}},
	}
	norm := Normalize(doc)
	sec := norm.Sections[0]
	if sec.Text != "First paragraph. Second paragraph." {
		t.Fatalf("text=%q", sec.Text)
	}
	if !reflect.DeepEqual(sec.ParagraphStarts, []int{0, 17}) {
		t.Fatalf("starts=%v", sec.ParagraphStarts)
	}
}

func TestNormalizeKeepsSectionTextUnchanged(t *testing.T) {
	doc := Document{
		Provider: "p",
		Sections: []Section{{
			Path: []string{"Intro"}, Text: "One  two   three.",
			Paragraphs: []string{"One two three."},
		}},
	}
	norm := Normalize(doc)
	if norm.Sections[0].Text != "One two three." {
		t.Fatalf("text=%q", norm.Sections[0].Text)
	}
}
