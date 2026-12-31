package research

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/report"
	"github.com/commoddity/tributary/backend/search"
)

const simpleCandidateLimit = 20

// simpleMaxResults is the most works one simple-retrieval answer lists, across both kinds.
const simpleMaxResults = 20

const (
	simpleJudgePromptFile = "research_judge_simple.prompt"
	simpleWritePromptFile = "research_write_simple.prompt"
)

const simpleNotCovered = "The corpus does not cover this question."

func (s *Service) simpleAskedQuestion(job store.ResearchJob) string {
	cleaned := simpleAskableQuestion(cleanSimpleQuestion(job.Question))
	if cleaned == "" {
		return strings.TrimSpace(job.Question)
	}
	return cleaned
}

func (s *Service) simpleReportFromKept(ctx context.Context, job store.ResearchJob, kept []simpleCandidate, rows []store.EvidenceRow) report.Report {
	sources := sourcesOf(rows)
	c := newCiter(sources)
	rep := report.Report{Question: job.Question, Method: job.Method, GeneratedAt: time.Now().UTC()}
	rep.Continues = s.continuationOf(ctx, job)
	rep.Scope = &report.Scope{
		Method: job.Method, Kinds: job.Scope.Kinds,
		NewsExcluded: !job.Scope.IncludeJournalism,
		NewsOnly:     job.Scope.NewsMode == "only",
		After:        job.Scope.PublishedAfter, Before: job.Scope.PublishedBefore,
	}
	seen := make(map[int64]bool, len(kept))
	for _, cand := range kept {
		if seen[cand.ChunkID] {
			continue
		}
		seen[cand.ChunkID] = true
		quote := strings.TrimSpace(cand.Quote)
		if quote == "" {
			quote = cand.Title
		}
		text := strings.TrimSpace(rewriteIDs(clip(quote, 1200)+" ["+strconv.FormatInt(cand.ChunkID, 10)+"]", c))
		numbers := footnoteOrder(text)
		if len(numbers) == 0 {
			continue
		}
		if rep.Summary == "" {
			rep.Summary = tidyAfterDroppedMarker(text)
		}
		rep.Sections = append(rep.Sections, report.Section{
			ID: cand.Title, Title: cand.Title, Kind: sectionKindWork,
			Blocks: []report.Block{{Text: tidyAfterDroppedMarker(text), Footnotes: numbers}},
		})
	}
	rep.Sources = c.sources()
	return rep
}

