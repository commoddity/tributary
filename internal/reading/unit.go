package reading

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/commoddity/tributary/internal/chunk"
	"github.com/commoddity/tributary/internal/contract"
)

// MaxTokens is the approximate token cap for a reading unit.
const MaxTokens = 4000

// ErrNotFound is returned when the chunk id is not stored.
var ErrNotFound = errors.New("reading: chunk not found")

// Unit is the parent text for one chunk, with its locator and deep link.
type Unit struct {
	ChunkID      int64
	Kind         contract.Kind
	Title        string
	Text         string
	CanonicalURL string
	Locator      Locator
	DeepLink     string
	Citation     string
	SourceLink   string
	// Truncated reports that Text is a window inside the parent section rather
	// than the whole of it, because the section exceeded MaxTokens.
	//
	// The window is why a citation must say so: a locator that names the right
	// section makes a partial quotation look like the whole argument, and a
	// reader checking a claim against a book sees a paragraph that never answers
	// it. Callers that reason over the text, rather than quote it, need to know
	// which they have.
	Truncated bool
}

// Chapter is an optional transcript chapter that can replace the time window.
type Chapter struct {
	StartMs, EndMs int64
	Text           string
}

// Span is the locator of a selected unit, without a document id.
type Span struct {
	SectionPath []string
	StartChar   *int
	EndChar     *int
	StartMs     *int64
	EndMs       *int64
}

type runeSpan struct{ start, end int }

// Select returns the parent text and span for one chunk.
//
// truncated reports that the text is a window inside the parent section rather
// than the whole of it, because the section exceeded MaxTokens. A caller that
// only quotes still needs to know: the locator names the real section, so a
// window passed off as that section reads as the author's whole argument when it
// is one paragraph of it.
func Select(doc contract.Document, ch chunk.Chunk, pad time.Duration, chapter *Chapter) (text string, span Span, truncated bool, err error) {
	if doc.Sections != nil && doc.Segments != nil {
		return "", Span{}, false, errors.New("reading: document has both sections and segments")
	}
	if doc.Segments != nil {
		return selectTranscript(doc, ch, pad, chapter)
	}
	if doc.Sections == nil {
		return "", Span{}, false, errors.New("reading: chunk locator incomplete")
	}
	if doc.Kind == contract.KindArticle {
		return selectArticle(doc, ch)
	}
	return selectBook(doc, ch)
}

func selectTranscript(doc contract.Document, ch chunk.Chunk, pad time.Duration, chapter *Chapter) (string, Span, bool, error) {
	if pad < 0 {
		return "", Span{}, false, errors.New("reading: invalid pad")
	}
	if ch.StartMs == nil || ch.EndMs == nil {
		return "", Span{}, false, errors.New("reading: chunk locator incomplete")
	}
	if chapter != nil && *ch.StartMs >= chapter.StartMs && *ch.EndMs <= chapter.EndMs {
		return chapter.Text, msSpan(chapter.StartMs, chapter.EndMs), false, nil
	}
	wantStart := *ch.StartMs - pad.Milliseconds()
	if wantStart < 0 {
		wantStart = 0
	}
	wantEnd := *ch.EndMs + pad.Milliseconds()
	var texts []string
	var first, last int64
	var any bool
	for _, seg := range doc.Segments {
		if seg.StartMs < wantEnd && seg.EndMs > wantStart {
			if !any {
				first = seg.StartMs
				any = true
			}
			last = seg.EndMs
			texts = append(texts, seg.Text)
		}
	}
	if !any {
		return "", Span{}, false, nil
	}
	return strings.Join(texts, "\n\n"), msSpan(first, last), false, nil
}

