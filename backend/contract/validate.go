package contract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/language"
)

// These patterns match schemas/document.v1.json.
var (
	slugPattern     = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	languagePattern = regexp.MustCompile(`^[A-Za-z]{2,3}(?:-[A-Za-z0-9]{2,8}){0,3}$`)
	urlPattern      = regexp.MustCompile(`^https?://[A-Za-z0-9.-]+(?::[0-9]{1,5})?(?:/[^\s]*)?$`)
	dateTimePattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\.[0-9]+)?(?:Z|[+-][0-9]{2}:[0-9]{2})$`)
	datePattern     = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
	monthPattern    = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}$`)
	yearPattern     = regexp.MustCompile(`^[0-9]{4}$`)
)

const (
	maxDurationS = 604_800
	maxURLLen    = 2048
)

type object = map[string]json.RawMessage

// Validate decodes one raw JSON document and checks it against the v1
// contract. It does not normalize. A nil *Error is success; otherwise the
// Document is zero and the error lists every violation in field order.
func Validate(raw []byte, maxBytes int) (Document, *Error) {
	if maxBytes < 1 {
		return Document{}, single(CodeInvalidLimit, "invalid document byte limit")
	}
	if len(raw) > maxBytes {
		return Document{}, single(CodeTooLarge, fmt.Sprintf("document exceeds %d bytes", maxBytes))
	}
	if !utf8.Valid(raw) {
		return Document{}, single(CodeInvalidUTF8, "document is not valid UTF-8")
	}
	var obj object
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&obj); err != nil || obj == nil {
		return Document{}, single(CodeInvalidJSON, "document is not a JSON object")
	}
	if _, err := dec.Token(); err != io.EOF {
		return Document{}, single(CodeInvalidJSON, "document is not a JSON object")
	}

	v := &validator{}
	doc := v.document(obj)
	if len(v.violations) > 0 {
		return Document{}, &Error{Violations: v.violations}
	}
	return doc, nil
}

func single(code Code, msg string) *Error {
	return &Error{Violations: []Violation{{Code: code, Message: msg}}}
}

type validator struct {
	violations []Violation
}

func (v *validator) add(code Code, path, msg string) {
	v.violations = append(v.violations, Violation{Code: code, Path: path, Message: msg})
}

func (v *validator) invalid(path string) { v.add(CodeInvalidValue, path, "invalid value at "+path) }

