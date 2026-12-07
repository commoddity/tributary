package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/language"

	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/search"
)

// UnderstandFilters carries optional search filters from the utility model.
type UnderstandFilters struct {
	Kinds           []string `json:"kinds"`
	Topics          []string `json:"topics"`
	Sources         []string `json:"sources"`
	Language        string   `json:"language"`
	Provider        string   `json:"provider"`
	DocumentIDs     []int64  `json:"document_ids"`
	PublishedAfter  string   `json:"published_after"`
	PublishedBefore string   `json:"published_before"`
}

// UnderstandResult is the parsed utility output.
type UnderstandResult struct {
	Rewrites []string
	Filters  UnderstandFilters
}

// ShouldSkipUnderstand reports whether the utility step can be skipped.
func ShouldSkipUnderstand(question string) bool {
	return search.AlnumCount(strings.TrimSpace(question)) < 8
}

// Understand calls the utility model unless the question is short.
func Understand(ctx context.Context, chain *model.Chain, prompt string, question string, version string, log *slog.Logger) UnderstandResult {
	if ShouldSkipUnderstand(question) {
		return UnderstandResult{}
	}
	resp, err := chain.Generate(ctx, model.GenerateRequest{
		Role:     model.RoleUtility,
		Messages: []model.Message{{Role: "user", Content: fmt.Sprintf("%s\n\nQuestion:\n%s", prompt, question)}},
		Extra:    map[string]any{"prompt_version": version},
		// A structured caller: the answer is JSON, and a legitimately small one
		// (empty rewrites, no filters) must not be read as a model that said
		// nothing. The parser decides whether the shape is usable.
		AllowShort: true,
	})
	if err != nil {
		log.Warn("understand_failed", slog.String("error", err.Error()))
		return UnderstandResult{}
	}
	var raw struct {
		Rewrites []string          `json:"rewrites"`
		Filters  UnderstandFilters `json:"filters"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(resp.Text)), &raw); err != nil {
		log.Warn("understand_bad_json", slog.String("error", err.Error()))
		return UnderstandResult{}
	}
	if len(raw.Rewrites) > 3 {
		log.Warn("understand_too_many_rewrites")
		raw.Rewrites = raw.Rewrites[:3]
	}
	raw.Rewrites = usableRewrites(raw.Rewrites, log)
	return UnderstandResult{Rewrites: raw.Rewrites, Filters: raw.Filters}
}

// maxRewriteRunes bounds a rewrite. A search query is a phrase; anything longer
// is the model answering the question instead of rewriting it for retrieval.
const maxRewriteRunes = 300

// usableRewrites keeps only rewrites that are plausibly search queries.
//
// The utility model sometimes answers the question instead of producing a query:
// for a question about the Grundrisse it returned a paragraph of dialectics
// analysis as one "rewrite". Passing that to search is worse than passing
// nothing, because a long prose query matches no chunk and the whole answer
// collapses to "the corpus does not cover this". A rewrite is an optimisation,
// so an unusable one is dropped and the original question still runs.
func usableRewrites(in []string, log *slog.Logger) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, raw := range in {
		q := strings.TrimSpace(raw)
		if q == "" {
			continue
		}
		if utf8.RuneCountInString(q) > maxRewriteRunes {
			log.Warn("understand_rewrite_too_long", slog.Int("runes", utf8.RuneCountInString(q)))
			continue
		}
		// A sentence with terminal punctuation is prose, not a query.
		if strings.ContainsAny(q, "!?") || strings.HasSuffix(q, ".") {
			log.Warn("understand_rewrite_is_prose")
			continue
		}
		// A query made only of function words matches almost every document.
		// Measured: a full question sentence ranked a gold document at 21 while its
		// keywords ranked it at 1, because the connective words dominated the match.
		if !hasDiscriminatingTerm(q) {
			log.Warn("understand_rewrite_no_terms")
			continue
		}
		if _, dup := seen[q]; dup {
			continue
		}
		seen[q] = struct{}{}
		out = append(out, q)
	}
	return out
}

// queryStopwords are the function words that carry no discriminating power in a
// search query.
//
// The list is deliberately small and closed. It covers interrogative scaffolding and
// the highest-frequency English function words, which is what a question's phrasing
// contributes. Anything subject-specific — including a term of art that happens to be
// common in the corpus — must survive: dropping a real term costs recall, while
// keeping a function word costs a little precision.
var queryStopwords = map[string]bool{
	"a": true, "about": true, "after": true, "all": true, "also": true, "an": true,
	"and": true, "any": true, "are": true, "as": true, "at": true, "be": true,
	"because": true, "been": true, "between": true, "both": true, "but": true,
	"by": true, "can": true, "could": true, "did": true, "do": true, "does": true,
	"each": true, "for": true, "from": true, "had": true, "has": true, "have": true,
	"how": true, "if": true, "in": true, "into": true, "is": true, "it": true,
	"its": true, "may": true, "might": true, "more": true, "most": true, "must": true,
	"not": true, "of": true, "on": true, "or": true, "other": true, "should": true,
	"so": true, "some": true, "such": true, "than": true, "that": true, "the": true,
	"their": true, "them": true, "then": true, "there": true, "these": true,
	"they": true, "this": true, "those": true, "to": true, "under": true, "upon": true,
	"was": true, "were": true, "what": true, "when": true, "where": true,
	"whether": true, "which": true, "while": true, "who": true, "whom": true,
	"whose": true, "why": true, "will": true, "with": true, "would": true,
	"you": true, "your": true,
}

// hasDiscriminatingTerm reports whether a query contains any word that could
// distinguish one document from another.
func hasDiscriminatingTerm(query string) bool {
	for _, field := range strings.FieldsFunc(strings.ToLower(query), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if field == "" {
			continue
		}
		if !queryStopwords[field] {
			return true
		}
	}
	return false
}

// rewriteSearchQueries decides which queries one retrieval runs.
//
// The rewrites go first and the original question last, because fusion rewards a
// document found by more queries: putting the rewritten terms ahead means a document
// that matches the *content* outranks one that matches the question's phrasing. The
// question is kept as a safety net — a rewrite model that produced only a narrow
// query would otherwise lose recall entirely — but it is the fallback, not the lead.
func rewriteSearchQueries(question string, rewrites []string) []string {
	out := make([]string, 0, len(rewrites)+1)
	for _, r := range rewrites {
		if q := strings.TrimSpace(r); q != "" {
			out = append(out, q)
		}
	}
	if q := strings.TrimSpace(question); q != "" {
		out = append(out, q)
	}
	return out
}

// MergeFilters overlays model filters onto caller filters.
// MergeFilters layers the utility model's filters over the caller's.
//
// Every model-authored value is sanitised first. A model writes filter values
// from the question's wording rather than from the corpus's controlled
// vocabulary: a measured answer returned {"topics":["media framing","Cuba"]},
// which are sensible subjects but not slugs. Passing those to search returns
// invalid_topic, and that error fails the entire answer over a hint the model
// offered. A filter is an optimisation, so an unusable one is dropped and the
// search runs unfiltered rather than the answer failing.
func MergeFilters(base search.SearchRequest, extra UnderstandFilters) search.SearchRequest {
	out := base
	if topics := usableTopics(extra.Topics); len(topics) > 0 {
		out.Topics = topics
	}
	if kinds := usableKinds(extra.Kinds); len(kinds) > 0 {
		out.Kinds = kinds
	}
	if len(extra.Sources) > 0 {
		out.Sources = append([]string(nil), extra.Sources...)
	}
	if usableLanguage(extra.Language) {
		out.Language = extra.Language
	}
	if extra.Provider != "" {
		out.Provider = extra.Provider
	}
	if len(extra.DocumentIDs) > 0 {
		out.DocumentIDs = append([]int64(nil), extra.DocumentIDs...)
	}
	if extra.PublishedAfter != "" {
		if t, err := time.Parse(time.RFC3339, extra.PublishedAfter); err == nil {
			out.PublishedAfter = &t
		}
	}
	if extra.PublishedBefore != "" {
		if t, err := time.Parse(time.RFC3339, extra.PublishedBefore); err == nil {
			out.PublishedBefore = &t
		}
	}
	return out

}

// topicSlugPattern is the slug shape search accepts, repeated here so a
// model-authored value can be normalised before it is ever validated.
var topicSlugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// usableTopics normalises each value to a slug, drops what cannot become one,
// and removes duplicates. Order is preserved so the model's first choice wins.
func usableTopics(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, raw := range in {
		slug := slugifyTopic(raw)
		if slug == "" {
			continue
		}
		if _, dup := seen[slug]; dup {
			continue
		}
		seen[slug] = struct{}{}
		out = append(out, slug)
	}
	return out
}

// slugifyTopic lowercases a value and joins its words with hyphens, so
// "Media Framing" becomes "media-framing". It returns empty when nothing usable
// survives, which the caller treats as "no topic filter".
func slugifyTopic(raw string) string {
	var b strings.Builder
	lastHyphen := false
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastHyphen = false
		default:
			if b.Len() > 0 && !lastHyphen {
				b.WriteByte('-')
				lastHyphen = true
			}
		}
	}
	slug := strings.Trim(b.String(), "-")
	if len(slug) > maxTopicSlugLen || !topicSlugPattern.MatchString(slug) {
		return ""
	}
	return slug
}

// maxTopicSlugLen mirrors the limit search enforces.
const maxTopicSlugLen = 64

// usableKinds keeps only kinds the corpus defines, dropping duplicates.
func usableKinds(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, kind := range in {
		switch contract.Kind(kind) {
		case contract.KindArticle, contract.KindPodcastEpisode, contract.KindVideo,
			contract.KindBook, contract.KindReport, contract.KindDocumentary, contract.KindOther:
		default:
			continue
		}
		if _, dup := seen[kind]; dup {
			continue
		}
		seen[kind] = struct{}{}
		out = append(out, kind)
	}
	return out
}

// usableLanguage reports whether a model-authored tag is one search will accept.
func usableLanguage(raw string) bool {
	if raw == "" {
		return false
	}
	if !languageTagPattern.MatchString(raw) {
		return false
	}
	tag, err := language.Parse(raw)
	return err == nil && tag != language.Und
}

var languageTagPattern = regexp.MustCompile(`^[A-Za-z]{2,3}(?:-[A-Za-z0-9]{2,8}){0,3}$`)