func selectArticle(doc contract.Document, ch chunk.Chunk) (string, Span, bool, error) {
	if len(doc.Sections) == 0 {
		return "", Span{}, false, errors.New("reading: chunk locator incomplete")
	}
	parts := make([]string, len(doc.Sections))
	nonEmpty := 0
	var only []string
	for i, sec := range doc.Sections {
		parts[i] = sec.Text
		if sec.Text == "" {
			continue
		}
		nonEmpty++
		only = sec.Path
	}
	whole := strings.Join(parts, "\n\n")
	n, err := countTokens(whole)
	if err != nil {
		return "", Span{}, false, err
	}
	if n <= MaxTokens {
		var path []string
		if nonEmpty == 1 {
			path = copyPath(only)
		}
		first := doc.Sections[0]
		last := doc.Sections[len(doc.Sections)-1]
		return whole, charSpan(path, first.StartChar, last.EndChar), false, nil
	}
	sec, err := sectionAt(doc, ch)
	if err != nil {
		return "", Span{}, false, err
	}
	// One section is returned whole, but the article was larger, so the text is
	// the section rather than the article. Whether that is truncation depends on
	// what the locator promises, and it promises this section.
	return sec.Text, charSpan(copyPath(sec.Path), sec.StartChar, sec.EndChar), false, nil
}

func selectBook(doc contract.Document, ch chunk.Chunk) (string, Span, bool, error) {
	if ch.StartChar == nil || ch.EndChar == nil {
		return "", Span{}, false, errors.New("reading: chunk locator incomplete")
	}
	sec, err := sectionAt(doc, ch)
	if err != nil {
		return "", Span{}, false, err
	}
	n, err := countTokens(sec.Text)
	if err != nil {
		return "", Span{}, false, err
	}
	if n <= MaxTokens {
		return sec.Text, charSpan(copyPath(sec.Path), *ch.StartChar, *ch.EndChar), false, nil
	}
	runes := []rune(sec.Text)
	hitStart, hitEnd := clampHit(len(runes), *ch.StartChar-sec.StartChar, *ch.EndChar-sec.StartChar)
	paras := paragraphBounds(sec.Text)
	first, last := overlapping(paras, hitStart, hitEnd)
	var lo, hi int
	if first < 0 {
		lo, hi, err = runeWindow(runes, hitStart, hitEnd)
	} else {
		seed := string(runes[paras[first].start:paras[last].end])
		sn, serr := countTokens(seed)
		if serr != nil {
			return "", Span{}, false, serr
		}
		if sn > MaxTokens {
			lo, hi, err = runeWindow(runes, hitStart, hitEnd)
		} else {
			lo, hi, err = growWindow(runes, paras, first, last, hitStart, hitEnd)
		}
	}
	if err != nil {
		return "", Span{}, false, err
	}
	// A grown window can still cover the whole section, in which case nothing
	// was left out and the citation is not truncated.
	whole := lo == 0 && hi == len(runes)
	return string(runes[lo:hi]), charSpan(copyPath(sec.Path), sec.StartChar+lo, sec.StartChar+hi), !whole, nil
}

func sectionAt(doc contract.Document, ch chunk.Chunk) (contract.Section, error) {
	if ch.SectionIndex == nil || *ch.SectionIndex < 0 || *ch.SectionIndex >= len(doc.Sections) {
		return contract.Section{}, errors.New("reading: chunk locator incomplete")
	}
	return doc.Sections[*ch.SectionIndex], nil
}

func paragraphBounds(text string) []runeSpan {
	var out []runeSpan
	start := 0
	for _, p := range strings.Split(text, "\n\n") {
		end := start + utf8.RuneCountInString(p)
		out = append(out, runeSpan{start, end})
		start = end + 2
	}
	return out
}

