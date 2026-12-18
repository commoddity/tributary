package contract

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

// sectionJoin separates sections when offsets are counted. It belongs to
// neither section.
const sectionJoin = 2

// Normalize returns a copy of doc with NFC strings, collapsed prose
// whitespace, a canonical language tag, and section offsets. It does not
// validate.
func Normalize(doc Document) Document {
	out := doc
	out.Provider = nfc(doc.Provider)
	out.ExternalID = nfc(doc.ExternalID)
	out.Title = nfc(doc.Title)
	out.Authors = nfcAll(doc.Authors)
	out.Source = Source{ID: nfc(doc.Source.ID), Name: nfc(doc.Source.Name), URL: nfc(doc.Source.URL)}
	out.CanonicalURL = nfcPtr(doc.CanonicalURL)
	out.MediaURL = nfcPtr(doc.MediaURL)
	out.Summary = nfcPtr(doc.Summary)
	out.DurationS = copyPtr(doc.DurationS)
	out.Language = copyPtr(doc.Language)
	if doc.Language != nil {
		if tag, err := language.Parse(*doc.Language); err == nil {
			s := tag.String()
			out.Language = &s
		}
	}
	if doc.Topics != nil {
		out.Topics = make([]Topic, len(doc.Topics))
		for i, t := range doc.Topics {
			out.Topics[i] = Topic{Slug: nfc(t.Slug), Name: nfc(t.Name), Category: nfc(t.Category)}
		}
	}
	if doc.Sections != nil {
		out.Sections = make([]Section, len(doc.Sections))
		cursor := 0
		for i, s := range doc.Sections {
			if i > 0 {
				cursor += sectionJoin
			}
			text := prose(s.Text)
			end := cursor + utf8.RuneCountInString(text)
			headingStarts := s.HeadingStarts
			starts := paragraphStartsFor(s.ParagraphStarts, len([]rune(text)))
			if len(starts) == 0 && len(s.Paragraphs) > 0 {
				if derived, hs, ok := ParagraphStartsWithHeadings(text, s.Paragraphs, s.ParagraphHeadings); ok {
					starts = derived
					if len(headingStarts) == 0 {
						headingStarts = hs
					}
				} else {
					starts = ParagraphStartsFromParagraphs(text, s.Paragraphs)
				}
			}
			if len(starts) == 0 {
				starts = ParagraphStarts(text)
			}
			if len(headingStarts) > 0 {
				headingStarts = FilterHeadingStarts(starts, headingStarts)
			}
			out.Sections[i] = Section{Path: nfcAll(s.Path), Title: nfc(s.Title), Text: text, StartChar: cursor, EndChar: end, Attribution: nfcAttribution(s.Attribution), ParagraphStarts: starts, HeadingStarts: headingStarts}
			cursor = end
		}
	}
	if doc.Segments != nil {
		out.Segments = make([]Segment, len(doc.Segments))
		for i, s := range doc.Segments {
			seg := Segment{StartMs: s.StartMs, EndMs: s.EndMs, Speaker: nfcPtr(s.Speaker), Text: prose(s.Text)}
			if s.Words != nil {
				seg.Words = make([]Word, len(s.Words))
				for j, w := range s.Words {
					seg.Words[j] = Word{Text: nfc(w.Text), StartMs: w.StartMs, EndMs: w.EndMs}
				}
			}
			out.Segments[i] = seg
		}
	}
	return out
}

func nfcAttribution(a *Attribution) *Attribution {
	if a == nil {
		return nil
	}
	out := &Attribution{Work: nfc(a.Work)}
	if a.Authors != nil {
		out.Authors = nfcAll(a.Authors)
	}
	return out
}

// prose normalizes section or segment text: NFC, one space inside a paragraph,
// paragraphs separated by one blank line, case kept.
func prose(s string) string {
	s = norm.NFC.String(s)
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	var paragraphs []string
	var current []string
	flush := func() {
		if p := strings.Join(strings.Fields(strings.Join(current, " ")), " "); p != "" {
			paragraphs = append(paragraphs, p)
		}
		current = current[:0]
	}
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimFunc(line, unicode.IsSpace) == "" {
			flush()
			continue
		}
		current = append(current, line)
	}
	flush()
	return strings.Join(paragraphs, "\n\n")
}

func nfc(s string) string { return norm.NFC.String(s) }

func nfcAll(in []string) []string {
	if in == nil {
		return nil
	}
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = nfc(s)
	}
	return out
}

func nfcPtr(p *string) *string {
	if p == nil {
		return nil
	}
	s := nfc(*p)
	return &s
}

func copyPtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
