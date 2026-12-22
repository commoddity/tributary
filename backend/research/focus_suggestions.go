package research

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/search"
)

const (
	maxSuggestedBooks    = 3
	maxSuggestedArticles = 3
	// focusSearchCandidates is how many passages one focus query pulls before
	// grouping them into distinct works.
	focusSearchCandidates = 20
	// maxFocusQueries bounds how many separate searches planning runs, so the
	// suggestion step stays a quick part of the plan rather than a second harvest.
	maxFocusQueries = 6
)

func (s *Service) suggestFocusWorks(ctx context.Context, job store.ResearchJob, plan Plan) *FocusSuggestions {
	started := time.Now().UTC()
	if s.Hub != nil {
		s.Hub.Publish(job.ID.String(), Event{Name: "progress", Detail: map[string]any{
			"job_id": job.ID.String(), "state": string(Planning), "phase": "planning_focus",
			"text": "Searching the library for books and articles…",
		}})
	}
	queries := focusSuggestionQueries(plan, job.Question)
	excluded := append([]string{}, namedPlanWorks(plan)...)
	excluded = append(excluded, job.FocusWorks...)
	excluded = append(excluded, plan.ExcludedWorks...)
	suggestions := &FocusSuggestions{Books: []planWork{}, Articles: []planWork{}}
	if len(queries) > 0 {
		if s.Harvest.Retriever != nil {
			suggestions.Books = s.retrieverSuggestedWorks(ctx, s.Harvest.Retriever, queries, "book", job.Scope, excluded)
			suggestions.Articles = s.retrieverSuggestedWorks(ctx, s.Harvest.Retriever, queries, "article", job.Scope, excluded)
		}
		if searcher := s.focusSearcher(); searcher != nil && len(suggestions.Books) == 0 && len(suggestions.Articles) == 0 {
			suggestions.Books = s.catalogueSuggestedWorks(ctx, searcher, queries, []string{"book"}, excluded)
			suggestions.Articles = s.catalogueSuggestedWorks(ctx, searcher, queries, []string{"article"}, excluded)
		}
	}
	s.Trace.recordSpan(ctx, s.Log, job.ID, TraceEvent{
		Stage: string(Planning), Kind: "focus_search",
		Payload: map[string]any{
			"queries": queries, "books": len(suggestions.Books), "articles": len(suggestions.Articles),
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

type focusCandidate struct {
	work    planWork
	hits    int
	queries int
}

func (s *Service) retrieverSuggestedWorks(
	ctx context.Context, retriever search.Retriever, queries []string, kind string,
	jobScope store.JobScope, excluded []string,
) []planWork {
	if len(jobScope.Kinds) > 0 && !containsString(jobScope.Kinds, kind) {
		return []planWork{}
	}
	limit := maxSuggestedBooks
	if kind == "article" {
		limit = maxSuggestedArticles
	}
	excludedSet := lowerSet(excluded)
	seenQueries := map[string]bool{}
	byDoc := map[int64]*focusCandidate{}
	byTitle := map[string]*focusCandidate{}
	for _, query := range queries {
		if query == "" || seenQueries[query] {
			continue
		}
		seenQueries[query] = true
		resp, err := retriever.Search(ctx, search.SearchRequest{
			Query:           query,
			Kinds:           []string{kind},
			Limit:           focusSearchCandidates,
			SkipRerank:      true,
			ProseOnly:       true,
			NewsOnly:        newsOnly(jobScope),
			ExcludeNews:     newsExcluded(jobScope),
			PublishedAfter:  jobScope.PublishedAfter,
			PublishedBefore: jobScope.PublishedBefore,
		})
		if err != nil {
			continue
		}
		seenInQuery := map[int64]bool{}
		for _, hit := range resp.Hits {
			if hit.DocumentID == 0 || hit.Title == "" {
				continue
			}
			if hit.Kind != "" && string(hit.Kind) != kind {
				continue
			}
			key := strings.ToLower(strings.TrimSpace(hit.Title))
			if excludedSet[key] {
				continue
			}
			candidate := byDoc[hit.DocumentID]
			if candidate == nil {
				candidate = byTitle[key]
			}
			if candidate == nil {
				work := planWork{Title: hit.Title, InCorpus: true, Kind: string(hit.Kind)}
				work.URL = workURL(string(hit.Kind), hit.CanonicalURL, hit.SourceLink)
				if len(hit.Authors) > 0 {
					work.Author = strings.Join(hit.Authors, ", ")
				}
				if hit.PublishedAt != nil && !hit.PublishedAt.IsZero() {
					work.Year = hit.PublishedAt.Year()
				}
				candidate = &focusCandidate{work: work}
				byTitle[key] = candidate
			}
			byDoc[hit.DocumentID] = candidate
			if !seenInQuery[hit.DocumentID] {
				seenInQuery[hit.DocumentID] = true
				candidate.hits++
				candidate.queries++
			}
		}
	}
	return rankFocusCandidates(byTitle, limit)
}

func rankFocusCandidates(byTitle map[string]*focusCandidate, limit int) []planWork {
	candidates := make([]*focusCandidate, 0, len(byTitle))
	for _, candidate := range byTitle {
		candidates = append(candidates, candidate)
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].hits != candidates[j].hits {
			return candidates[i].hits > candidates[j].hits
		}
		return candidates[i].work.Title < candidates[j].work.Title
	})
	out := make([]planWork, 0, limit)
	for _, candidate := range candidates {
		if len(out) >= limit {
			break
		}
		out = append(out, candidate.work)
	}
	return out
}

func (s *Service) catalogueSuggestedWorks(
	ctx context.Context, searcher sourceSearcher, queries []string, kinds, excluded []string,
) []planWork {
	limit := maxSuggestedBooks
	if len(kinds) > 0 && kinds[0] == "article" {
		limit = maxSuggestedArticles
	}
	excludedSet := lowerSet(excluded)
	byTitle := map[string]*focusCandidate{}
	for _, query := range queries {
		for _, term := range focusSearchTerms(query) {
			found, err := searcher.SearchDocuments(ctx, store.SourceQuery{
				Text: term, Kinds: kinds, Excluded: excluded, Page: 1, PerPage: maxSuggestedBooks,
			})
			if err != nil {
				continue
			}
			for _, doc := range found.Works {
				key := strings.ToLower(strings.TrimSpace(doc.Title))
				if key == "" || excludedSet[key] {
					continue
				}
				candidate := byTitle[key]
				if candidate == nil {
					candidate = &focusCandidate{work: planWork{
						Title: doc.Title, Author: strings.Join(doc.Author, ", "), Year: doc.Year, InCorpus: true, Kind: doc.Kind,
						URL: workURL(doc.Kind, doc.CanonicalURL, doc.MediaURL),
					}}
					byTitle[key] = candidate
				}
				candidate.hits++
			}
		}
	}
	return rankFocusCandidates(byTitle, limit)
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if strings.EqualFold(strings.TrimSpace(value), want) {
			return true
		}
	}
	return false
}

func lowerSet(values []string) map[string]bool {
	out := make(map[string]bool, len(values))
	for _, value := range values {
		key := strings.ToLower(strings.TrimSpace(value))
		if key != "" {
			out[key] = true
		}
	}
	return out
}

func focusSuggestionQueries(plan Plan, question string) []string {
	out := make([]string, 0, maxFocusQueries)
	seen := map[string]bool{}
	add := func(raw string) {
		clean := strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
		if clean == "" {
			return
		}
		key := strings.ToLower(clean)
		if seen[key] || len(out) >= maxFocusQueries {
			return
		}
		seen[key] = true
		out = append(out, clean)
	}
	for _, sub := range plan.SubQuestions {
		for _, query := range sub.Queries {
			add(query)
		}
	}
	for _, sub := range plan.SubQuestions {
		add(keywords(sub.Text))
	}
	var conceptTerms []string
	for _, concept := range plan.Concepts {
		kind := strings.ToLower(strings.TrimSpace(concept.Kind))
		if isWorkKind(concept.Kind) || kind == "actor" {
			continue
		}
		if term := strings.TrimSpace(concept.Term); term != "" {
			conceptTerms = append(conceptTerms, term)
		}
	}
	if len(conceptTerms) > 0 {
		add(strings.Join(conceptTerms, " "))
	}
	if len(out) == 0 {
		add(keywords(question))
	}
	return out
}

func focusSearchTerms(query string) []string {
	terms := make([]string, 0, 4)
	seen := map[string]bool{}
	add := func(raw string) {
		clean := strings.Trim(strings.ToLower(strings.TrimSpace(raw)), "?,.;:!\"'()")
		if clean == "" || queryStop[clean] || seen[clean] {
			return
		}
		seen[clean] = true
		terms = append(terms, clean)
	}
	add(query)
	for _, word := range strings.Fields(query) {
		if len(word) >= 4 {
			add(word)
		}
	}
	trimmed := strings.Trim(query, "?,.;:!\"'()")
	if trimmed != "" {
		return append([]string{trimmed}, terms...)
	}
	return terms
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
			"You are helping a reader choose focus works for a research plan.\n\nQuestion: %s\n\nThe library search found these works that relate to the plan but are not yet focus works:\n- %s\n\nWrite 2-3 short points on separate lines telling the reader why they may want to add these works as focus works for this research. Do not list the titles; explain their likely contribution to the question. Return only the points on separate lines.",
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
			if text := splitRationalePoints(resp.Text); text != "" {
				return text
			}
		}
	}
	return deterministicFocusRationale(suggestions)
}

