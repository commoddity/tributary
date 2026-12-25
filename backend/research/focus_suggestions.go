package research

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/search"
)

const (
	maxSuggestedBooks    = 6
	maxSuggestedArticles = 8
	// maxSuggestedHighBooks is the cap when several works score highly.
	maxSuggestedHighBooks    = 8
	maxSuggestedHighArticles = 12
	// focusSearchCandidates is how many passages one focus query pulls before
	// grouping them into distinct works.
	focusSearchCandidates = 32
	// maxFocusQueries bounds how many separate searches planning runs, so the
	// suggestion step stays a quick part of the plan rather than a second harvest.
	maxFocusQueries         = 8
	focusJudgeInputCap      = 30
	focusMinRelevanceScore  = 0.45
	focusHighRelevanceScore = 0.7
	focusHighRelevanceCount = 4
	// focusBookFallbackScore keeps a relevant regional book visible when no book
	// clears the normal floor, because books mention a subject in fewer passages.
	focusBookFallbackScore = 0.25
	focusBookFallbackLimit = 2
	focusJudgePassages     = 5
	focusJudgePassageClip  = 400
	focusJudgeWhyRunes     = 240
	focusJudgeMaxTokens    = 4000
)

const (
	focusPhaseSearching = "Searching the library for books and articles…"
	focusPhaseScreening = "Screening the books and articles found for relevance to this plan…"
	focusPhaseWriting   = "Writing why each suggested work may help…"
)

type focusCandidate struct {
	work         planWork
	hits         int
	queries      int
	titleAnchors int
	passages     []string
}

type focusQueryPlan struct {
	queries []string
	anchors []string
	terms   []string
}

func (s *Service) suggestFocusWorks(ctx context.Context, job store.ResearchJob, plan Plan) *FocusSuggestions {
	started := time.Now().UTC()
	s.publishFocusProgress(job, focusPhaseSearching)
	queryPlan := focusQueryPlanFor(plan, job.Question)
	queries := queryPlan.queries
	excluded := append([]string{}, namedPlanWorks(plan)...)
	excluded = append(excluded, job.FocusWorks...)
	excluded = append(excluded, plan.ExcludedWorks...)
	suggestions := &FocusSuggestions{Books: []planWork{}, Articles: []planWork{}}
	if len(queries) > 0 {
		if s.Harvest.Retriever != nil {
			suggestions.Books = s.retrieverSuggestedWorks(ctx, job, plan, queryPlan, s.Harvest.Retriever, "book", job.Scope, excluded)
			suggestions.Articles = s.retrieverSuggestedWorks(ctx, job, plan, queryPlan, s.Harvest.Retriever, "article", job.Scope, excluded)
		}
		if searcher := s.focusSearcher(); searcher != nil && len(suggestions.Books) == 0 && len(suggestions.Articles) == 0 {
			suggestions.Books = s.catalogueSuggestedWorks(ctx, job, plan, queryPlan, searcher, "book", excluded)
			suggestions.Articles = s.catalogueSuggestedWorks(ctx, job, plan, queryPlan, searcher, "article", excluded)
		}
		s.Trace.recordSpan(ctx, s.Log, job.ID, TraceEvent{
			Stage: string(Planning), Kind: "focus_search",
			Payload: map[string]any{
				"queries": queries, "anchors": queryPlan.anchors,
				"books": len(suggestions.Books), "articles": len(suggestions.Articles),
			},
		}, started)
	}
	if len(suggestions.Books) == 0 && len(suggestions.Articles) == 0 {
		suggestions.NoneReason = "None of the works found scored high enough to suggest as focus works. Add focus works manually if you know relevant titles."
		return suggestions
	}
	s.Trace.recordSpan(ctx, s.Log, job.ID, TraceEvent{
		Stage: string(Planning), Kind: "focus_rationale",
		Payload: map[string]any{
			"books": len(suggestions.Books), "articles": len(suggestions.Articles),
		},
	}, time.Now().UTC())
	return suggestions
}

