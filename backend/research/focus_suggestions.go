package research

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
)

const (
	maxSuggestedBooks    = 3
	maxSuggestedArticles = 3
)

func (s *Service) suggestFocusWorks(ctx context.Context, job store.ResearchJob, plan Plan) *FocusSuggestions {
	started := time.Now().UTC()
	if s.Hub != nil {
		s.Hub.Publish(job.ID.String(), Event{Name: "progress", Detail: map[string]any{
			"job_id": job.ID.String(), "state": string(Planning), "phase": "planning_focus",
			"text": "Searching the library for books and articles…",
		}})
	}
	query := focusSuggestionQuery(plan)
	suggestions := &FocusSuggestions{Books: []planWork{}, Articles: []planWork{}}
	searcher := s.focusSearcher()
	if searcher != nil && strings.TrimSpace(query) != "" {
		excluded := append([]string{}, namedPlanWorks(plan)...)
		excluded = append(excluded, job.FocusWorks...)
		suggestions.Books = s.searchSuggestedWorks(ctx, searcher, query, []string{"book"}, excluded)
		suggestions.Articles = s.searchSuggestedWorks(ctx, searcher, query, []string{"article"}, excluded)
	}
	s.Trace.recordSpan(ctx, s.Log, job.ID, TraceEvent{
		Stage: string(Planning), Kind: "focus_search",
		Payload: map[string]any{
			"query": query, "books": len(suggestions.Books), "articles": len(suggestions.Articles),
		},
	}, started)
	if len(suggestions.Books) == 0 && len(suggestions.Articles) == 0 {
		suggestions.NoneReason = "No books or articles in the library match this plan closely enough to suggest as focus works."
		return suggestions
	}
	if s.Hub != nil {
		s.Hub.Publish(job.ID.String(), Event{Name: "progress", Detail: map[string]any{
			"job_id": job.ID.String(), "state": string(Planning), "phase": "planning_focus",
			"text": "Writing why these works may help…",
		}})
	}
	rationaleStarted := time.Now().UTC()
	summary := s.focusRationale(ctx, job, suggestions)
	s.Trace.recordSpan(ctx, s.Log, job.ID, TraceEvent{
		Stage: string(Planning), Kind: "focus_rationale",
		Payload: map[string]any{
			"books": len(suggestions.Books), "articles": len(suggestions.Articles),
			"summary": summary,
		},
	}, rationaleStarted)
	suggestions.Summary = summary
	return suggestions
}

func (s *Service) focusSearcher() sourceSearcher {
	if searcher, ok := s.Harvest.Store.(sourceSearcher); ok {
		return searcher
	}
	return nil
}

func (s *Service) searchSuggestedWorks(
	ctx context.Context, searcher sourceSearcher, query string, kinds, excluded []string,
) []planWork {
	found, err := searcher.SearchDocuments(ctx, store.SourceQuery{
		Text: query, Kinds: kinds, Excluded: excluded,
		Page: 1, PerPage: maxSuggestedBooks,
	})
	if err != nil {
		return []planWork{}
	}
	out := make([]planWork, 0, maxSuggestedBooks)
	seen := map[string]bool{}
	for _, doc := range found.Works {
		if len(out) >= maxSuggestedBooks {
			break
		}
		key := strings.ToLower(strings.TrimSpace(doc.Title))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, planWork{
			Title: doc.Title, Author: strings.Join(doc.Author, ", "),
			Year: doc.Year, InCorpus: true,
		})
	}
	return out
}

func focusSuggestionQuery(plan Plan) string {
	terms := make([]string, 0, maxPreviewTerms)
	seen := map[string]bool{}
	add := func(raw string) bool {
		clean := strings.ToLower(strings.Trim(raw, "?,.;:!\"'()"))
		if clean == "" || queryStop[clean] || seen[clean] {
			return false
		}
		seen[clean] = true
		terms = append(terms, clean)
		return len(terms) >= maxPreviewTerms
	}
	for _, sub := range plan.SubQuestions {
		for _, field := range strings.Fields(sub.Text) {
			if add(field) {
				return strings.Join(terms, " ")
			}
		}
	}
	for _, concept := range plan.Concepts {
		if isWorkKind(concept.Kind) || strings.EqualFold(strings.TrimSpace(concept.Kind), "actor") {
			continue
		}
		if add(concept.Term) {
			break
		}
	}
	return strings.Join(terms, " ")
}

func namedPlanWorks(plan Plan) []string {
	out := make([]string, 0, len(plan.Concepts))
	for _, concept := range plan.Concepts {
		if !isWorkKind(concept.Kind) {
			continue
		}
		if term := strings.TrimSpace(concept.Term); term != "" {
			out = append(out, term)
		}
	}
	return out
}

func (s *Service) focusRationale(ctx context.Context, job store.ResearchJob, suggestions *FocusSuggestions) string {
	if s.Model != nil {
		titles := make([]string, 0, len(suggestions.Books)+len(suggestions.Articles))
		for _, work := range append(append([]planWork{}, suggestions.Books...), suggestions.Articles...) {
			titles = append(titles, work.Title)
		}
		prompt := fmt.Sprintf(
			"You are helping a reader choose focus works for a research plan.\n\nQuestion: %s\n\nThe library search found these works that relate to the plan but are not yet focus works:\n- %s\n\nWrite 2-3 sentences telling the reader why they may want to add these works as focus works for this research. Do not list the titles; explain their likely contribution to the question. Return only the sentences.",
			job.Question, strings.Join(titles, "\n- "),
		)
		zero := 0.0
		resp, err := s.Model.Generate(ctx, model.GenerateRequest{
			Messages:    []model.Message{{Role: "user", Content: prompt}},
			MaxTokens:   300,
			Role:        model.RoleUtility,
			AllowShort:  true,
			NoThinking:  true,
			Temperature: &zero,
		})
		if err == nil {
			if text := strings.TrimSpace(resp.Text); text != "" {
				return text
			}
		}
	}
	return deterministicFocusRationale(suggestions)
}

func deterministicFocusRationale(suggestions *FocusSuggestions) string {
	parts := make([]string, 0, 2)
	if len(suggestions.Books) > 0 {
		parts = append(parts, fmt.Sprintf("%d %s from the library touch on this plan's subject",
			len(suggestions.Books), pluralLabel(len(suggestions.Books), "book", "books")))
	}
	if len(suggestions.Articles) > 0 {
		parts = append(parts, fmt.Sprintf("%d %s may supply closer analysis",
			len(suggestions.Articles), pluralLabel(len(suggestions.Articles), "article", "articles")))
	}
	if len(parts) == 0 {
		return "No suggested works were found."
	}
	return "These works " + strings.Join(parts, " and ") +
		". Adding them as focus works lets the research read them directly alongside the rest of the corpus."
}

func pluralLabel(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
