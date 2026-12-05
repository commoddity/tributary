package reading_test

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/commoddity/tributary/internal/chunk"
	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/reading"
)

func TestSelect(t *testing.T) {
	t.Run("short article", func(t *testing.T) {
		doc := textDoc(contract.KindArticle,
			contract.Section{Path: []string{"Intro"}, Text: "Alpha body."},
			contract.Section{Path: []string{"Next"}, Text: "Beta body."},
		)
		got, span, truncated, err := reading.Select(doc, chunk.Chunk{}, 0, nil)
		if err != nil {
			t.Fatalf("Select: %v", err)
		}
		want := "Alpha body.\n\nBeta body."
		if got != want {
			t.Fatalf("text = %q, want %q", got, want)
		}
		if truncated {
			t.Fatal("a short article is not truncated")
		}
		if span.SectionPath != nil {
			t.Fatalf("path = %#v, want nil", span.SectionPath)
		}
		assertChars(t, span, doc.Sections[0].StartChar, doc.Sections[1].EndChar)
	})

	t.Run("long article", func(t *testing.T) {
		opening := "Opening stays out of the hit."
		body, parts := growParagraphs(t, reading.MaxTokens)
		doc := textDoc(contract.KindArticle,
			contract.Section{Path: []string{"Intro"}, Text: opening},
			contract.Section{Path: []string{"Body", "Part"}, Text: body},
		)
		whole := doc.Sections[0].Text + "\n\n" + doc.Sections[1].Text
		if n := mustCount(t, whole); n <= reading.MaxTokens {
			t.Fatalf("fixture count %d, want over %d", n, reading.MaxTokens)
		}
		mid := parts[len(parts)/2]
		hs, he := paraOffsets(body, mid)
		sec := doc.Sections[1]
		ch := chunk.Chunk{
			SectionIndex: intPtr(1),
			StartChar:    intPtr(sec.StartChar + hs),
			EndChar:      intPtr(sec.StartChar + he),
		}
		got, span, truncated, err := reading.Select(doc, ch, 0, nil)
		if err != nil {
			t.Fatalf("Select: %v", err)
		}
		if got != body {
			t.Fatalf("long article returned %d bytes, want the whole hit section (%d)", len(got), len(body))
		}
		if strings.Contains(got, opening) {
			t.Fatal("long article included the other section")
		}
		if !samePath(span.SectionPath, []string{"Body", "Part"}) {
			t.Fatalf("path = %#v", span.SectionPath)
		}
		// The locator names the hit section, and that section came back whole,
		// so the citation is not a window even though the article was longer.
		if truncated {
			t.Fatal("a section returned whole is not truncated")
		}
		assertChars(t, span, sec.StartChar, sec.EndChar)
	})

	t.Run("book sibling sections", func(t *testing.T) {
		doc := textDoc(contract.KindBook,
			contract.Section{Path: []string{"Part"}, Text: "The shallow chapter stays out."},
			contract.Section{Path: []string{"Part", "Chapter"}, Text: "The deepest chapter is the unit."},
		)
		sec := doc.Sections[1]
		ch := chunk.Chunk{
			SectionIndex: intPtr(1),
			StartChar:    intPtr(sec.StartChar),
			EndChar:      intPtr(sec.EndChar),
		}
		got, span, truncated, err := reading.Select(doc, ch, 0, nil)
		if err != nil {
			t.Fatalf("Select: %v", err)
		}
		if got != sec.Text {
			t.Fatalf("text = %q, want %q", got, sec.Text)
		}
		if strings.Contains(got, "shallow") {
			t.Fatal("book unit included a sibling section")
		}
		if truncated {
			t.Fatal("a short chapter returned whole is not truncated")
		}
		if !samePath(span.SectionPath, sec.Path) {
			t.Fatalf("path = %#v", span.SectionPath)
		}
		assertChars(t, span, sec.StartChar, sec.EndChar)
	})

	long, parts := growParagraphs(t, reading.MaxTokens*3)
	sec := contract.Section{Path: []string{"Part", "Chapter"}, Text: long}
	book := textDoc(contract.KindBook, sec)
	section := book.Sections[0]

	t.Run("book window in the middle", func(t *testing.T) {
		hit := parts[len(parts)/2]
		got, span, truncated := selectBookHit(t, book, section, hit)
		assertWindow(t, section.Text, got, hit, false, false)
		assertSlice(t, section, got, span)
		if !truncated {
			t.Fatal("a window inside a long section must report truncation")
		}
	})

	t.Run("window clamped at the start", func(t *testing.T) {
		hit := parts[0]
		got, span, truncated := selectBookHit(t, book, section, hit)
		assertWindow(t, section.Text, got, hit, true, false)
		assertSlice(t, section, got, span)
		if !truncated {
			t.Fatal("a window inside a long section must report truncation")
		}
		if *span.StartChar != section.StartChar {
			t.Fatalf("start char = %d, want %d", *span.StartChar, section.StartChar)
		}
	})

	t.Run("window clamped at the end", func(t *testing.T) {
		hit := parts[len(parts)-1]
		got, span, truncated := selectBookHit(t, book, section, hit)
		assertWindow(t, section.Text, got, hit, false, true)
		assertSlice(t, section, got, span)
		if !truncated {
			t.Fatal("a window inside a long section must report truncation")
		}
		if *span.EndChar != section.EndChar {
			t.Fatalf("end char = %d, want %d", *span.EndChar, section.EndChar)
		}
	})

	t.Run("transcript pad", func(t *testing.T) {
		doc := transcriptDoc()
		ch := chunk.Chunk{StartMs: int64Ptr(200_000), EndMs: int64Ptr(210_000)}
		got, span, truncated, err := reading.Select(doc, ch, 120*time.Second, nil)
		if err != nil {
			t.Fatalf("Select: %v", err)
		}
		want := "Bravo.\n\nCharlie."
		if got != want {
			t.Fatalf("text = %q, want %q", got, want)
		}
		if truncated {
			t.Fatal("a transcript window is its own unit and is not truncated")
		}
		assertMS(t, span, 100_000, 210_000)
	})

	t.Run("transcript clamped at 0", func(t *testing.T) {
		doc := transcriptDoc()
		ch := chunk.Chunk{StartMs: int64Ptr(0), EndMs: int64Ptr(10_000)}
		got, span, truncated, err := reading.Select(doc, ch, 120*time.Second, nil)
		if err != nil {
			t.Fatalf("Select: %v", err)
		}
		want := "Alpha.\n\nBravo."
		if got != want {
			t.Fatalf("text = %q, want %q", got, want)
		}
		assertMS(t, span, 0, 110_000)
		if *span.StartMs < 0 {
			t.Fatalf("start ms = %d, want >= 0", *span.StartMs)
		}
		if truncated {
			t.Fatal("a transcript window is its own unit and is not truncated")
		}
	})

	t.Run("chapter override", func(t *testing.T) {
		doc := transcriptDoc()
		ch := chunk.Chunk{StartMs: int64Ptr(200_000), EndMs: int64Ptr(210_000)}
		chapter := &reading.Chapter{StartMs: 190_000, EndMs: 220_000, Text: "Chapter Charlie."}
		got, span, truncated, err := reading.Select(doc, ch, 120*time.Second, chapter)
		if err != nil {
			t.Fatalf("Select: %v", err)
		}
		if got != chapter.Text {
			t.Fatalf("text = %q, want chapter", got)
		}
		if strings.Contains(got, "Bravo.") {
			t.Fatal("chapter unit included the time window")
		}
		if truncated {
			t.Fatal("a chapter override is a complete unit")
		}
		assertMS(t, span, chapter.StartMs, chapter.EndMs)
	})

	t.Run("chapter misses the hit", func(t *testing.T) {
		doc := transcriptDoc()
		ch := chunk.Chunk{StartMs: int64Ptr(200_000), EndMs: int64Ptr(210_000)}
		chapter := &reading.Chapter{StartMs: 0, EndMs: 15_000, Text: "Early chapter."}
		got, span, truncated, err := reading.Select(doc, ch, 120*time.Second, chapter)
		if err != nil {
			t.Fatalf("Select: %v", err)
		}
		if got != "Bravo.\n\nCharlie." {
			t.Fatalf("text = %q, want the pad window", got)
		}
		if strings.Contains(got, chapter.Text) {
			t.Fatal("chapter outside the hit replaced the window")
		}
		if truncated {
			t.Fatal("a transcript window is its own unit and is not truncated")
		}
		assertMS(t, span, 100_000, 210_000)
	})
}