func (s *Service) publishFocusProgress(job store.ResearchJob, text string) {
	if s.Hub == nil {
		return
	}
	s.Hub.Publish(job.ID.String(), Event{Name: "progress", Detail: map[string]any{
		"job_id": job.ID.String(), "state": string(Planning), "phase": "planning_focus",
		"text": text,
	}})
}

func (s *Service) focusSearcher() sourceSearcher {
	if searcher, ok := s.Harvest.Store.(sourceSearcher); ok {
		return searcher
	}
	return nil
}

func (s *Service) retrieverSuggestedWorks(
	ctx context.Context, job store.ResearchJob, plan Plan, queryPlan focusQueryPlan,
	retriever search.Retriever, kind string, jobScope store.JobScope, excluded []string,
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
	for _, query := range queryPlan.queries {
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
			MaxPerDocument:  search.MaxPerDocumentUnlimited,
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
			candidate.passages = appendFocusPassage(candidate.passages, hit.Passage)
		}
	}
	gated := gateFocusCandidates(byTitle, queryPlan)
	s.Trace.recordSpan(ctx, s.Log, job.ID, TraceEvent{
		Stage: string(Planning), Kind: "focus_gate",
		Payload: map[string]any{"kind": kind, "candidates": len(byTitle), "gated": len(gated)},
	}, time.Now().UTC())
	if len(gated) == 0 {
		return []planWork{}
	}
	s.publishFocusProgress(job, focusPhaseScreening)
	ranked := rankFocusCandidateList(gated, focusJudgeInputCap)
	selected, judged := s.judgeFocusCandidates(ctx, job, plan, kind, ranked)
	if judged {
		return selected
	}
	return rankFocusCandidates(rankFocusCandidateList(gated, 0), limit)
}

func appendFocusPassage(passages []string, raw string) []string {
	text := strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
	if text == "" || len(passages) >= focusJudgePassages {
		return passages
	}
	clipped := clipRunes(text, focusJudgePassageClip)
	for _, existing := range passages {
		if existing == clipped {
			return passages
		}
	}
	return append(passages, clipped)
}

func gateFocusCandidates(byTitle map[string]*focusCandidate, queryPlan focusQueryPlan) []*focusCandidate {
	out := make([]*focusCandidate, 0, len(byTitle))
	for _, candidate := range byTitle {
		if !focusCandidateMatches(focusCandidateText(candidate), queryPlan.anchors, queryPlan.terms) {
			continue
		}
		candidate.titleAnchors = focusTitleAnchorCount(candidate.work.Title, queryPlan.anchors)
		out = append(out, candidate)
	}
	return out
}

func focusTitleAnchorCount(title string, anchors []string) int {
	text := strings.ToLower(title)
	n := 0
	for _, anchor := range anchors {
		if focusAnchorMatchesText(text, anchor) {
			n++
		}
	}
	return n
}

func focusAnchorMatchesText(text, anchor string) bool {
	if focusTextHasAnchor(text, anchor) {
		return true
	}
	for _, word := range strings.Fields(strings.ToLower(strings.TrimSpace(anchor))) {
		if len(word) < 4 || focusStop[word] {
			continue
		}
		if focusTextHasAnchor(text, word) {
			return true
		}
	}
	return false
}

func focusCandidateText(candidate *focusCandidate) string {
	parts := []string{candidate.work.Title, candidate.work.Author}
	parts = append(parts, candidate.passages...)
	return strings.ToLower(strings.Join(parts, " "))
}

func focusCandidateMatches(text string, anchors, terms []string) bool {
	for _, anchor := range anchors {
		if focusAnchorMatchesText(text, anchor) {
			return true
		}
	}
	for _, term := range terms {
		if focusTextHasPhrase(text, term) {
			return true
		}
	}
	return len(anchors) == 0 && len(terms) == 0
}

var focusStop = map[string]bool{
	"the": true, "and": true, "with": true, "from": true, "that": true, "this": true,
	"into": true, "what": true, "when": true, "where": true, "which": true, "their": true,
	"there": true, "about": true, "after": true, "before": true, "between": true, "through": true,
	"over": true, "under": true, "more": true, "than": true, "only": true, "also": true,
	"been": true, "were": true, "have": true, "does": true, "did": true, "how": true,
	"why": true, "who": true, "whose": true, "whom": true,
}