func (v *validator) document(obj object) Document {
	v.unknown("", obj, "provider", "external_id", "kind", "title", "authors", "source", "published_at",
		"date_precision",
		"language", "canonical_url", "media_url", "duration_s", "topics", "summary", "updated_at", "sections", "segments",
		"translator", "edition", "is_journalism")

	var doc Document
	if s, ok := v.requiredString(obj, "", "provider"); ok {
		if v.text("/provider", s, 1, 64, false) && !slugPattern.MatchString(s) {
			v.invalid("/provider")
		}
		doc.Provider = s
	}
	if s, ok := v.requiredString(obj, "", "external_id"); ok {
		v.text("/external_id", s, 1, 512, true)
		doc.ExternalID = s
	}
	if s, ok := v.requiredString(obj, "", "kind"); ok {
		if !slices.Contains(kinds, Kind(s)) {
			v.add(CodeInvalidEnum, "/kind", "invalid kind")
		}
		doc.Kind = Kind(s)
	}
	if s, ok := v.requiredString(obj, "", "title"); ok {
		v.text("/title", s, 1, 1024, true)
		doc.Title = s
	}
	if items, ok := v.requiredArray(obj, "", "authors"); ok {
		if len(items) > 64 {
			v.invalid("/authors")
		}
		doc.Authors = make([]string, 0, len(items))
		for i, item := range items {
			path := fmt.Sprintf("/authors/%d", i)
			if s, ok := v.str(path, item); ok {
				v.text(path, s, 1, 256, true)
				doc.Authors = append(doc.Authors, s)
			}
		}
	}
	if src, ok := v.requiredObject(obj, "", "source"); ok {
		v.unknown("/source", src, "id", "name", "url")
		if s, ok := v.requiredString(src, "/source", "id"); ok {
			v.text("/source/id", s, 1, 128, true)
			doc.Source.ID = s
		}
		if s, ok := v.requiredString(src, "/source", "name"); ok {
			v.text("/source/name", s, 1, 256, true)
			doc.Source.Name = s
		}
		if s, ok := v.requiredString(src, "/source", "url"); ok {
			v.checkURL("/source/url", s)
			doc.Source.URL = s
		}
	}
	if s, ok := v.optionalString(obj, "published_at"); ok {
		t := v.timestamp("/published_at", s, true)
		doc.PublishedAt = &t
	}
	doc.DatePrecision = v.datePrecision(obj, doc.PublishedAt != nil)
	if s, ok := v.optionalString(obj, "language"); ok {
		if !languagePattern.MatchString(s) {
			v.add(CodeInvalidLanguage, "/language", "invalid language")
		} else if tag, err := language.Parse(s); err != nil || tag == language.Und {
			v.add(CodeInvalidLanguage, "/language", "invalid language")
		}
		doc.Language = &s
	}
	if s, ok := v.optionalString(obj, "canonical_url"); ok {
		v.checkURL("/canonical_url", s)
		doc.CanonicalURL = &s
	}
	if s, ok := v.optionalString(obj, "translator"); ok {
		doc.Translator = &s
	}
	if s, ok := v.optionalString(obj, "edition"); ok {
		doc.Edition = &s
	}
	if raw, ok := obj["is_journalism"]; ok && !isNull(raw) {
		if b, ok := v.boolean("/is_journalism", raw); ok {
			doc.IsJournalism = b
		}
	}
	if doc.Kind != KindBook && doc.Kind != "" {
		if doc.Translator != nil {
			v.add(CodeInvalidValue, "/translator", "translator is only valid on kind book")
		}
		if doc.Edition != nil {
			v.add(CodeInvalidValue, "/edition", "edition is only valid on kind book")
		}
	}
	if s, ok := v.optionalString(obj, "media_url"); ok {
		v.checkURL("/media_url", s)
		doc.MediaURL = &s
	}
	if raw, ok := obj["duration_s"]; ok && !isNull(raw) {
		if n, ok := v.integer("/duration_s", raw); ok {
			if n < 1 || n > maxDurationS {
				v.invalid("/duration_s")
			}
			d := int(n)
			doc.DurationS = &d
		}
	}
	if items, ok := v.requiredArray(obj, "", "topics"); ok {
		doc.Topics = v.topics(items)
	}
	if s, ok := v.optionalString(obj, "summary"); ok {
		v.text("/summary", s, 1, 4000, true)
		doc.Summary = &s
	}
	if s, ok := v.requiredString(obj, "", "updated_at"); ok {
		doc.UpdatedAt = v.timestamp("/updated_at", s, false)
	}
	if doc.PublishedAt != nil && !doc.UpdatedAt.IsZero() && doc.PublishedAt.After(doc.UpdatedAt) {
		v.add(CodeInvalidTime, "/published_at", "published_at is after updated_at")
	}
	v.content(obj, &doc)
	v.canonicalRequired(&doc)
	return doc
}

// canonicalRequired reports a missing canonical_url for every kind except
// "other". It runs last and stays silent when the document already failed,
// because reporting a missing URL beside a missing title is noise.
func (v *validator) canonicalRequired(doc *Document) {
	if doc.Kind == "" || doc.Kind == KindOther || len(v.violations) > 0 {
		return
	}
	if doc.CanonicalURL == nil {
		v.add(CodeRequired, "/canonical_url", "missing canonical_url for kind "+string(doc.Kind))
	}
}

