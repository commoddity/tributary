package chunk

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/commoddity/tributary/internal/contract"
)

// span is a half-open code-point range inside one section's text.
type span struct{ start, end int }

// minChunkChars is the point below which a chunk is an artifact rather than
// content, unless it is a genuine short phrase.
//
// A PDF's page numbers and footnote markers survive extraction as their own
// paragraphs: "140", "14 Ibid .", "1917". Each would consume an embedding and
// could never answer a query. The test is on the finished chunk, never on a
// single paragraph, because a short article is several short paragraphs and the
// chunk they pack into is real content.
const minChunkChars = 40

// hasContent reports whether text is worth embedding as a chunk.
//
// Short text is kept when it carries words, however few: "Hi." is a real
// section, and a one-word heading is real content. What is dropped is a chunk
// with no readable word in it at all, which is what a page number or a bare
// footnote marker is.
func hasContent(s string) bool {
	if len([]rune(strings.TrimSpace(s))) >= minChunkChars {
		return true
	}
	for _, f := range strings.Fields(s) {
		if len([]rune(f)) >= 2 && hasLetter(f) {
			return true
		}
	}
	return false
}

// hasLetter reports whether a field contains a letter, which distinguishes "Hi"
// and "Ibid" from "140" and "1917".
func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

func splitSections(doc contract.Document, maxTokens int) ([]Chunk, error) {
	var chunks []Chunk
	for i, sec := range doc.Sections {
		if sec.Text == "" {
			continue
		}
		// A book's index, contents and bibliography are navigational apparatus:
		// they name every term a query could contain and can never answer one.
		// Embedding them made the index outrank the argument for exactly the
		// term-heavy questions a reader asks. See nonprose.go.
		if IsNonProse(sec.Path) {
			continue
		}
		runes := []rune(sec.Text)
		spans, err := sectionSpans(sec.Text, runes, maxTokens)
		if err != nil {
			return nil, err
		}
		hdr := header(doc, strings.Join(sec.Path, " > "))
		for _, sp := range spans {
			// Judge the packed chunk, not the paragraph: page numbers become
			// their own span, while a short article's paragraphs pack together
			// into real content.
			if !hasContent(string(runes[sp.start:sp.end])) {
				continue
			}
			c := Chunk{
				SectionPath:  append([]string{}, sec.Path...),
				SectionIndex: ptr(i),
				StartChar:    ptr(sec.StartChar + sp.start),
				EndChar:      ptr(sec.StartChar + sp.end),
			}
			if err := finish(&c, len(chunks), hdr, string(runes[sp.start:sp.end])); err != nil {
				return nil, err
			}
			chunks = append(chunks, c)
		}
	}
	return chunks, nil
}

// sectionSpans packs whole paragraphs. A paragraph over the max is packed on
// its own from sentence pieces.
func sectionSpans(text string, runes []rune, maxTokens int) ([]span, error) {
	var out, paragraphs []span
	start := 0
	for _, p := range strings.Split(text, "\n\n") {
		para := span{start, start + utf8.RuneCountInString(p)}
		start = para.end + 2
		n, err := countErr(p)
		if err != nil {
			return nil, err
		}
		if n <= maxTokens {
			paragraphs = append(paragraphs, para)
			continue
		}
		packed, err := pack(runes, paragraphs, maxTokens)
		if err != nil {
			return nil, err
		}
		out, paragraphs = append(out, packed...), nil
		pieces, err := sentencePieces(runes, para, maxTokens)
		if err != nil {
			return nil, err
		}
		if packed, err = pack(runes, pieces, maxTokens); err != nil {
			return nil, err
		}
		out = append(out, packed...)
	}
	packed, err := pack(runes, paragraphs, maxTokens)
	if err != nil {
		return nil, err
	}
	return append(out, packed...), nil
}

// pack merges adjacent units greedily while the whole candidate text, counted
// as one string, stays within the max. Token counts are not additive.
func pack(runes []rune, units []span, maxTokens int) ([]span, error) {
	var out []span
	for i, u := range units {
		if i > 0 {
			cur := &out[len(out)-1]
			n, err := countErr(string(runes[cur.start:u.end]))
			if err != nil {
				return nil, err
			}
			if n <= maxTokens {
				cur.end = u.end
				continue
			}
		}
		out = append(out, u)
	}
	return out, nil
}

// sentencePieces splits a paragraph into contiguous sentences, hard-splitting
// any sentence over the max.
func sentencePieces(runes []rune, para span, maxTokens int) ([]span, error) {
	var out []span
	for _, s := range sentences(runes, para) {
		n, err := countErr(string(runes[s.start:s.end]))
		if err != nil {
			return nil, err
		}
		if n <= maxTokens {
			out = append(out, s)
			continue
		}
		for s.start < s.end {
			end, err := hardEnd(runes, s, maxTokens)
			if err != nil {
				return nil, err
			}
			out = append(out, span{s.start, end})
			s.start = end
		}
	}
	return out, nil
}

var abbreviations = map[string]bool{
	"mr": true, "mrs": true, "ms": true, "miss": true, "dr": true, "prof": true,
	"sr": true, "jr": true, "st": true, "vs": true, "etc": true, "fig": true,
	"eq": true, "al": true, "ie": true, "eg": true, "approx": true,
}

// sentences returns contiguous sentence spans covering para. A boundary sits
// after a run of terminators and closing quotes, then space, then an upper-case
// rune; trailing spaces stay on the earlier sentence.
func sentences(runes []rune, para span) []span {
	var out []span
	start := para.start
	for i := para.start; i < para.end; i++ {
		if !strings.ContainsRune(".!?", runes[i]) {
			continue
		}
		j, dotsOnly := i, true
		for j < para.end && strings.ContainsRune(".!?", runes[j]) {
			dotsOnly = dotsOnly && runes[j] == '.'
			j++
		}
		for j < para.end && strings.ContainsRune("\"'\u201d\u2019\u00bb", runes[j]) {
			j++
		}
		k := j
		for k < para.end && unicode.IsSpace(runes[k]) {
			k++
		}
		next := i
		i = j - 1
		if k == j || k == para.end || !unicode.IsUpper(runes[k]) {
			continue
		}
		w := next
		for w > para.start && unicode.IsLetter(runes[w-1]) {
			w--
		}
		word := runes[w:next]
		if dotsOnly && (len(word) == 1 || abbreviations[strings.ToLower(string(word))]) {
			continue
		}
		out = append(out, span{start, k})
		start = k
	}
	return append(out, span{start, para.end})
}

// hardEnd returns where the first piece of s ends. Scanning from the left, it
// keeps the longest prefix within the max, preferring one that ends on a space,
// and stops at the first prefix over the max. It always advances by a rune.
func hardEnd(runes []rune, s span, maxTokens int) (int, error) {
	fit, spaceFit := 0, 0
	for end := s.start + 1; end <= s.end; end++ {
		n, err := countErr(string(runes[s.start:end]))
		if err != nil {
			return 0, err
		}
		if n > maxTokens {
			break
		}
		fit = end
		if unicode.IsSpace(runes[end-1]) {
			spaceFit = end
		}
	}
	switch {
	case spaceFit > 0:
		return spaceFit, nil
	case fit > 0:
		return fit, nil
	}
	return s.start + 1, nil
}

func ptr[T any](v T) *T { return &v }