func focusTextHasAnchor(text, anchor string) bool {
	if focusTextHasPhrase(text, anchor) {
		return true
	}
	words := strings.Fields(strings.ToLower(strings.TrimSpace(anchor)))
	if len(words) != 1 {
		return false
	}
	stem := focusStem(words[0])
	if len(stem) < 4 {
		return false
	}
	for _, token := range focusWordTokens(text) {
		other := focusStem(token)
		if strings.HasPrefix(other, stem) || strings.HasPrefix(stem, other) {
			return true
		}
		if focusCommonPrefix(stem, other) >= 5 {
			return true
		}
	}
	return false
}

func focusCommonPrefix(a, b string) int {
	limit := len(a)
	if len(b) < limit {
		limit = len(b)
	}
	n := 0
	for n < limit && a[n] == b[n] {
		n++
	}
	return n
}

func focusTextHasPhrase(text, phrase string) bool {
	phrase = strings.ToLower(strings.TrimSpace(phrase))
	if phrase == "" {
		return false
	}
	if strings.Contains(text, phrase) {
		return true
	}
	return strings.Contains(text, focusStem(phrase))
}

func focusWordTokens(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

func focusStem(word string) string {
	word = strings.ToLower(strings.TrimSpace(word))
	for _, suffix := range []string{
		"izations", "ization", "ational", "iveness", "fulness", "ousness",
		"ements", "ement", "ances", "ence", "ings", "ing", "ions", "ion",
		"ers", "er", "ied", "ies", "ed", "es", "s",
	} {
		if strings.HasSuffix(word, suffix) && len(word) > len(suffix)+3 {
			return strings.TrimSuffix(word, suffix)
		}
	}
	return word
}

func rankFocusCandidates(candidates []*focusCandidate, limit int) []planWork {
	ranked := rankFocusCandidateList(candidates, limit)
	out := make([]planWork, 0, len(ranked))
	for _, candidate := range ranked {
		out = append(out, candidate.work)
	}
	return out
}

func rankFocusCandidateList(candidates []*focusCandidate, limit int) []*focusCandidate {
	sorted := append([]*focusCandidate(nil), candidates...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].titleAnchors != sorted[j].titleAnchors {
			return sorted[i].titleAnchors > sorted[j].titleAnchors
		}
		if sorted[i].hits != sorted[j].hits {
			return sorted[i].hits > sorted[j].hits
		}
		return sorted[i].work.Title < sorted[j].work.Title
	})
	if limit > 0 && len(sorted) > limit {
		sorted = sorted[:limit]
	}
	return sorted
}

type focusJudgeScore struct {
	Score float64
	Why   string
}