func (v *validator) topics(items []json.RawMessage) []Topic {
	if len(items) > 32 {
		v.invalid("/topics")
	}
	out := make([]Topic, 0, len(items))
	seen := map[string]bool{}
	for i, item := range items {
		path := fmt.Sprintf("/topics/%d", i)
		t, ok := v.object(path, item)
		if !ok {
			continue
		}
		v.unknown(path, t, "slug", "name", "category")
		var topic Topic
		if s, ok := v.requiredString(t, path, "slug"); ok {
			if v.text(path+"/slug", s, 1, 64, false) && (!slugPattern.MatchString(s) || seen[s]) {
				v.invalid(path + "/slug")
			}
			seen[s] = true
			topic.Slug = s
		}
		if s, ok := v.requiredString(t, path, "name"); ok {
			v.text(path+"/name", s, 1, 128, true)
			topic.Name = s
		}
		if s, ok := v.requiredString(t, path, "category"); ok {
			v.text(path+"/category", s, 1, 64, true)
			topic.Category = s
		}
		out = append(out, topic)
	}
	return out
}

func (v *validator) content(obj object, doc *Document) {
	_, hasSections := obj["sections"]
	_, hasSegments := obj["segments"]
	switch {
	case hasSections && hasSegments:
		v.add(CodeBothContent, "", "document has both sections and segments")
		return
	case !hasSections && !hasSegments:
		v.add(CodeEmptyContent, "", "document has no content")
		return
	}
	before := len(v.violations)
	var texts []string
	path := "/segments"
	if hasSections {
		path = "/sections"
		items, ok := v.requiredArray(obj, "", "sections")
		if !ok {
			return
		}
		doc.Sections = make([]Section, 0, len(items))
		for i, item := range items {
			if s, ok := v.section(fmt.Sprintf("/sections/%d", i), item); ok {
				doc.Sections = append(doc.Sections, s)
				texts = append(texts, s.Text)
			}
		}
	} else {
		items, ok := v.requiredArray(obj, "", "segments")
		if !ok {
			return
		}
		doc.Segments = make([]Segment, 0, len(items))
		prevEnd := int64(-1)
		for i, item := range items {
			if s, ok := v.segment(fmt.Sprintf("/segments/%d", i), item, &prevEnd); ok {
				doc.Segments = append(doc.Segments, s)
				texts = append(texts, s.Text)
			}
		}
	}
	if len(v.violations) > before {
		return
	}
	for _, t := range texts {
		if prose(t) != "" {
			return
		}
	}
	v.add(CodeEmptyContent, path, "document has no content")
}

func (v *validator) section(path string, raw json.RawMessage) (Section, bool) {
	obj, ok := v.object(path, raw)
	if !ok {
		return Section{}, false
	}
	v.unknown(path, obj, "path", "title", "text", "attribution", "paragraph_starts", "heading_starts")
	var s Section
	if items, ok := v.requiredArray(obj, path, "path"); ok {
		if len(items) > 16 {
			v.invalid(path + "/path")
		}
		s.Path = make([]string, 0, len(items))
		for i, item := range items {
			p := fmt.Sprintf("%s/path/%d", path, i)
			if h, ok := v.str(p, item); ok {
				v.text(p, h, 1, 256, true)
				s.Path = append(s.Path, h)
			}
		}
	}
	if t, ok := v.requiredString(obj, path, "title"); ok {
		v.text(path+"/title", t, 1, 256, true)
		s.Title = t
	}
	if t, ok := v.requiredString(obj, path, "text"); ok {
		s.Text = t
	}
	if raw, ok := obj["attribution"]; ok && !isNull(raw) {
		s.Attribution = v.attribution(path+"/attribution", raw)
	}
	if raw, ok := obj["paragraph_starts"]; ok && !isNull(raw) {
		s.ParagraphStarts = v.paragraphStarts(path+"/paragraph_starts", raw)
	}
	if raw, ok := obj["heading_starts"]; ok && !isNull(raw) {
		s.HeadingStarts = v.paragraphStarts(path+"/heading_starts", raw)
	}
	return s, true
}

func (v *validator) paragraphStarts(path string, raw json.RawMessage) []int {
	items, ok := v.array(path, raw)
	if !ok {
		return nil
	}
	out := make([]int, 0, len(items))
	prev := -1
	for i, item := range items {
		p := fmt.Sprintf("%s/%d", path, i)
		n, ok := v.integer(p, item)
		if !ok {
			continue
		}
		if n < 0 || (i > 0 && int(n) <= prev) {
			v.invalid(p)
			continue
		}
		prev = int(n)
		out = append(out, int(n))
	}
	return out
}

