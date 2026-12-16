package contract_test

import (
	"path/filepath"
	"testing"

	"github.com/commoddity/tributary/backend/contract"
)

func validFixture(t *testing.T, file string) contract.Document {
	t.Helper()
	doc, err := contract.Validate(readFixture(t, filepath.Join("accept", file)), maxBytes)
	if err != nil {
		t.Fatalf("Validate(%s): %v", file, err)
	}
	return doc
}

func oneSection(title, text string) contract.Document {
	return contract.Document{Title: title, Sections: []contract.Section{{Title: title, Text: text}}}
}

func TestNormalizeProse(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"Hello   world", "Hello world"},
		{"Hello\nworld", "Hello world"},
		{"Hello\n\nworld", "Hello\n\nworld"},
		{"Hello\n\n\n\nworld", "Hello\n\nworld"},
		{"  Hello \r\n\r\n  World  ", "Hello\n\nWorld"},
		{"Hello\n \nWorld", "Hello\n\nWorld"},
		{"Hello WORLD", "Hello WORLD"},
		{"A\tB", "A B"},
		{"Old\rMac", "Old Mac"},
		{"Caf" + "e\u0301", "Café"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got := contract.Normalize(oneSection("T", tt.in)).Sections[0].Text
			if got != tt.want {
				t.Fatalf("Normalize(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	t.Run("article keeps paragraphs", func(t *testing.T) {
		doc := contract.Normalize(validFixture(t, "article.json"))
		s := doc.Sections[0]
		if s.Text != "Hello world.\n\nSecond paragraph." || s.StartChar != 0 || s.EndChar != 31 {
			t.Fatalf("section = %+v", s)
		}
	})
	t.Run("book offsets", func(t *testing.T) {
		doc := contract.Normalize(validFixture(t, "book.json"))
		first, second := doc.Sections[0], doc.Sections[1]
		if first.StartChar != 0 || first.EndChar != len([]rune(first.Text)) {
			t.Fatalf("first = %+v", first)
		}
		if second.StartChar != first.EndChar+2 || second.EndChar != second.StartChar+len([]rune(second.Text)) {
			t.Fatalf("second = %+v after %+v", second, first)
		}
	})
	t.Run("offsets are code points", func(t *testing.T) {
		for _, in := range []string{"Café", "Caf" + "e\u0301"} {
			s := contract.Normalize(oneSection("T", in)).Sections[0]
			if s.Text != "Café" || s.EndChar != 4 || s.EndChar == len(s.Text) {
				t.Fatalf("Normalize(%q) = %+v, want Café with EndChar 4 (bytes %d)", in, s, len(s.Text))
			}
		}
	})
	t.Run("title spaces kept and NFC applied", func(t *testing.T) {
		if got := contract.Normalize(oneSection("Hello  World", "x")).Title; got != "Hello  World" {
			t.Fatalf("Title = %q", got)
		}
		if got := contract.Normalize(oneSection("Caf"+"e\u0301", "x")).Title; got != "Café" {
			t.Fatalf("Title = %q", got)
		}
	})
	t.Run("language tag canonical", func(t *testing.T) {
		tag := "en-us"
		doc := oneSection("T", "x")
		doc.Language = &tag
		got := contract.Normalize(doc)
		if got.Language == nil || *got.Language != "en-US" || tag != "en-us" {
			t.Fatalf("Language = %v, input now %q", got.Language, tag)
		}
	})
	t.Run("transcript keeps segments", func(t *testing.T) {
		in := validFixture(t, "transcript.json")
		doc := contract.Normalize(in)
		if len(doc.Segments) != 2 || doc.Sections != nil {
			t.Fatalf("segments %d sections %v", len(doc.Segments), doc.Sections)
		}
		first := doc.Segments[0]
		if first.StartMs != 0 || first.EndMs != 1000 || *first.Speaker != "Narrator" || len(first.Words) != 2 || first.Text != "Hello world." {
			t.Fatalf("first = %+v", first)
		}
		if doc.Segments[1].StartMs != 1500 {
			t.Fatalf("gap lost: %+v", doc.Segments[1])
		}
	})
	t.Run("copy does not alias input", func(t *testing.T) {
		in := oneSection("T", "a  b")
		_ = contract.Normalize(in)
		if in.Sections[0].Text != "a  b" {
			t.Fatalf("input mutated: %q", in.Sections[0].Text)
		}
	})
}

func TestNormalizeDoesNotValidate(t *testing.T) {
	lang := "not a language"
	decomposed := "Caf" + "e\u0301"
	in := contract.Document{
		Title:    decomposed,
		Language: &lang,
		Sections: []contract.Section{{Title: "T", Text: decomposed}},
		Segments: []contract.Segment{{StartMs: 10, EndMs: 0, Text: "Hello   world"}},
	}
	got := contract.Normalize(in)
	if got.Language == nil || *got.Language != "not a language" || lang != "not a language" {
		t.Fatalf("Language = %v, input now %q", got.Language, lang)
	}
	if len(got.Sections) != 1 || len(got.Segments) != 1 {
		t.Fatalf("sections %d segments %d", len(got.Sections), len(got.Segments))
	}
	if got.Title != "Café" || got.Sections[0].Text != "Café" {
		t.Fatalf("title %q text %q", got.Title, got.Sections[0].Text)
	}
	if got.Segments[0].Text != "Hello world" || got.Segments[0].StartMs != 10 || got.Segments[0].EndMs != 0 {
		t.Fatalf("segment = %+v", got.Segments[0])
	}
	if in.Title != decomposed || in.Sections[0].Text != decomposed {
		t.Fatalf("input mutated: title %q text %q", in.Title, in.Sections[0].Text)
	}
}

func TestNormalizeAttribution(t *testing.T) {
	in := oneSection("T", "x")
	in.Sections[0].Attribution = &contract.Attribution{
		Work:    "Caf" + "e\u0301 Notes",
		Authors: []string{"A. Writ" + "e\u0301r"},
	}
	out := contract.Normalize(in)
	attr := out.Sections[0].Attribution
	if attr == nil || attr.Work != "Café Notes" || len(attr.Authors) != 1 || attr.Authors[0] != "A. Writér" {
		t.Fatalf("attribution = %+v", attr)
	}
	if in.Sections[0].Attribution.Work != "Caf"+"e\u0301 Notes" {
		t.Fatal("input attribution was mutated")
	}
}