func transcriptDoc() contract.Document {
	return contract.Document{
		Kind: contract.KindPodcastEpisode,
		Segments: []contract.Segment{
			{StartMs: 0, EndMs: 10_000, Text: "Alpha."},
			{StartMs: 100_000, EndMs: 110_000, Text: "Bravo."},
			{StartMs: 200_000, EndMs: 210_000, Text: "Charlie."},
			{StartMs: 400_000, EndMs: 410_000, Text: "Delta."},
		},
	}
}

func selectBookHit(t *testing.T, doc contract.Document, sec contract.Section, hit string) (string, reading.Span, bool) {
	t.Helper()
	hs, he := paraOffsets(sec.Text, hit)
	ch := chunk.Chunk{
		SectionIndex: intPtr(0),
		StartChar:    intPtr(sec.StartChar + hs),
		EndChar:      intPtr(sec.StartChar + he),
	}
	got, span, truncated, err := reading.Select(doc, ch, 0, nil)
	if err != nil {
		t.Fatalf("Select: %v", err)
	}
	return got, span, truncated
}

func assertWindow(t *testing.T, section, got, hit string, atStart, atEnd bool) {
	t.Helper()
	if !strings.Contains(got, hit) {
		t.Fatal("window missing the hit")
	}
	n := mustCount(t, got)
	if n > reading.MaxTokens {
		t.Fatalf("window tokens %d, want <= %d", n, reading.MaxTokens)
	}
	if n <= reading.MaxTokens-40 {
		t.Fatalf("window tokens %d, want near %d", n, reading.MaxTokens)
	}
	if atStart {
		if !strings.HasPrefix(section, got) {
			t.Fatal("start window is not a prefix")
		}
	} else if strings.HasPrefix(got, sentencePrefix(section)) {
		t.Fatal("middle or end window includes the first paragraph")
	}
	last := lastParagraph(section)
	if atEnd {
		if !strings.HasSuffix(section, got) {
			t.Fatal("end window is not a suffix")
		}
	} else if strings.Contains(got, last) {
		t.Fatal("window includes the last paragraph")
	}
	if !atStart && !atEnd {
		hitAt := runeIndex(section, hit)
		winAt := runeIndex(section, got)
		hitMid := hitAt + utf8.RuneCountInString(hit)/2
		winMid := winAt + utf8.RuneCountInString(got)/2
		diff := hitMid - winMid
		if diff < 0 {
			diff = -diff
		}
		if diff > 400 {
			t.Fatalf("window centre is %d runes from the hit", diff)
		}
	}
}