func (s *Service) judgeFocusCandidates(
	ctx context.Context, job store.ResearchJob, plan Plan, kind string, candidates []*focusCandidate,
) ([]planWork, bool) {
	if len(candidates) == 0 || s.Model == nil {
		return []planWork{}, false
	}
	s.publishFocusProgress(job, focusPhaseWriting)
	scored, ok := s.askFocusJudge(ctx, job, plan, kind, candidates)
	if !ok {
		scored, ok = s.askFocusJudge(ctx, job, plan, kind, candidates)
	}
	keptTitles := make([]string, 0, len(scored))
	scores := make(map[string]float64, len(candidates))
	for _, candidate := range candidates {
		key := strings.ToLower(strings.TrimSpace(candidate.work.Title))
		if entry, found := scored[key]; found {
			scores[candidate.work.Title] = entry.Score
			if entry.Score >= focusMinRelevanceScore {
				keptTitles = append(keptTitles, candidate.work.Title)
			}
		}
	}
	s.Trace.recordSpan(ctx, s.Log, job.ID, TraceEvent{
		Stage: string(Planning), Kind: "focus_judge",
		Payload: map[string]any{
			"kind": kind, "judged": len(candidates), "scored": len(scored),
			"qualified": len(keptTitles), "scores": scores,
		},
	}, time.Now().UTC())
	if !ok {
		return []planWork{}, false
	}
	limit := maxSuggestedBooks
	if kind == "article" {
		limit = maxSuggestedArticles
	}
	highLimit := maxSuggestedHighBooks
	if kind == "article" {
		highLimit = maxSuggestedHighArticles
	}
	type keptWork struct {
		work  planWork
		score float64
	}
	qualified := make([]keptWork, 0, len(candidates))
	high := 0
	for _, candidate := range candidates {
		entry, found := scored[strings.ToLower(strings.TrimSpace(candidate.work.Title))]
		if !found || entry.Score < focusMinRelevanceScore {
			continue
		}
		work := candidate.work
		work.Score = entry.Score
		work.Why = entry.Why
		qualified = append(qualified, keptWork{work: work, score: entry.Score})
		if entry.Score >= focusHighRelevanceScore {
			high++
		}
	}
	if len(qualified) == 0 && kind == "book" {
		for _, candidate := range candidates {
			entry, found := scored[strings.ToLower(strings.TrimSpace(candidate.work.Title))]
			if !found || entry.Score < focusBookFallbackScore || entry.Score >= focusMinRelevanceScore {
				continue
			}
			work := candidate.work
			work.Score = entry.Score
			work.Why = entry.Why
			qualified = append(qualified, keptWork{work: work, score: entry.Score})
		}
		limit = focusBookFallbackLimit
	}
	if len(qualified) == 0 {
		return []planWork{}, true
	}
	if high >= focusHighRelevanceCount {
		limit = highLimit
	}
	sort.SliceStable(qualified, func(i, j int) bool {
		if qualified[i].score != qualified[j].score {
			return qualified[i].score > qualified[j].score
		}
		return qualified[i].work.Title < qualified[j].work.Title
	})
	out := make([]planWork, 0, limit)
	for _, item := range qualified {
		if len(out) >= limit {
			break
		}
		out = append(out, item.work)
	}
	return out, true
}