func (v *validator) attribution(path string, raw json.RawMessage) *Attribution {
	obj, ok := v.object(path, raw)
	if !ok {
		return nil
	}
	v.unknown(path, obj, "work", "authors")
	attr := &Attribution{}
	if work, ok := v.requiredString(obj, path, "work"); ok {
		if v.text(path+"/work", work, 1, 256, true) {
			attr.Work = work
		}
	}
	rawAuthors, ok := obj["authors"]
	if !ok || isNull(rawAuthors) {
		return attr
	}
	items, ok := v.array(path+"/authors", rawAuthors)
	if !ok {
		return attr
	}
	if len(items) > 64 {
		v.invalid(path + "/authors")
		return attr
	}
	attr.Authors = make([]string, 0, len(items))
	for i, item := range items {
		p := fmt.Sprintf("%s/authors/%d", path, i)
		if a, ok := v.str(p, item); ok {
			if v.text(p, a, 1, 256, true) {
				attr.Authors = append(attr.Authors, a)
			}
		}
	}
	return attr
}

// segment checks one segment. prevEnd is the end of the last segment whose
// times were valid, or -1.
func (v *validator) segment(path string, raw json.RawMessage, prevEnd *int64) (Segment, bool) {
	obj, ok := v.object(path, raw)
	if !ok {
		return Segment{}, false
	}
	v.unknown(path, obj, "start_ms", "end_ms", "speaker", "text", "words")
	var s Segment
	start, okStart := v.requiredMs(obj, path, "start_ms")
	end, okEnd := v.requiredMs(obj, path, "end_ms")
	s.StartMs, s.EndMs = start, end
	timed := okStart && okEnd
	if timed {
		if start >= end {
			v.add(CodeInvalidSegment, path, "invalid segment at "+path)
			timed = false
		} else {
			if start < *prevEnd {
				v.add(CodeInvalidSegment, path+"/start_ms", "invalid segment at "+path+"/start_ms")
			}
			*prevEnd = max(*prevEnd, end)
		}
	}
	if sp, ok := v.optionalStringAt(obj, path, "speaker"); ok {
		v.text(path+"/speaker", sp, 1, 128, true)
		s.Speaker = &sp
	}
	if t, ok := v.requiredString(obj, path, "text"); ok {
		s.Text = t
	}
	if raw, ok := obj["words"]; ok {
		wpath := path + "/words"
		items, ok := v.array(wpath, raw)
		if ok && len(items) == 0 {
			v.add(CodeInvalidSegment, wpath, "invalid segment at "+wpath)
		}
		if ok && len(items) > 0 {
			s.Words = v.words(wpath, items, start, end, timed)
		}
	}
	return s, true
}

func (v *validator) words(path string, items []json.RawMessage, segStart, segEnd int64, timed bool) []Word {
	out := make([]Word, 0, len(items))
	prevEnd := int64(-1)
	for i, item := range items {
		p := fmt.Sprintf("%s/%d", path, i)
		obj, ok := v.object(p, item)
		if !ok {
			continue
		}
		v.unknown(p, obj, "w", "start_ms", "end_ms")
		var w Word
		if s, ok := v.requiredString(obj, p, "w"); ok {
			v.text(p+"/w", s, 1, 64, true)
			w.Text = s
		}
		start, okStart := v.requiredMs(obj, p, "start_ms")
		end, okEnd := v.requiredMs(obj, p, "end_ms")
		w.StartMs, w.EndMs = start, end
		if okStart && okEnd {
			switch {
			case start >= end, timed && (start < segStart || end > segEnd):
				v.add(CodeInvalidSegment, p, "invalid segment at "+p)
			case start < prevEnd:
				v.add(CodeInvalidSegment, p+"/start_ms", "invalid segment at "+p+"/start_ms")
			}
			if start < end {
				prevEnd = max(prevEnd, end)
			}
		}
		out = append(out, w)
	}
	return out
}

