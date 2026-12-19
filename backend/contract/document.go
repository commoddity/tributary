// Package contract defines the v1 document a provider pushes, validates the
// raw JSON at the boundary, and normalizes the result. It performs no I/O.
package contract

import (
	"strings"
	"time"
)

// Kind is the document kind.
type Kind string

// Document kinds.
const (
	KindArticle        Kind = "article"
	KindPodcastEpisode Kind = "podcast_episode"
	KindVideo          Kind = "video"
	KindBook           Kind = "book"
	KindReport         Kind = "report"
	KindDocumentary    Kind = "documentary"
	KindOther          Kind = "other"
)

var kinds = []Kind{KindArticle, KindPodcastEpisode, KindVideo, KindBook, KindReport, KindDocumentary, KindOther}

// Code is a stable machine code for one validation failure.
type Code string

// Validation codes.
const (
	CodeTooLarge        Code = "too_large"
	CodeInvalidUTF8     Code = "invalid_utf8"
	CodeInvalidJSON     Code = "invalid_json"
	CodeUnknownField    Code = "unknown_field"
	CodeRequired        Code = "required"
	CodeInvalidType     Code = "invalid_type"
	CodeInvalidEnum     Code = "invalid_enum"
	CodeInvalidTime     Code = "invalid_time"
	CodeInvalidLanguage Code = "invalid_language"
	CodeInvalidURL      Code = "invalid_url"
	CodeEmptyContent    Code = "empty_content"
	CodeBothContent     Code = "both_content"
	CodeInvalidSegment  Code = "invalid_segment"
	CodeInvalidValue    Code = "invalid_value"
	CodeInvalidLimit    Code = "invalid_limit"
)

// Violation is one validation failure. Path is a JSON Pointer into the
// document, empty when the body never became an object.
type Violation struct {
	Code    Code
	Path    string
	Message string
}

// Error lists every violation found in one document, in field order.
type Error struct {
	Violations []Violation
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	msgs := make([]string, len(e.Violations))
	for i, v := range e.Violations {
		msgs[i] = v.Message
	}
	return strings.Join(msgs, "; ")
}

// Source is where the document was published.
type Source struct {
	ID, Name, URL string
}

// Topic is a provider-assigned topic.
type Topic struct {
	Slug, Name, Category string
}

// Section is one block of text. StartChar and EndChar are Unicode code-point
// offsets set by Normalize.
type Section struct {
	Path               []string
	Title, Text        string
	StartChar, EndChar int
	Attribution        *Attribution
	// Paragraphs carries source block paragraphs during extraction. It is not
	// serialized; ParagraphStarts is what persists.
	Paragraphs        []string
	ParagraphStarts   []int
	ParagraphHeadings []int
	HeadingStarts     []int
}

// Attribution names the work a section reproduces and its authors.
type Attribution struct {
	Work    string
	Authors []string
}

// Word is one timed word inside a segment.
type Word struct {
	Text           string
	StartMs, EndMs int64
}

// Segment is one timed span of a transcript.
type Segment struct {
	StartMs, EndMs int64
	Speaker        *string
	Text           string
	Words          []Word
}

// DatePrecision says how much of a publication date the source stated.
type DatePrecision string

// Date precision values. Unknown is recorded when the source stated no date.
const (
	PrecisionYear    DatePrecision = "year"
	PrecisionMonth   DatePrecision = "month"
	PrecisionDay     DatePrecision = "day"
	PrecisionUnknown DatePrecision = "unknown"
)

// Document is a v1 document. Exactly one of Sections and Segments is non-nil.
type Document struct {
	Provider, ExternalID, Title string
	Kind                        Kind
	Authors                     []string
	Source                      Source
	PublishedAt                 *time.Time
	DatePrecision               DatePrecision
	UpdatedAt                   time.Time
	Language, CanonicalURL      *string
	MediaURL, Summary           *string
	DurationS                   *int
	Topics                      []Topic
	Sections                    []Section
	Segments                    []Segment
	Translator, Edition         *string
	IsJournalism                bool
}
