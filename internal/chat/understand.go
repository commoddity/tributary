package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/language"

	"github.com/commoddity/tributary/internal/contract"
	"github.com/commoddity/tributary/internal/model"
	"github.com/commoddity/tributary/internal/search"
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
		if _, dup := seen[q]; dup {
			continue
		}
		seen[q] = struct{}{}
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