// unknown reports keys of obj not in known, sorted by key.
func (v *validator) unknown(path string, obj object, known ...string) {
	var extra []string
	for k := range obj {
		if !slices.Contains(known, k) {
			extra = append(extra, k)
		}
	}
	slices.Sort(extra)
	for _, k := range extra {
		p := path + "/" + pointerEscape(k)
		v.add(CodeUnknownField, p, "unknown field "+p)
	}
}

func pointerEscape(key string) string {
	return strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
}

// required returns the value of a key that must be present and not null.
func (v *validator) required(obj object, parent, key string) (json.RawMessage, string, bool) {
	path := parent + "/" + key
	raw, ok := obj[key]
	if !ok || isNull(raw) {
		v.add(CodeRequired, path, "missing "+path)
		return nil, path, false
	}
	return raw, path, true
}

func (v *validator) requiredString(obj object, parent, key string) (string, bool) {
	raw, path, ok := v.required(obj, parent, key)
	if !ok {
		return "", false
	}
	return v.str(path, raw)
}

func (v *validator) requiredArray(obj object, parent, key string) ([]json.RawMessage, bool) {
	raw, path, ok := v.required(obj, parent, key)
	if !ok {
		return nil, false
	}
	return v.array(path, raw)
}

func (v *validator) requiredObject(obj object, parent, key string) (object, bool) {
	raw, path, ok := v.required(obj, parent, key)
	if !ok {
		return nil, false
	}
	return v.object(path, raw)
}

// requiredMs returns a millisecond time that must be an integer >= 0.
func (v *validator) requiredMs(obj object, parent, key string) (int64, bool) {
	raw, path, ok := v.required(obj, parent, key)
	if !ok {
		return 0, false
	}
	n, ok := v.integer(path, raw)
	if ok && n < 0 {
		v.invalid(path)
		return n, false
	}
	return n, ok
}

// optionalString returns a top-level string that may be absent or null.
func (v *validator) optionalString(obj object, key string) (string, bool) {
	return v.optionalStringAt(obj, "", key)
}

func (v *validator) optionalStringAt(obj object, parent, key string) (string, bool) {
	raw, ok := obj[key]
	if !ok || isNull(raw) {
		return "", false
	}
	return v.str(parent+"/"+key, raw)
}

func (v *validator) str(path string, raw json.RawMessage) (string, bool) {
	var s string
	if jsonType(raw) != '"' || json.Unmarshal(raw, &s) != nil {
		v.add(CodeInvalidType, path, "invalid type at "+path)
		return "", false
	}
	return s, true
}

func (v *validator) array(path string, raw json.RawMessage) ([]json.RawMessage, bool) {
	var items []json.RawMessage
	if jsonType(raw) != '[' || json.Unmarshal(raw, &items) != nil {
		v.add(CodeInvalidType, path, "invalid type at "+path)
		return nil, false
	}
	return items, true
}

func (v *validator) boolean(path string, raw json.RawMessage) (bool, bool) {
	var b bool
	if jsonType(raw) != 'b' || json.Unmarshal(raw, &b) != nil {
		v.add(CodeInvalidType, path, "invalid type at "+path)
		return false, false
	}
	return b, true
}

func (v *validator) object(path string, raw json.RawMessage) (object, bool) {
	var obj object
	if jsonType(raw) != '{' || json.Unmarshal(raw, &obj) != nil {
		v.add(CodeInvalidType, path, "invalid type at "+path)
		return nil, false
	}
	return obj, true
}

// integer accepts any JSON number with no fractional part (1, 1.0, 1e2).
func (v *validator) integer(path string, raw json.RawMessage) (int64, bool) {
	num := json.Number(bytes.TrimSpace(raw))
	if jsonType(raw) != 'n' {
		v.add(CodeInvalidType, path, "invalid type at "+path)
		return 0, false
	}
	if n, err := num.Int64(); err == nil {
		return n, true
	}
	f, err := strconv.ParseFloat(string(num), 64)
	if err != nil || math.IsInf(f, 0) || math.IsNaN(f) || f != math.Trunc(f) {
		v.add(CodeInvalidType, path, "invalid type at "+path)
		return 0, false
	}
	if math.Abs(f) >= 1<<53 {
		v.invalid(path)
		return 0, false
	}
	return int64(f), true
}

