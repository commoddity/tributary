package search

import (
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/commoddity/tributary/backend/contract"
	"golang.org/x/text/language"
)

const (
	maxTopics      = 32
	maxTopicLen    = 64
	maxSources     = 32
	maxSourceLen   = 128
	maxProviderLen = 64
	maxDocumentIDs = 100
	// maxAPIResults is the ceiling for a public search: what a person asked for
	// and a UI can show.
	maxAPIResults = 20
	// maxHarvestResults is the ceiling when a request has taken over the
	// per-document cap, which only the research harvest does. It has to be large
	// enough to read a meaningful slice of one book.
	maxHarvestResults = 60
)

// Code is a validation failure a caller can branch on.
type Code string

// Validation codes.
const (
	CodeEmptyQuery        Code = "empty_query"
	CodeQueryTooLong      Code = "query_too_long"
	CodeInvalidKind       Code = "invalid_kind"
	CodeInvalidTopic      Code = "invalid_topic"
	CodeInvalidSource     Code = "invalid_source"
	CodeInvalidLanguage   Code = "invalid_language"
	CodeInvalidProvider   Code = "invalid_provider"
	CodeInvalidDocumentID Code = "invalid_document_id"
	CodeInvalidDates      Code = "invalid_dates"
	CodeInvalidLimit      Code = "invalid_limit"
	CodeInvalidSection    Code = "invalid_section"
)

// Error is one rejected search request.
type Error struct {
	Code Code
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return "search: " + string(e.Code)
}

// SearchRequest is one retrieval query and its filters.
type SearchRequest struct {
	Query              string
	Kinds              []string
	PublishedAfter     *time.Time
	PublishedBefore    *time.Time
	Topics             []string
	Sources            []string
	Language           string
	Provider           string
	DocumentIDs        []int64
	ExcludeDocumentIDs []int64
	Limit              int
	SkipRerank         bool
	// ProseOnly excludes index, contents, bibliography and similar apparatus.
	ProseOnly   bool
	ExcludeNews bool
	NewsOnly    bool
	// MaxPerDocument overrides the configured per-document cap for this request.
	MaxPerDocument int
}

// MaxPerDocumentUnlimited removes the per-document cap for one request.
const MaxPerDocumentUnlimited = -1

var (
	topicSlug       = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	languagePattern = regexp.MustCompile(`^[A-Za-z]{2,3}(?:-[A-Za-z0-9]{2,8}){0,3}$`)
)

// AlnumCount counts Unicode letters and digits in s.
func AlnumCount(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

// Validate trims the query and rejects filters that are not safe to run.
func Validate(req SearchRequest, maxQueryBytes int) (SearchRequest, error) {
	req.Query = strings.TrimSpace(req.Query)
	if req.Query == "" {
		return req, &Error{Code: CodeEmptyQuery}
	}
	if len(req.Query) > maxQueryBytes {
		return req, &Error{Code: CodeQueryTooLong}
	}
	maxLimit := maxAPIResults
	if req.MaxPerDocument != 0 {
		maxLimit = maxHarvestResults
	}
	if req.Limit < 0 || req.Limit > maxLimit {
		return req, &Error{Code: CodeInvalidLimit}
	}
	seenKind := make(map[string]struct{}, len(req.Kinds))
	for _, kind := range req.Kinds {
		if _, ok := seenKind[kind]; ok || !knownKind(kind) {
			return req, &Error{Code: CodeInvalidKind}
		}
		seenKind[kind] = struct{}{}
	}
	if req.PublishedAfter != nil && req.PublishedBefore != nil && req.PublishedAfter.After(*req.PublishedBefore) {
		return req, &Error{Code: CodeInvalidDates}
	}
	if len(req.Topics) > maxTopics {
		return req, &Error{Code: CodeInvalidTopic}
	}
	seenTopic := make(map[string]struct{}, len(req.Topics))
	for _, slug := range req.Topics {
		if len(slug) > maxTopicLen || !topicSlug.MatchString(slug) {
			return req, &Error{Code: CodeInvalidTopic}
		}
		if _, ok := seenTopic[slug]; ok {
			return req, &Error{Code: CodeInvalidTopic}
		}
		seenTopic[slug] = struct{}{}
	}
	if len(req.Sources) > maxSources {
		return req, &Error{Code: CodeInvalidSource}
	}
	for _, source := range req.Sources {
		if source == "" || len(source) > maxSourceLen {
			return req, &Error{Code: CodeInvalidSource}
		}
	}
	if req.Language != "" {
		tag, err := language.Parse(req.Language)
		if err != nil || tag == language.Und || !languagePattern.MatchString(req.Language) {
			return req, &Error{Code: CodeInvalidLanguage}
		}
	}
	if len(req.Provider) > maxProviderLen {
		return req, &Error{Code: CodeInvalidProvider}
	}
	if len(req.DocumentIDs) > maxDocumentIDs {
		return req, &Error{Code: CodeInvalidDocumentID}
	}
	for _, id := range req.DocumentIDs {
		if id <= 0 {
			return req, &Error{Code: CodeInvalidDocumentID}
		}
	}
	if len(req.ExcludeDocumentIDs) > maxDocumentIDs {
		return req, &Error{Code: CodeInvalidDocumentID}
	}
	for _, id := range req.ExcludeDocumentIDs {
		if id <= 0 {
			return req, &Error{Code: CodeInvalidDocumentID}
		}
	}
	return req, nil
}

func knownKind(s string) bool {
	switch contract.Kind(s) {
	case contract.KindArticle, contract.KindPodcastEpisode, contract.KindVideo,
		contract.KindBook, contract.KindReport, contract.KindDocumentary, contract.KindOther:
		return true
	default:
		return false
	}
}