func splitRationalePoints(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	lines := make([]string, 0, 4)
	for _, line := range strings.Split(trimmed, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimLeft(line, "-*•· \t")
		if line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) > 1 {
		return strings.Join(lines, "\n")
	}
	points := splitSentences(trimmed)
	if len(points) == 0 {
		return trimmed
	}
	return strings.Join(points, "\n")
}

func splitSentences(paragraph string) []string {
	runes := []rune(paragraph)
	points := make([]string, 0, 4)
	start := 0
	flush := func(end int) {
		if point := strings.TrimSpace(string(runes[start:end])); point != "" {
			points = append(points, point)
		}
		start = end
	}
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r != '.' && r != '!' && r != '?' {
			continue
		}
		next := i + 1
		for next < len(runes) && (runes[next] == '"' || runes[next] == '\'' || runes[next] == ')') {
			next++
		}
		if next >= len(runes) {
			flush(len(runes))
			return points
		}
		if runes[next] != ' ' {
			continue
		}
		after := next + 1
		for after < len(runes) && runes[after] == ' ' {
			after++
		}
		if after >= len(runes) {
			flush(len(runes))
			return points
		}
		if isSentenceOpen(runes[after]) {
			flush(next)
			i = after - 1
		}
	}
	if start < len(runes) {
		flush(len(runes))
	}
	return points
}

func isSentenceOpen(r rune) bool {
	return (r >= 'A' && r <= 'Z') || r == '"' || r == '\'' || r == '('
}

func deterministicFocusRationale(suggestions *FocusSuggestions) string {
	points := make([]string, 0, 3)
	if len(suggestions.Books) > 0 {
		points = append(points, fmt.Sprintf("%d %s from the library touch on this plan's subject.",
			len(suggestions.Books), pluralLabel(len(suggestions.Books), "book", "books")))
	}
	if len(suggestions.Articles) > 0 {
		points = append(points, fmt.Sprintf("%d %s may supply closer analysis.",
			len(suggestions.Articles), pluralLabel(len(suggestions.Articles), "article", "articles")))
	}
	if len(points) == 0 {
		return "No suggested works were found."
	}
	points = append(points, "Adding them as focus works lets the research read them directly alongside the rest of the corpus.")
	return strings.Join(points, "\n")
}

func pluralLabel(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