func (s *Service) simpleContinuationBlock(ctx context.Context, job store.ResearchJob) string {
	parent := s.parentReport(ctx, job)
	if parent == nil || strings.TrimSpace(parent.Question) == "" {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\nThis turn continues a finished simple-retrieval answer on: ")
	b.WriteString(strings.TrimSpace(parent.Question))
	if summary := strings.TrimSpace(parent.Summary); summary != "" {
		b.WriteString("\nThat answer concluded: ")
		b.WriteString(clip(summary, 1200))
	}
	if len(parent.Works) > 0 {
		b.WriteString("\nIt cited these works: ")
		b.WriteString(strings.Join(parent.Works, "; "))
	}
	b.WriteString("\nA pronoun or a bare noun in the new question refers to that subject, not to the corpus at large.")
	return b.String()
}

var simpleOutputKinds = []string{"book", "article"}

type simpleCandidate struct {
	ChunkID           int64
	DocumentID        int64
	Kind              string
	Title             string
	Authors           []string
	PublishedAt       *time.Time
	SourceName        string
	DeepLink          string
	SourceLink        string
	SectionPath       []string
	Locator           reading.Locator
	Quote             string
	ReproducedWork    string
	ReproducedAuthors []string
	Score             float64
}

type simpleJudgeVerdict struct {
	Keep []struct {
		ChunkID int64   `json:"chunk_id"`
		Score   float64 `json:"score"`
		Why     string  `json:"why"`
	} `json:"keep"`
}

type simpleWriteDraft struct {
	Intro string `json:"intro"`
	Works []struct {
		ChunkID int64  `json:"chunk_id"`
		Text    string `json:"text"`
	} `json:"works"`
	Contradictions []draftContradiction `json:"contradictions"`
	OpenQuestions  []string             `json:"open_questions"`
}

func simpleRetrievalKinds(scope []string) []string {
	if len(scope) == 0 {
		return append([]string(nil), simpleOutputKinds...)
	}
	allowed := make(map[string]bool, len(scope))
	for _, kind := range scope {
		allowed[strings.ToLower(strings.TrimSpace(kind))] = true
	}
	out := make([]string, 0, len(simpleOutputKinds))
	for _, kind := range simpleOutputKinds {
		if allowed[kind] {
			out = append(out, kind)
		}
	}
	return out
}

const simplePassagesPerWork = 2

func simpleCandidates(hits []search.Hit, allowed map[string]bool) []simpleCandidate {
	out := make([]simpleCandidate, 0, len(hits))
	seenDoc := make(map[int64]int, len(hits))
	seenTitle := make(map[string]bool, len(hits))
	for _, hit := range hits {
		if len(hit.ChunkIDs) == 0 || hit.DocumentID == 0 {
			continue
		}
		kind := strings.ToLower(string(hit.Kind))
		if len(allowed) > 0 && !allowed[kind] {
			continue
		}
		if seenDoc[hit.DocumentID] >= simplePassagesPerWork {
			continue
		}
		key := workDedupeKey(hit.Title, hit.Authors)
		if key != "" && seenTitle[key] && seenDoc[hit.DocumentID] == 0 {
			continue
		}
		for index, chunkID := range hit.ChunkIDs {
			if index >= simplePassagesPerWork || seenDoc[hit.DocumentID] >= simplePassagesPerWork {
				break
			}
			seenDoc[hit.DocumentID]++
			if key != "" {
				seenTitle[key] = true
			}
			out = append(out, simpleCandidate{
				ChunkID: chunkID, DocumentID: hit.DocumentID, Kind: kind,
				Title: hit.Title, Authors: hit.Authors, PublishedAt: hit.PublishedAt,
				SourceName: hit.SourceName, DeepLink: hit.DeepLink, SourceLink: hit.SourceLink,
				SectionPath: hit.SectionPath, Locator: hit.Locator, Quote: hit.Passage,
				ReproducedWork:    hit.ReproducedWork,
				ReproducedAuthors: append([]string(nil), hit.ReproducedAuthors...),
				Score:             hit.Score,
			})
		}
	}
	return out
}

func (s *Service) judgeSimpleCandidates(ctx context.Context, job store.ResearchJob, candidates []simpleCandidate) ([]simpleCandidate, error) {
	if len(candidates) == 0 {
		return nil, nil
	}
	prompt, err := s.Loader.Text(simpleJudgePromptFile)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString(prompt)
	b.WriteString(s.simpleContinuationBlock(ctx, job))
	b.WriteString("\n\nQuestion: ")
	b.WriteString(s.simpleAskedQuestion(job))
	b.WriteString("\n\nCandidates:\n")
	for _, c := range candidates {
		fmt.Fprintf(&b, "- chunk_id %d · %s · %s\n", c.ChunkID, c.Kind, c.Title)
		if len(c.Authors) > 0 {
			fmt.Fprintf(&b, "  by %s\n", strings.Join(c.Authors, ", "))
		}
		if c.Quote != "" {
			fmt.Fprintf(&b, "  %s\n", clip(strings.TrimSpace(c.Quote), 1200))
		}
	}
	promptText := b.String()
	zero := 0.0
	resp, err := s.Model.Generate(ctx, model.GenerateRequest{
		Messages:        []model.Message{{Role: "user", Content: promptText}},
		MaxTokens:       simpleJudgeTokens(len(promptText)),
		Role:            model.RoleUtility,
		ReasoningEffort: model.ReasoningEffortLow,
		NoThinking:      true,
		Temperature:     &zero,
		AllowShort:      true,
	})
	if err != nil {
		return nil, err
	}
	var verdict simpleJudgeVerdict
	if err := parseSimpleJSON(resp.Text, &verdict); err != nil {
		return nil, fmt.Errorf("research: simple judge: %w", err)
	}
	keptScore := make(map[int64]float64, len(verdict.Keep))
	for _, item := range verdict.Keep {
		keptScore[item.ChunkID] = item.Score
	}
	out := make([]simpleCandidate, 0, len(candidates))
	for _, c := range candidates {
		if score, ok := keptScore[c.ChunkID]; ok {
			c.Score = score
			out = append(out, c)
		}
	}
	return out, nil
}

func rankSimpleCandidates(kept []simpleCandidate) []simpleCandidate {
	ranked := append([]simpleCandidate(nil), kept...)
	sort.SliceStable(ranked, func(i, j int) bool {
		return ranked[i].Score > ranked[j].Score
	})
	if len(ranked) > simpleMaxResults {
		ranked = ranked[:simpleMaxResults]
	}
	return ranked
}

func simpleRows(kept []simpleCandidate) []store.EvidenceRow {
	rows := make([]store.EvidenceRow, 0, len(kept))
	for _, c := range kept {
		rows = append(rows, store.EvidenceRow{
			ChunkID: c.ChunkID, DocumentID: c.DocumentID, SubQuestion: "simple",
			Quote: c.Quote, Title: c.Title, Kind: c.Kind, SourceName: c.SourceName,
			Authors: c.Authors, PublishedAt: c.PublishedAt,
			DeepLink: c.DeepLink, SourceLink: c.SourceLink,
			SectionPath: c.SectionPath, Locator: c.Locator,
			ReproducedWork: c.ReproducedWork, ReproducedAuthors: c.ReproducedAuthors,
		})
	}
	return rows
}

func simpleEvidence(c simpleCandidate) store.Evidence {
	return store.Evidence{
		ChunkID: c.ChunkID, DocumentID: c.DocumentID, SubQuestion: "simple",
		Quote: c.Quote, Title: c.Title, Kind: c.Kind, SourceName: c.SourceName,
		Authors: c.Authors, PublishedAt: c.PublishedAt,
		DeepLink: c.DeepLink, SourceLink: c.SourceLink,
		SectionPath: c.SectionPath, Locator: c.Locator,
		ReproducedWork: c.ReproducedWork, ReproducedAuthors: c.ReproducedAuthors,
	}
}

func parseSimpleJSON(raw string, dst any) error {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start < 0 || end <= start {
		return fmt.Errorf("no JSON object in the answer")
	}
	if err := json.Unmarshal([]byte(raw[start:end+1]), dst); err != nil {
		return err
	}
	return nil
}

func simpleJudgeTokens(promptChars int) int {
	return 2000 + promptChars
}

func (s *Service) writeSimpleAnswer(ctx context.Context, job store.ResearchJob, kept []simpleCandidate, rows []store.EvidenceRow) (report.Report, error) {
	prompt, err := s.Loader.Text(simpleWritePromptFile)
	if err != nil {
		return report.Report{}, err
	}
	sources := sourcesOf(rows)
	var b strings.Builder
	b.WriteString(prompt)
	b.WriteString(s.simpleContinuationBlock(ctx, job))
	b.WriteString("\n\nQuestion: ")
	b.WriteString(s.simpleAskedQuestion(job))
	b.WriteString("\n\nEvidence (cite the id):\n")
	deps := WriteDeps{}
	if s.Trace != nil {
		deps.OnEvidence = s.evidenceRecorder(ctx, job.ID, Writing)
	}
	block, err := evidenceBlockWithCeiling(ctx, rows, deps, evidenceTokenCeiling)
	if err != nil {
		return report.Report{}, err
	}
	b.WriteString(block)
	promptText := b.String()
	zero := 0.0
	resp, err := s.Model.Generate(ctx, model.GenerateRequest{
		Messages:        []model.Message{{Role: "user", Content: promptText}},
		MaxTokens:       writeTokens(len(promptText)),
		Role:            model.RoleChat,
		ReasoningEffort: model.ReasoningEffortLow,
		Temperature:     &zero,
		AllowShort:      true,
	})
	if err != nil {
		return report.Report{}, err
	}
	var draft simpleWriteDraft
	if err := parseSimpleJSON(resp.Text, &draft); err != nil {
		return report.Report{}, fmt.Errorf("research: simple write: %w", err)
	}
	c := newCiter(sources)
	rep := report.Report{Question: job.Question, Method: job.Method, GeneratedAt: time.Now().UTC()}
	rep.Continues = s.continuationOf(ctx, job)
	rep.Scope = &report.Scope{
		Method: job.Method, Kinds: job.Scope.Kinds,
		NewsExcluded: !job.Scope.IncludeJournalism,
		NewsOnly:     job.Scope.NewsMode == "only",
		After:        job.Scope.PublishedAfter, Before: job.Scope.PublishedBefore,
	}
	if intro := strings.TrimSpace(rewriteIDs(draft.Intro, c)); intro != "" {
		rep.Summary = tidyAfterDroppedMarker(intro)
	}
	seen := make(map[int64]bool, len(kept))
	for _, cand := range kept {
		if seen[cand.ChunkID] {
			continue
		}
		seen[cand.ChunkID] = true
		var text string
		for _, work := range draft.Works {
			if work.ChunkID == cand.ChunkID {
				text = strings.TrimSpace(dedupeAdjacentMarkers(rewriteIDs(work.Text, c)))
				break
			}
		}
		numbers := footnoteOrder(text)
		if len(numbers) == 0 {
			continue
		}
		rep.Sections = append(rep.Sections, report.Section{
			ID: cand.Title, Title: cand.Title, Kind: sectionKindWork,
			Blocks: []report.Block{{Text: tidyAfterDroppedMarker(text), Footnotes: numbers}},
		})
	}
	if len(rep.Sections) == 0 {
		return report.Report{}, nil
	}
	for _, contradiction := range draft.Contradictions {
		if built, ok := buildContradiction(c, contradiction); ok {
			rep.Contradictions = append(rep.Contradictions, built)
		}
	}
	appendOpenQuestions(&rep, c, draft.OpenQuestions)
	rep.Sources = c.sources()
	return rep, nil
}

func (s *Service) simpleSearchRequest(job store.ResearchJob, query string, kinds []string) search.SearchRequest {
	return search.SearchRequest{
		Query: query, ProseOnly: true, Limit: simpleCandidateLimit, Kinds: kinds,
		MaxPerDocument: search.MaxPerDocumentUnlimited,
		ExcludeNews:    newsExcluded(job.Scope), NewsOnly: newsOnly(job.Scope),
		PublishedAfter: job.Scope.PublishedAfter, PublishedBefore: job.Scope.PublishedBefore,
	}
}

func (s *Service) searchAndJudgeSimple(ctx context.Context, job store.ResearchJob, req search.SearchRequest) ([]simpleCandidate, int, error) {
	resp, err := s.Harvest.Retriever.Search(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	allowed := make(map[string]bool, len(req.Kinds))
	for _, kind := range req.Kinds {
		allowed[kind] = true
	}
	candidates := simpleCandidates(resp.Hits, allowed)
	kept, err := s.judgeSimpleCandidates(ctx, job, candidates)
	if err != nil {
		return nil, 0, err
	}
	return kept, len(resp.Hits), nil
}

func (s *Service) parentWorkIDs(ctx context.Context, job store.ResearchJob) []int64 {
	parent := s.parentReport(ctx, job)
	if parent == nil || len(parent.Works) == 0 || s.Writer.Store == nil {
		return nil
	}
	rep, err := s.Writer.Store.LatestReport(ctx, job.FollowUpOf)
	if err != nil {
		return nil
	}
	wanted := make(map[string]bool, len(parent.Works))
	for _, title := range parent.Works {
		wanted[strings.ToLower(strings.TrimSpace(title))] = true
	}
	seen := make(map[int64]bool, len(rep.Sources))
	out := make([]int64, 0, len(rep.Sources))
	for _, src := range rep.Sources {
		if src.DocumentID == 0 || seen[src.DocumentID] {
			continue
		}
		if !wanted[strings.ToLower(strings.TrimSpace(src.Title))] {
			continue
		}
		seen[src.DocumentID] = true
		out = append(out, src.DocumentID)
	}
	return out
}

func (s *Service) retrieveSimpleTrail(ctx context.Context, job store.ResearchJob) ([]simpleCandidate, []searchTrailEntry, error) {
	if s.Harvest.Retriever == nil {
		return nil, nil, nil
	}
	kinds := simpleRetrievalKinds(job.Scope.Kinds)
	if len(kinds) == 0 {
		return nil, nil, nil
	}
	cleaned := simpleAskableQuestion(cleanSimpleQuestion(job.Question))
	if cleaned == "" {
		cleaned = strings.TrimSpace(job.Question)
	}
	parentQuestion := ""
	continuation := ""
	if job.FollowUpOf != uuid.Nil {
		continuation = s.simpleContinuationBlock(ctx, job)
		if parent := s.parentReport(ctx, job); parent != nil {
			parentQuestion = parent.Question
		}
	}
	searchQuestion := simpleFollowUpQuery(cleaned, parentQuestion)
	var trail []searchTrailEntry
	var kept []simpleCandidate

	if job.FollowUpOf != uuid.Nil {
		if ids := s.parentWorkIDs(ctx, job); len(ids) > 0 {
			req := s.simpleSearchRequest(job, searchQuestion, kinds)
			req.DocumentIDs = ids
			got, hits, err := s.searchAndJudgeSimple(ctx, job, req)
			if err != nil {
				return nil, trail, err
			}
			trail = append(trail, searchTrailEntry{Query: searchQuestion, Hits: hits, Kept: len(got), Source: trailSourceParentWork})
			kept = append(kept, got...)
		}
	}

	queries, err := rewriteSimpleQueries(ctx, s.Model, s.Loader, job.Question, continuation)
	if err != nil {
		return nil, trail, err
	}

	for index, query := range queries {
		if len(kept) > 0 {
			break
		}
		query = simpleFollowUpQuery(query, parentQuestion)
		source := trailSourceRewrite
		if index >= simpleRetryLimit {
			source = trailSourceRetry
		}
		got, hits, err := s.searchAndJudgeSimple(ctx, job, s.simpleSearchRequest(job, query, kinds))
		if err != nil {
			return nil, trail, err
		}
		trail = append(trail, searchTrailEntry{Query: query, Hits: hits, Kept: len(got), Source: source})
		kept = append(kept, got...)
	}

	return rankSimpleCandidates(kept), trail, nil
}

func (s *Service) simpleRetrievalStep(ctx context.Context, job store.ResearchJob) (StepResult, error) {
	if s.Model == nil {
		return StepResult{}, fmt.Errorf("research: model not configured")
	}
	if s.Writer.Store == nil {
		return StepResult{}, fmt.Errorf("research: writer is not configured")
	}
	kept, trail, err := s.retrieveSimpleTrail(ctx, job)
	if err != nil {
		return StepResult{}, err
	}
	rows := simpleRows(kept)
	var rep report.Report
	if len(kept) > 0 {
		rep, err = s.writeSimpleAnswer(ctx, job, kept, rows)
		if err != nil {
			return StepResult{}, err
		}
	}
	if len(rep.Sections) == 0 && len(kept) > 0 {
		rep = s.simpleReportFromKept(ctx, job, kept, rows)
	}
	if len(rep.Sections) == 0 {
		rep = report.Report{
			Question: job.Question, Method: job.Method, Summary: simpleNotCoveredFrom(trail),
			GeneratedAt: time.Now().UTC(), Continues: s.continuationOf(ctx, job),
		}
	}
	for _, entry := range trail {
		rep.SearchTrail = append(rep.SearchTrail, report.SearchTrailEntry{
			Query: entry.Query, Hits: entry.Hits, Kept: entry.Kept, Source: entry.Source,
		})
	}
	writeVersion, _ := s.Loader.Version(simpleWritePromptFile)
	if err := s.Writer.Store.SaveReport(ctx, job.ID, 1, rep, writeVersion, ""); err != nil {
		return StepResult{}, err
	}
	if s.Harvest.Store != nil && len(kept) > 0 {
		for _, c := range kept {
			if err := s.Harvest.Store.SaveEvidence(ctx, job.ID, simpleEvidence(c)); err != nil {
				return StepResult{}, err
			}
		}
	}
	if s.Hub != nil {
		s.Hub.Publish(job.ID.String(), Event{Name: "progress", Detail: map[string]any{
			"job_id": job.ID.String(), "state": string(Done), "sections": len(rep.Sections),
		}})
	}
	return StepResult{Next: Done, EvidenceDelta: len(rep.Sources)}, nil
}