func (s *Service) askFocusJudge(
	ctx context.Context, job store.ResearchJob, plan Plan, kind string, candidates []*focusCandidate,
) (map[string]focusJudgeScore, bool) {
	prompt := focusJudgePrompt(job, plan, kind, candidates)
	zero := 0.0
	resp, err := s.Model.Generate(ctx, model.GenerateRequest{
		Messages:    []model.Message{{Role: "user", Content: prompt}},
		MaxTokens:   focusJudgeMaxTokens,
		Role:        model.RoleUtility,
		AllowShort:  true,
		NoThinking:  true,
		Temperature: &zero,
	})
	if err != nil {
		return nil, false
	}
	body, err := jsonObject(resp.Text)
	if err != nil {
		return nil, false
	}
	var parsed struct {
		Works []struct {
			Index int     `json:"index"`
			Title string  `json:"title"`
			Score float64 `json:"score"`
			Why   string  `json:"why"`
		} `json:"works"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, false
	}
	byTitle := make(map[string]string, len(candidates))
	for _, candidate := range candidates {
		title := candidate.work.Title
		byTitle[strings.ToLower(strings.TrimSpace(title))] = title
		byTitle[normalizeWorkTitle(title)] = title
	}
	out := make(map[string]focusJudgeScore, len(parsed.Works))
	for _, item := range parsed.Works {
		title := ""
		if item.Index >= 1 && item.Index <= len(candidates) {
			title = candidates[item.Index-1].work.Title
		}
		if title == "" {
			title = byTitle[strings.ToLower(strings.TrimSpace(item.Title))]
		}
		if title == "" {
			title = byTitle[normalizeWorkTitle(item.Title)]
		}
		if title == "" {
			continue
		}
		out[strings.ToLower(strings.TrimSpace(title))] = focusJudgeScore{
			Score: item.Score,
			Why:   clipRunes(strings.Join(strings.Fields(item.Why), " "), focusJudgeWhyRunes),
		}
	}
	if len(out) == 0 {
		return nil, false
	}
	return out, true
}

func normalizeWorkTitle(title string) string {
	var b strings.Builder
	lastSpace := false
	for _, r := range strings.ToLower(title) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastSpace = false
			continue
		}
		if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func focusJudgePrompt(job store.ResearchJob, plan Plan, kind string, candidates []*focusCandidate) string {
	var b strings.Builder
	b.WriteString("You screen library works for a research plan. Decide whether each work is genuinely about the specific subject of the question and plan, not merely linked by generic ideas, vocabulary, or ideology.\n")
	b.WriteString("Return only JSON of the form {\"works\":[{\"index\":1,\"score\":0.0,\"why\":\"one short sentence on why this work helps answer the question\"}]}.\n")
	b.WriteString("Every candidate must get an entry keyed by its list number; copy the number exactly and do not omit candidates.\n")
	b.WriteString("Score each work from 0 to 1: 1 means directly on the specific people, places, events, or named policies; 0 means off-topic. Generic ideological or thematic overlap is not enough. Be consistent across runs: a work that directly covers the question's named people, places, events, or policies should score at least 0.7, even if it is an article rather than a book. Keep each why to one short sentence about its contribution to this question.\n\n")
	fmt.Fprintf(&b, "Work kind: %s\n", kind)
	fmt.Fprintf(&b, "Question: %s\n", job.Question)
	if len(plan.Concepts) > 0 {
		terms := make([]string, 0, len(plan.Concepts))
		for _, c := range plan.Concepts {
			if term := strings.TrimSpace(c.Term); term != "" {
				terms = append(terms, term)
			}
		}
		if len(terms) > 0 {
			fmt.Fprintf(&b, "Plan concepts: %s\n", strings.Join(terms, "; "))
		}
	}
	if len(plan.SubQuestions) > 0 {
		b.WriteString("Sub-questions:\n")
		for _, sub := range plan.SubQuestions {
			if text := strings.TrimSpace(sub.Text); text != "" {
				fmt.Fprintf(&b, "- %s\n", text)
			}
		}
	}
	b.WriteString("\nCandidates:\n")
	for i, candidate := range candidates {
		fmt.Fprintf(&b, "%d. %s", i+1, candidate.work.Title)
		if candidate.work.Author != "" {
			fmt.Fprintf(&b, " — %s", candidate.work.Author)
		}
		if candidate.work.Year != 0 {
			fmt.Fprintf(&b, " (%d)", candidate.work.Year)
		}
		b.WriteString("\n")
		for j, passage := range candidate.passages {
			if j >= focusJudgePassages {
				break
			}
			fmt.Fprintf(&b, "   excerpt %d: %s\n", j+1, passage)
		}
	}
	return b.String()
}

func (s *Service) catalogueSuggestedWorks(
	ctx context.Context, job store.ResearchJob, plan Plan, queryPlan focusQueryPlan,
	searcher sourceSearcher, kind string, excluded []string,
) []planWork {
	if len(job.Scope.Kinds) > 0 && !containsString(job.Scope.Kinds, kind) {
		return []planWork{}
	}
	limit := maxSuggestedBooks
	if kind == "article" {
		limit = maxSuggestedArticles
	}
	excludedSet := lowerSet(excluded)
	byTitle := map[string]*focusCandidate{}
	for _, query := range queryPlan.queries {
		for _, term := range focusSearchTerms(query) {
			found, err := searcher.SearchDocuments(ctx, store.SourceQuery{
				Text: term, Kinds: []string{kind}, Excluded: excluded, Page: 1, PerPage: maxSuggestedBooks,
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
	gated := gateFocusCandidates(byTitle, queryPlan)
	s.Trace.recordSpan(ctx, s.Log, job.ID, TraceEvent{
		Stage: string(Planning), Kind: "focus_gate",
		Payload: map[string]any{"kind": kind, "source": "catalogue", "candidates": len(byTitle), "gated": len(gated)},
	}, time.Now().UTC())
	if len(gated) == 0 {
		return []planWork{}
	}
	s.publishFocusProgress(job, focusPhaseScreening)
	ranked := rankFocusCandidateList(gated, focusJudgeInputCap)
	selected, judged := s.judgeFocusCandidates(ctx, job, plan, kind, ranked)
	if judged {
		return selected
	}
	return rankFocusCandidates(rankFocusCandidateList(gated, 0), limit)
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

func focusQueryPlanFor(plan Plan, question string) focusQueryPlan {
	anchors := focusAnchors(plan, question)
	terms := focusConceptTerms(plan)
	queries := focusRoundRobinQueries(plan, question)
	return focusQueryPlan{queries: queries, anchors: anchors, terms: terms}
}

func focusConceptTerms(plan Plan) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(plan.Concepts))
	for _, concept := range plan.Concepts {
		kind := strings.ToLower(strings.TrimSpace(concept.Kind))
		if isWorkKind(concept.Kind) || kind == "actor" || kind == "place" || kind == "period" {
			continue
		}
		if term := strings.TrimSpace(concept.Term); term != "" {
			key := strings.ToLower(term)
			if !seen[key] {
				seen[key] = true
				out = append(out, term)
			}
		}
	}
	return out
}

func focusAnchors(plan Plan, question string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, 8)
	add := func(raw string) {
		clean := strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(raw)), " "))
		if clean == "" || seen[clean] || len(clean) < 3 {
			return
		}
		seen[clean] = true
		out = append(out, clean)
	}
	for _, concept := range plan.Concepts {
		kind := strings.ToLower(strings.TrimSpace(concept.Kind))
		if !isWorkKind(concept.Kind) && kind != "place" && kind != "period" && kind != "actor" {
			continue
		}
		add(concept.Term)
	}
	for _, phrase := range properNounPhrases(question) {
		add(phrase)
	}
	return out
}

func properNounPhrases(question string) []string {
	words := strings.Fields(question)
	out := make([]string, 0, 4)
	current := make([]string, 0, 4)
	flush := func() {
		if len(current) > 0 {
			out = append(out, strings.Join(current, " "))
			current = current[:0]
		}
	}
	for i, raw := range words {
		clean := strings.Trim(raw, "?,.;:!\"'()[]\u2014\u2013")
		clean = strings.TrimSuffix(clean, "'s")
		if clean == "" || properNounStop[strings.ToLower(clean)] {
			flush()
			continue
		}
		if i == 0 && !isAcronym(clean) {
			flush()
			continue
		}
		if isCapitalizedWord(clean) {
			current = append(current, clean)
			continue
		}
		flush()
	}
	flush()
	return out
}

var properNounStop = map[string]bool{
	"what": true, "how": true, "why": true, "does": true, "do": true, "did": true,
	"is": true, "are": true, "was": true, "were": true, "the": true, "a": true,
	"an": true, "of": true, "in": true, "on": true, "to": true, "and": true,
	"or": true, "for": true, "with": true, "by": true, "as": true, "that": true,
	"this": true, "it": true, "its": true, "who": true, "when": true, "where": true,
	"which": true, "from": true, "at": true, "into": true, "about": true, "after": true,
	"before": true, "could": true, "would": true, "should": true,
}

func isCapitalizedWord(word string) bool {
	for _, r := range word {
		if unicode.IsLetter(r) {
			return unicode.IsUpper(r)
		}
	}
	return false
}

func isAcronym(word string) bool {
	letters := 0
	for _, r := range word {
		if unicode.IsLetter(r) {
			letters++
			if !unicode.IsUpper(r) {
				return false
			}
		}
	}
	return letters >= 2
}

func focusRoundRobinQueries(plan Plan, question string) []string {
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
	if term := keywords(question); term != "" {
		add(term)
	}
	maxQueries := 0
	for _, sub := range plan.SubQuestions {
		if len(sub.Queries) > maxQueries {
			maxQueries = len(sub.Queries)
		}
	}
	for round := 0; round < maxQueries; round++ {
		for _, sub := range plan.SubQuestions {
			if round < len(sub.Queries) {
				add(sub.Queries[round])
			}
		}
	}
	for _, sub := range plan.SubQuestions {
		add(keywords(sub.Text))
	}
	if len(out) == 0 {
		add(keywords(question))
	}
	return out
}