func assertSlice(t *testing.T, sec contract.Section, got string, span reading.Span) {
	t.Helper()
	if span.StartChar == nil || span.EndChar == nil {
		t.Fatal("missing char span")
	}
	runes := []rune(sec.Text)
	lo := *span.StartChar - sec.StartChar
	hi := *span.EndChar - sec.StartChar
	if lo < 0 || hi > len(runes) || lo > hi {
		t.Fatalf("span %d:%d outside section", lo, hi)
	}
	if string(runes[lo:hi]) != got {
		t.Fatal("span does not match the unit text")
	}
	if !samePath(span.SectionPath, sec.Path) {
		t.Fatalf("path = %#v", span.SectionPath)
	}
}

func assertChars(t *testing.T, span reading.Span, start, end int) {
	t.Helper()
	if span.StartChar == nil || span.EndChar == nil || *span.StartChar != start || *span.EndChar != end {
		t.Fatalf("chars = %v %v, want %d %d", span.StartChar, span.EndChar, start, end)
	}
	if span.StartMs != nil || span.EndMs != nil {
		t.Fatal("text span has media times")
	}
}

func assertMS(t *testing.T, span reading.Span, start, end int64) {
	t.Helper()
	if span.StartMs == nil || span.EndMs == nil || *span.StartMs != start || *span.EndMs != end {
		t.Fatalf("ms = %v %v, want %d %d", span.StartMs, span.EndMs, start, end)
	}
	if span.SectionPath != nil || span.StartChar != nil || span.EndChar != nil {
		t.Fatal("transcript span has a text locator")
	}
}

func textDoc(kind contract.Kind, sections ...contract.Section) contract.Document {
	cursor := 0
	for i := range sections {
		if i > 0 {
			cursor += 2
		}
		sections[i].StartChar = cursor
		sections[i].EndChar = cursor + utf8.RuneCountInString(sections[i].Text)
		cursor = sections[i].EndChar
	}
	return contract.Document{Kind: kind, Sections: sections}
}

func growParagraphs(t *testing.T, minTokens int) (string, []string) {
	t.Helper()
	var b strings.Builder
	var parts []string
	for i := 0; ; i++ {
		s := fmt.Sprintf("Sentence number %04d talks about rivers and boats.", i)
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(s)
		parts = append(parts, s)
		if mustCount(t, b.String()) > minTokens {
			return b.String(), parts
		}
	}
}

func paraOffsets(text, para string) (int, int) {
	start := runeIndex(text, para)
	return start, start + utf8.RuneCountInString(para)
}

func runeIndex(s, sub string) int {
	i := strings.Index(s, sub)
	if i < 0 {
		return -1
	}
	return utf8.RuneCountInString(s[:i])
}

func sentencePrefix(section string) string {
	if i := strings.Index(section, "\n\n"); i >= 0 {
		return section[:i]
	}
	return section
}

func lastParagraph(section string) string {
	if i := strings.LastIndex(section, "\n\n"); i >= 0 {
		return section[i+2:]
	}
	return section
}

func mustCount(t *testing.T, text string) int {
	t.Helper()
	n, err := chunk.Count(text)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func samePath(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func intPtr(v int) *int { return &v }

func int64Ptr(v int64) *int64 { return &v }