func overlapping(paras []runeSpan, hitStart, hitEnd int) (int, int) {
	if hitEnd == hitStart && hitEnd < 1<<30 {
		hitEnd = hitStart + 1
	}
	first, last := -1, -1
	for i, p := range paras {
		gapEnd := p.end
		if i+1 < len(paras) {
			gapEnd = paras[i+1].start
		}
		if p.start < hitEnd && gapEnd > hitStart {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	return first, last
}

func growWindow(runes []rune, paras []runeSpan, first, last, hitStart, hitEnd int) (int, int, error) {
	lo := paras[first].start
	hi := paras[last].end
	mid := (hitStart + hitEnd) / 2
	for {
		left, right := first-1, last+1
		fitL, fitR := false, false
		llo, rhi := lo, hi
		if left >= 0 {
			llo = paras[left].start
			n, err := countTokens(string(runes[llo:hi]))
			if err != nil {
				return 0, 0, err
			}
			fitL = n <= MaxTokens
		}
		if right < len(paras) {
			rhi = paras[right].end
			n, err := countTokens(string(runes[lo:rhi]))
			if err != nil {
				return 0, 0, err
			}
			fitR = n <= MaxTokens
		}
		switch {
		case fitL && fitR:
			leftCentre := (llo + hi) / 2
			rightCentre := (lo + rhi) / 2
			if dist(leftCentre, mid) < dist(rightCentre, mid) {
				first = left
				lo = llo
			} else {
				last = right
				hi = rhi
			}
		case fitL:
			first = left
			lo = llo
		case fitR:
			last = right
			hi = rhi
		default:
			return lo, hi, nil
		}
	}
}

func runeWindow(runes []rune, hitStart, hitEnd int) (int, int, error) {
	n := len(runes)
	if n == 0 {
		return 0, 0, nil
	}
	hitStart, hitEnd = clampHit(n, hitStart, hitEnd)
	mid := hitStart
	if hitEnd > hitStart {
		mid = (hitStart + hitEnd) / 2
	}
	if mid >= n {
		mid = n - 1
	}
	if mid < 0 {
		mid = 0
	}
	coreLo, coreHi := mid, mid+1
	if hitEnd > hitStart {
		ok, err := tokenFit(string(runes[hitStart:hitEnd]))
		if err != nil {
			return 0, 0, err
		}
		if ok {
			coreLo, coreHi = hitStart, hitEnd
		}
	}
	if mid < coreLo {
		coreLo = mid
	}
	if mid >= coreHi {
		coreHi = mid + 1
	}
	maxExtra := coreLo
	if n-coreHi > maxExtra {
		maxExtra = n - coreHi
	}
	best := 0
	low, high := 0, maxExtra
	for low <= high {
		extra := low + (high-low)/2
		a, b := coreLo-extra, coreHi+extra
		if a < 0 {
			a = 0
		}
		if b > n {
			b = n
		}
		ok, err := tokenFit(string(runes[a:b]))
		if err != nil {
			return 0, 0, err
		}
		if ok {
			best = extra
			low = extra + 1
		} else {
			high = extra - 1
		}
	}
	lo, hi := coreLo-best, coreHi+best
	if lo < 0 {
		lo = 0
	}
	if hi > n {
		hi = n
	}
	return extendWindow(runes, lo, hi)
}

func extendWindow(runes []rune, lo, hi int) (int, int, error) {
	n := len(runes)
	right, err := maxExtend(runes, lo, hi, true)
	if err != nil {
		return 0, 0, err
	}
	hi += right
	if hi > n {
		hi = n
	}
	left, err := maxExtend(runes, lo, hi, false)
	if err != nil {
		return 0, 0, err
	}
	lo -= left
	if lo < 0 {
		lo = 0
	}
	return lo, hi, nil
}

func maxExtend(runes []rune, lo, hi int, right bool) (int, error) {
	limit := lo
	if right {
		limit = len(runes) - hi
	}
	best := 0
	low, high := 0, limit
	for low <= high {
		mid := low + (high-low)/2
		a, b := lo, hi
		if right {
			b = hi + mid
		} else {
			a = lo - mid
		}
		ok, err := tokenFit(string(runes[a:b]))
		if err != nil {
			return 0, err
		}
		if ok {
			best = mid
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return best, nil
}

func tokenFit(text string) (bool, error) {
	n, err := countTokens(text)
	if err != nil {
		return false, err
	}
	return n <= MaxTokens, nil
}

func clampHit(n, start, end int) (int, int) {
	if start < 0 {
		start = 0
	}
	if end > n {
		end = n
	}
	if start > n {
		start = n
	}
	if end < start {
		end = start
	}
	return start, end
}

func countTokens(text string) (int, error) {
	n, err := chunk.Count(text)
	if err != nil {
		return 0, fmt.Errorf("reading: count tokens: %w", err)
	}
	return n, nil
}

// CountTokens is the token count `Select` budgets against, exported so a caller
// that assembles its own context measures text the same way this package does.
func CountTokens(text string) (int, error) { return countTokens(text) }

func copyPath(path []string) []string {
	if len(path) == 0 {
		return []string{}
	}
	return append([]string{}, path...)
}

func charSpan(path []string, start, end int) Span {
	return Span{SectionPath: path, StartChar: &start, EndChar: &end}
}

func msSpan(start, end int64) Span {
	return Span{StartMs: &start, EndMs: &end}
}

func dist(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}