// text checks a string length in code points. When plain is set it also
// rejects ASCII controls and leading, trailing, or only Unicode space.
// It reports whether the value passed.
func (v *validator) text(path, s string, minLen, maxLen int, plain bool) bool {
	n := utf8.RuneCountInString(s)
	ok := n >= minLen && n <= maxLen
	if ok && plain {
		ok = strings.TrimFunc(s, unicode.IsSpace) == s && !strings.ContainsFunc(s, isControl)
	}
	if !ok {
		v.invalid(path)
	}
	return ok
}

func isControl(r rune) bool { return r < 0x20 || r == 0x7f }

// ValidURL reports whether s is an absolute http(s) URL under the same rules
// the document contract enforces, so callers at another boundary (the corpus
// manifest) cannot disagree with validation.
func ValidURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil || utf8.RuneCountInString(s) > maxURLLen || !urlPattern.MatchString(s) {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	if u.Hostname() == "" || u.User != nil {
		return false
	}
	if u.Port() != "" {
		port, err := strconv.Atoi(u.Port())
		if err != nil || port < 1 || port > 65_535 {
			return false
		}
	}
	return true
}

func (v *validator) checkURL(path, s string) {
	if !ValidURL(s) {
		v.add(CodeInvalidURL, path, "invalid url at "+path)
	}
}

// datePrecision reads the stated precision, defaulting to day when a date is
// present and unknown when published_at is absent or null.
func (v *validator) datePrecision(obj object, hasDate bool) DatePrecision {
	raw, ok := obj["date_precision"]
	if !ok || isNull(raw) {
		if !hasDate {
			return PrecisionUnknown
		}
		if s, ok := obj["published_at"]; ok {
			var pub string
			if json.Unmarshal(s, &pub) == nil {
				switch {
				case yearPattern.MatchString(pub):
					return PrecisionYear
				case monthPattern.MatchString(pub):
					return PrecisionMonth
				}
			}
		}
		return PrecisionDay
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		v.add(CodeInvalidTime, "/date_precision", "invalid date_precision")
		if hasDate {
			return PrecisionDay
		}
		return PrecisionUnknown
	}
	switch p := DatePrecision(s); p {
	case PrecisionYear, PrecisionMonth, PrecisionDay, PrecisionUnknown:
		return p
	default:
		v.add(CodeInvalidTime, "/date_precision", "invalid date_precision")
		if hasDate {
			return PrecisionDay
		}
		return PrecisionUnknown
	}
}

// timestamp parses RFC 3339, and when dateOnly is set also a bare date, a
// year-month (stored as the first), or a bare year (stored as 1 January).
func (v *validator) timestamp(path, s string, dateOnly bool) time.Time {
	if dateTimePattern.MatchString(s) {
		for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
			if t, err := time.Parse(layout, s); err == nil {
				return t.UTC()
			}
		}
	}
	if dateOnly && datePattern.MatchString(s) {
		if t, err := time.Parse(time.DateOnly, s); err == nil {
			return t.UTC()
		}
	}
	if dateOnly && monthPattern.MatchString(s) {
		if t, err := time.Parse("2006-01", s); err == nil {
			return t.UTC()
		}
	}
	if dateOnly && yearPattern.MatchString(s) {
		if t, err := time.Parse("2006", s); err == nil {
			return t.UTC()
		}
	}
	v.add(CodeInvalidTime, path, "invalid time at "+path)
	return time.Time{}
}

func jsonType(raw json.RawMessage) byte {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return 0
	}
	switch c := raw[0]; c {
	case '"', '[', '{':
		return c
	case 't', 'f':
		return 'b'
	case 'n':
		return 0
	default:
		return 'n'
	}
}

func isNull(raw json.RawMessage) bool { return string(bytes.TrimSpace(raw)) == "null" }
