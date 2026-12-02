package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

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
	return UnderstandResult{Rewrites: raw.Rewrites, Filters: raw.Filters}
}

// MergeFilters overlays model filters onto caller filters.
func MergeFilters(base search.SearchRequest, extra UnderstandFilters) search.SearchRequest {
	out := base
	if len(extra.Kinds) > 0 {
		out.Kinds = append([]string(nil), extra.Kinds...)
	}
	if len(extra.Topics) > 0 {
		out.Topics = append([]string(nil), extra.Topics...)
	}
	if len(extra.Sources) > 0 {
		out.Sources = append([]string(nil), extra.Sources...)
	}
	if extra.Language != "" {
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
