package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/reading"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/skills"
)

// EvidenceStore is the persistence a harvest needs.
type EvidenceStore interface {
	SaveEvidence(ctx context.Context, jobID uuid.UUID, e store.Evidence) error
	FinishHarvest(ctx context.Context, jobID uuid.UUID, subQuestion, signature string, kept, dropped int) error
	FinishedHarvests(ctx context.Context, jobID uuid.UUID) (map[string]string, error)
	CountEvidence(ctx context.Context, jobID uuid.UUID) (int, error)
	ListEvidence(ctx context.Context, jobID uuid.UUID) ([]store.EvidenceRow, error)
}

type SubQuestionScope struct {
	// Titles are the works as the question named them, shown to the model so it
	// knows which texts it is reading.
	Titles         []string
	DocumentIDs    []int64
	OnlyNamedWorks bool
}

// harvestPromptFile is the system prompt for one sub-agent.
const harvestPromptFile = "research_harvest.prompt"

// HarvestConfig bounds one run.
type HarvestConfig struct {
	// MaxToolCalls is how many search-and-read turns one sub-question may
	// take before it is closed with whatever it kept.
	MaxToolCalls int
	MaxCalls     int
	Concurrency  int
	// WallTime caps the whole step. A harvest that runs longer finishes with
	// the evidence it has rather than holding the lease indefinitely.
	WallTime time.Duration
}

// DefaultHarvest bounds a run that was not configured.
func DefaultHarvest() HarvestConfig {
	return HarvestConfig{MaxToolCalls: 3, MaxCalls: 40, Concurrency: 3, WallTime: 8 * time.Minute}
}

// HarvestResult is what one run achieved. A sub-question that kept nothing is
// named, so the writer can say which part of the question the corpus did not
// answer instead of quietly producing a thinner report.
type HarvestResult struct {
	Evidence   int
	Answered   []string
	Unanswered []string
	Thin       []string
	Reasons    map[string]string
}

// Empty reports that the corpus yielded no usable passage for this job.
func (r HarvestResult) Empty() bool { return r.Evidence == 0 }

// HarvestDeps wires the harvest step.
type HarvestDeps struct {
	Retriever search.Retriever
	Model     model.Model
	Loader    prompts.Loader
	Store     EvidenceStore
	Methods   []string
	// Method returns the chosen method's procedure and declared senses. Nil
	// leaves the prompt without them.
	Method func(name string) (sections skills.Sections)
	// Gaps, when set, replaces the plan's sub-questions with a targeted pass
	// for a self-review's gaps.
	Gaps []string
	// SkipRerank keeps harvest searches on fused order. See HarvestConfig.
	SkipRerank         bool
	Scope              *SubQuestionScope
	ExtraWorks         []int64
	ExcludeDocumentIDs []int64
	Config             HarvestConfig
	Log                *slog.Logger
	// Emit receives progress for the SSE stream. Nil is fine.
	Emit             func(event string, detail map[string]any)
	StandingQuestion string
	// ChunkTexts is read so a quote can be attributed to the chunk that holds it. Nil
	// leaves a joined hit's quote dropped rather than blamed on its first chunk.
	ChunkTexts func(ctx context.Context, ids []int64) (map[int64]string, error)
	// Trace receives step events. Nil records nothing.
	Trace  TraceFunc
	Ledger *passageLedger
}

// TargetedHarvest runs only the gaps a self-review listed. It reuses the
// evidence table, so a chunk already kept is updated rather than duplicated.
func TargetedHarvest(ctx context.Context, job store.ResearchJob, plan Plan, gaps []string, d HarvestDeps) (HarvestResult, error) {
	d.Gaps = gaps
	return Harvest(ctx, job, plan, d)
}

func subQuestionSignature(sub SubQuestion) string {
	return strings.TrimSpace(sub.Text)
}

// Harvest runs one bounded research pass per sub-question and stores what each
// sub-agent kept. A sub-question a previous run finished for the same text is
// skipped, so a restart or a resume after stop picks up where it left off and an
// edited line is harvested again.
func Harvest(ctx context.Context, job store.ResearchJob, plan Plan, d HarvestDeps) (HarvestResult, error) {
	if d.Retriever == nil || d.Model == nil || d.Store == nil {
		return HarvestResult{}, errors.New("research: harvest is not configured")
	}
	cfg := d.Config
	if cfg.MaxToolCalls <= 0 {
		cfg = DefaultHarvest()
	}
	if cfg.WallTime <= 0 {
		cfg.WallTime = DefaultHarvest().WallTime
	}
	harvests, err := d.Store.FinishedHarvests(ctx, job.ID)
	if err != nil {
		return HarvestResult{}, err
	}
	done := map[string]bool{}
	for id, sig := range harvests {
		if sig == "" {
			done[id] = true
			continue
		}
		done[id+"\x00"+sig] = true
	}
	alreadyDone := func(sub SubQuestion) bool {
		return done[sub.ID] || done[sub.ID+"\x00"+subQuestionSignature(sub)]
	}
	methodBody, glossary := "", map[string]string{}
	if d.Method != nil {
		sections := d.Method(plan.Method)
		methodBody, glossary = sections.Harvest, sections.Glossary
	}
	subs := plan.SubQuestions
	if d.Scope != nil {
		scoped := make([]SubQuestion, len(subs))
		copy(scoped, subs)
		for i := range scoped {
			scoped[i].ScopeTitles = d.Scope.Titles
		}
		subs = scoped
	}
	totalQuestions := len(subs)
	if len(d.Gaps) > 0 {
		subs = make([]SubQuestion, 0, len(d.Gaps))
		for i, gap := range d.Gaps {
			subs = append(subs, SubQuestion{
				ID: gapIDForReviewPass(job, i), Text: gap, Queries: []string{gap},
				Rationale: "The self-review found the report does not answer this.",
			})
		}
	}

	runCtx, cancel := context.WithTimeout(ctx, cfg.WallTime)
	defer cancel()

	var mu sync.Mutex
	var out HarvestResult
	var failed []string
	g, gctx := errgroup.WithContext(runCtx)
	if cfg.Concurrency > 0 {
		g.SetLimit(cfg.Concurrency)
	}
	for i := range subs {
		subs[i].Index = i + 1
		subs[i].Total = totalQuestions
	}
	if d.Ledger == nil {
		d.Ledger = newPassageLedger()
	}
	for _, sub := range subs {
		if alreadyDone(sub) {
			mu.Lock()
			out.Answered = append(out.Answered, sub.ID)
			mu.Unlock()
			continue
		}
		g.Go(func() error {
			prompt, perr := d.Loader.Text(harvestPromptFile)
			if perr != nil {
				return perr
			}
			kept, dropped, sufficient, reason, herr := harvestOneRead(gctx, job, plan, sub, methodBody, glossary, d, cfg, prompt)
			if herr != nil {
				if gctx.Err() != nil {
					return herr
				}
				d.logInfo("research_harvest", "outcome", "sub_question_failed", "job_id", job.ID.String(),
					"sub_question", sub.ID, "error", herr.Error())
				mu.Lock()
				out.Unanswered = append(out.Unanswered, sub.ID)
				failed = append(failed, sub.ID)
				mu.Unlock()
				if d.Emit != nil {
					d.Emit("progress", map[string]any{
						"job_id": job.ID.String(), "sub_question": sub.ID, "failed": true, "text": sub.Text,
						"sub_question_text": sub.Text, "sub_question_index": sub.Index, "sub_question_total": sub.Total,
					})
				}
				return nil
			}
			if err := d.Store.FinishHarvest(gctx, job.ID, sub.ID, subQuestionSignature(sub), kept, dropped); err != nil {
				return err
			}
			d.logInfo("research_harvest", "outcome", "sub_question", "job_id", job.ID.String(),
				"sub_question", sub.ID, "kept", kept, "dropped", dropped)
			if d.Emit != nil {
				d.Emit("progress", map[string]any{
					"job_id": job.ID.String(), "sub_question": sub.ID, "kept": kept, "dropped": dropped,
					"text": sub.Text, "sub_question_text": sub.Text,
					"sub_question_index": sub.Index, "sub_question_total": sub.Total,
				})
			}
			mu.Lock()
			if kept > 0 {
				out.Answered = append(out.Answered, sub.ID)
				if !sufficient {
					out.Thin = append(out.Thin, sub.ID)
					if out.Reasons == nil {
						out.Reasons = map[string]string{}
					}
					out.Reasons[sub.ID] = reason
				}
			} else {
				out.Unanswered = append(out.Unanswered, sub.ID)
			}
			mu.Unlock()
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return HarvestResult{}, err
	}
	total, err := d.Store.CountEvidence(ctx, job.ID)
	if err != nil {
		return HarvestResult{}, err
	}
	out.Evidence = total
	slices.Sort(out.Answered)
	slices.Sort(out.Unanswered)
	slices.Sort(out.Thin)
	if len(failed) > 0 {
		d.logInfo("research_harvest", "outcome", "completed_with_failures", "job_id", job.ID.String(),
			"failed", len(failed), "answered", len(out.Answered), "evidence", total)
	}
	return out, nil
}

// step reports what one sub-question is doing right now.
func (d HarvestDeps) step(job store.ResearchJob, sub SubQuestion, phase, text string, extra map[string]any) {
	if d.Emit == nil {
		return
	}
	detail := map[string]any{
		"job_id": job.ID.String(), "sub_question": sub.ID, "phase": phase, "text": text,
		"sub_question_text": sub.Text, "sub_question_index": sub.Index, "sub_question_total": sub.Total,
	}
	for key, value := range extra {
		detail[key] = value
	}
	d.Emit("progress", detail)
}

// truncateAtSentence cuts body to maxRunes at the last sentence boundary that fits,
// falling back to the hard cap only when no boundary exists.
func truncateAtSentence(body string, maxRunes int) string {
	runes := []rune(body)
	if len(runes) <= maxRunes {
		return body
	}
	for i := maxRunes - 1; i >= 0; i-- {
		switch runes[i] {
		case '.', '!', '?':
			return string(runes[:i+1])
		}
	}
	return string(runes[:maxRunes])
}

type passageLedger struct {
	mu      sync.Mutex
	emitted map[int64]bool
	pending []search.Hit
}

func newPassageLedger() *passageLedger {
	return &passageLedger{emitted: map[int64]bool{}}
}

func (l *passageLedger) offer(hits []search.Hit, texts map[int64]string, max int) []map[string]any {
	if l == nil {
		return readingPassages(hits, texts)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	queued := make(map[int64]bool, len(l.pending))
	for _, hit := range l.pending {
		if len(hit.ChunkIDs) > 0 {
			queued[hit.ChunkIDs[0]] = true
		}
	}
	fresh := make([]search.Hit, 0, len(hits)+len(l.pending))
	for _, hit := range hits {
		if len(hit.ChunkIDs) == 0 || l.emitted[hit.ChunkIDs[0]] || queued[hit.ChunkIDs[0]] {
			continue
		}
		queued[hit.ChunkIDs[0]] = true
		fresh = append(fresh, hit)
	}
	l.pending = append(fresh, l.pending...)
	return l.takeLocked(texts, max)
}

func (l *passageLedger) takeLocked(texts map[int64]string, max int) []map[string]any {
	if len(l.pending) == 0 {
		return nil
	}
	unseen := make([]search.Hit, 0, len(l.pending))
	for _, hit := range l.pending {
		if len(hit.ChunkIDs) == 0 || l.emitted[hit.ChunkIDs[0]] {
			continue
		}
		unseen = append(unseen, hit)
	}
	l.pending = unseen
	if len(unseen) == 0 {
		return nil
	}
	previews, picked := readingPassagesFor(unseen, texts, max)
	for _, hit := range picked {
		if len(hit.ChunkIDs) > 0 {
			l.emitted[hit.ChunkIDs[0]] = true
		}
	}
	if len(picked) > 0 {
		l.pending = removeChunks(unseen, picked)
	}
	return previews
}

func removeChunks(hits, picked []search.Hit) []search.Hit {
	used := make(map[int64]bool, len(picked))
	for _, hit := range picked {
		if len(hit.ChunkIDs) > 0 {
			used[hit.ChunkIDs[0]] = true
		}
	}
	out := make([]search.Hit, 0, len(hits))
	for _, hit := range hits {
		if len(hit.ChunkIDs) > 0 && used[hit.ChunkIDs[0]] {
			continue
		}
		out = append(out, hit)
	}
	return out
}

func (l *passageLedger) next(texts map[int64]string, max int) []map[string]any {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.takeLocked(texts, max)
}

func (d HarvestDeps) previewShortlist(ctx context.Context, job store.ResearchJob, sub SubQuestion, hits []search.Hit, query string) map[int64]string {
	texts := d.expandChunkTexts(ctx, hits)
	expandedChars, expandedTokens := expandedSize(texts)
	extra := map[string]any{
		"found": len(hits), "query": query,
		"expanded_chars": expandedChars, "expanded_tokens": expandedTokens,
	}
	if previews := d.Ledger.offer(hits, texts, maxReadingPassages); len(previews) > 0 {
		extra["passages"] = previews
	}
	d.step(job, sub, "shortlisting", fmt.Sprintf(
		"Found %d passages; choosing which are worth reading in full", len(hits),
	), extra)
	return texts
}

func (d HarvestDeps) previewPending(job store.ResearchJob, sub SubQuestion, texts map[int64]string) {
	if d.Emit == nil || d.Ledger == nil {
		return
	}
	if previews := d.Ledger.next(texts, maxReadingPassages); len(previews) > 0 {
		d.step(job, sub, "shortlisting", fmt.Sprintf("Considering %d more passages", len(previews)), map[string]any{
			"found": len(previews), "passages": previews,
		})
	}
}

func readingPassages(chosen []search.Hit, texts map[int64]string) []map[string]any {
	out, _ := readingPassagesFor(chosen, texts, maxReadingPassages)
	return out
}

const maxReadingPassages = 3

func readingPassagesFor(chosen []search.Hit, texts map[int64]string, maxPassages int) ([]map[string]any, []search.Hit) {
	const maxChars = 1200
	out := make([]map[string]any, 0, maxPassages)
	seenChunk := map[int64]bool{}
	perWork := map[string][]search.Hit{}
	order := make([]string, 0, len(chosen))
	for _, hit := range chosen {
		if len(hit.ChunkIDs) > 0 && seenChunk[hit.ChunkIDs[0]] {
			continue
		}
		if len(hit.ChunkIDs) > 0 {
			seenChunk[hit.ChunkIDs[0]] = true
		}
		key := strings.ToLower(strings.TrimSpace(hit.Title))
		if _, seen := perWork[key]; !seen {
			order = append(order, key)
		}
		perWork[key] = append(perWork[key], hit)
	}
	var picked []search.Hit
	for depth := 0; len(picked) < maxPassages; depth++ {
		added := false
		for _, key := range order {
			if depth >= len(perWork[key]) {
				continue
			}
			picked = append(picked, perWork[key][depth])
			added = true
			if len(picked) == maxPassages {
				break
			}
		}
		if !added {
			break
		}
	}
	kept := make([]search.Hit, 0, len(picked))
	for _, hit := range picked {
		body := hit.Passage
		if len(hit.ChunkIDs) > 0 {
			if text := texts[hit.ChunkIDs[0]]; strings.TrimSpace(text) != "" {
				body = text
			}
		}
		body = strings.Join(strings.Fields(body), " ")
		if body == "" {
			continue
		}
		body = truncateAtSentence(body, maxChars)
		entry := map[string]any{"title": strings.TrimSpace(hit.Title), "text": body}
		if len(hit.ChunkIDs) > 0 {
			entry["chunk_id"] = hit.ChunkIDs[0]
		}
		if authors := hit.Authors; len(authors) > 0 {
			entry["authors"] = authors
		}
		out = append(out, entry)
		kept = append(kept, hit)
	}
	return out, kept
}

// titlesOf names the distinct works a set of passages came from, for a status
// line. Two titles then "and N more", because a line that wraps is not a status.
func titlesOf(hits []search.Hit) string {
	seen := make(map[string]bool, len(hits))
	titles := make([]string, 0, len(hits))
	for _, hit := range hits {
		title := strings.TrimSpace(hit.Title)
		if title == "" || seen[title] {
			continue
		}
		seen[title] = true
		titles = append(titles, title)
	}
	switch {
	case len(titles) == 0:
		return "these passages"
	case len(titles) <= 2:
		return strings.Join(titles, " and ")
	default:
		return fmt.Sprintf("%s and %d more", strings.Join(titles[:2], ", "), len(titles)-2)
	}
}

// plural picks the singular or plural form for a count of one.
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func (d HarvestDeps) logInfo(msg string, args ...any) {
	if d.Log != nil {
		d.Log.Info(msg, args...)
	}
}

func readerConfined(sub SubQuestion, scope *SubQuestionScope) bool {
	return len(sub.PinnedIDs) == 0 && scope != nil && scope.OnlyNamedWorks
}

func unconfinedSelectedWorks(scopeIDs, extraWorks []int64) []int64 {
	if len(scopeIDs) > 0 {
		return nil
	}
	return extraWorks
}

func (d HarvestDeps) selectedWorkHits(ctx context.Context, job store.ResearchJob, query string, extraWorks []int64, found []search.Hit) []search.Hit {
	if len(extraWorks) == 0 {
		return nil
	}
	seen := make(map[int64]bool, len(found))
	for _, hit := range found {
		if len(hit.ChunkIDs) > 0 {
			seen[hit.ChunkIDs[0]] = true
		}
	}
	perWork := make([][]search.Hit, 0, len(extraWorks))
	for _, docID := range extraWorks {
		extra, err := d.Retriever.Search(ctx, search.SearchRequest{
			Query: query, Limit: extraWorkCandidates, SkipRerank: d.SkipRerank,
			DocumentIDs: []int64{docID}, ProseOnly: true, MaxPerDocument: search.MaxPerDocumentUnlimited,
			ExcludeDocumentIDs: d.ExcludeDocumentIDs,
			Kinds:              job.Scope.Kinds, ExcludeNews: newsExcluded(job.Scope), NewsOnly: newsOnly(job.Scope),
			PublishedAfter: job.Scope.PublishedAfter, PublishedBefore: job.Scope.PublishedBefore,
		})
		if err != nil {
			d.logInfo("research_harvest", "outcome", "selected_work_failed", "job_id", job.ID.String(),
				"document_id", docID, "error", err.Error())
			continue
		}
		kept := make([]search.Hit, 0, len(extra.Hits))
		for _, hit := range extra.Hits {
			if len(hit.ChunkIDs) == 0 || seen[hit.ChunkIDs[0]] {
				continue
			}
			seen[hit.ChunkIDs[0]] = true
			kept = append(kept, hit)
		}
		perWork = append(perWork, kept)
	}
	return roundRobin(perWork)
}

// perWorkSearchMin is two because one request across a shelf is one ranked list, and a long work fills it.
const perWorkSearchMin = 2

func (d HarvestDeps) searchPerWork(ctx context.Context, req search.SearchRequest) (search.SearchResponse, error) {
	ids := req.DocumentIDs
	perWork := make([][]search.Hit, 0, len(ids))
	var out search.SearchResponse
	for _, docID := range ids {
		one := req
		one.DocumentIDs = []int64{docID}
		resp, err := d.Retriever.Search(ctx, one)
		if err != nil {
			return search.SearchResponse{}, err
		}
		out.Warnings = append(out.Warnings, resp.Warnings...)
		out.TookMS += resp.TookMS
		out.Reranked = out.Reranked || resp.Reranked
		perWork = append(perWork, resp.Hits)
	}
	out.Hits = roundRobin(perWork)
	return out, nil
}

func gapIDForReviewPass(job store.ResearchJob, i int) string {
	return fmt.Sprintf("gap-r%d-%d", job.ReviewRounds, i+1)
}

func (d HarvestDeps) searchTurn(ctx context.Context, job store.ResearchJob, sub SubQuestion, plan Plan, query string, candidates int, scopeIDs []int64, call int) (search.SearchResponse, error) {
	perWork := shapeFor(plan.Method).everyWorkRead && len(scopeIDs) >= perWorkSearchMin
	req := search.SearchRequest{
		Query: query, Limit: candidates, SkipRerank: d.SkipRerank,
		DocumentIDs:        scopeIDs,
		ExcludeDocumentIDs: d.ExcludeDocumentIDs,
		ProseOnly:          true,
		Kinds:              job.Scope.Kinds, ExcludeNews: newsExcluded(job.Scope), NewsOnly: newsOnly(job.Scope),
		PublishedAfter: job.Scope.PublishedAfter, PublishedBefore: job.Scope.PublishedBefore,
	}
	if len(scopeIDs) > 0 {
		req.MaxPerDocument = search.MaxPerDocumentUnlimited
	}
	d.step(job, sub, "searching", fmt.Sprintf("Searching for “%s”", clip(query, 70)), map[string]any{
		"query": query, "turn": call + 1,
	})
	queryStarted := time.Now().UTC()
	var resp search.SearchResponse
	var err error
	if perWork {
		resp, err = d.searchPerWork(ctx, req)
	} else {
		resp, err = d.Retriever.Search(ctx, req)
	}
	queryFinished := time.Now().UTC()
	if err != nil {
		d.Trace.record(ctx, d.Log, job.ID, TraceEvent{
			Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: call + 1, Kind: "query",
			Payload:   map[string]any{"query": query, "limit": candidates, "document_ids": scopeIDs, "error": err.Error()},
			StartedAt: queryStarted, FinishedAt: queryFinished,
		})
		return search.SearchResponse{}, err
	}
	d.Trace.record(ctx, d.Log, job.ID, TraceEvent{
		Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: call + 1, Kind: "query",
		Payload: map[string]any{
			"query": query, "limit": candidates, "document_ids": scopeIDs,
			"returned": len(resp.Hits),
		},
		StartedAt: queryStarted, FinishedAt: queryFinished,
	})
	return resp, nil
}

func roundRobin(perWork [][]search.Hit) []search.Hit {
	out := make([]search.Hit, 0, len(perWork)*extraWorkCandidates)
	for depth := 0; ; depth++ {
		added := false
		for _, hits := range perWork {
			if depth >= len(hits) {
				continue
			}
			out = append(out, hits[depth])
			added = true
		}
		if !added {
			return out
		}
	}
}

func interleavedHits(corpus, selected []search.Hit) []search.Hit {
	if len(selected) == 0 {
		return corpus
	}
	out := make([]search.Hit, 0, len(corpus)+len(selected))
	for i := 0; i < len(corpus) || i < len(selected); i++ {
		if i < len(corpus) {
			out = append(out, corpus[i])
		}
		if i < len(selected) {
			out = append(out, selected[i])
		}
	}
	return out
}

// harvestOne runs one sub-question in two stages per turn.
func harvestOne(ctx context.Context, job store.ResearchJob, plan Plan, sub SubQuestion, method string, glossary map[string]string, d HarvestDeps, cfg HarvestConfig) (int, int, error) {
	prompt, err := d.Loader.Text(harvestPromptFile)
	if err != nil {
		return 0, 0, err
	}
	kept, dropped, _, _, err := harvestOneRead(ctx, job, plan, sub, method, glossary, d, cfg, prompt)
	return kept, dropped, err
}

func harvestOneRead(ctx context.Context, job store.ResearchJob, plan Plan, sub SubQuestion, method string, glossary map[string]string, d HarvestDeps, cfg HarvestConfig, prompt string) (int, int, bool, string, error) {
	var kept, dropped int
	sufficient, reason := false, ""
	extraUsed := false
	var allItems []evidenceItem
	var allAuthors []string
	visible := map[int64]search.Hit{}
	searched := map[string]bool{}
	var scopeIDs []int64
	if len(sub.PinnedIDs) > 0 {
		scopeIDs = append(scopeIDs, sub.PinnedIDs...)
	} else if d.Scope != nil && len(d.Scope.DocumentIDs) > 0 {
		scopeIDs = append(scopeIDs, d.Scope.DocumentIDs...)
	}
	strictScope := readerConfined(sub, d.Scope)
	extraWorks := unconfinedSelectedWorks(scopeIDs, d.ExtraWorks)

	candidates := harvestCandidates
	calls := cfg.MaxToolCalls
	if len(scopeIDs) > 0 {
		candidates = scopedHarvestCandidates
		if calls < scopedMaxToolCalls {
			calls = scopedMaxToolCalls
		}
	}

	for call := 0; call < calls; call++ {
		if ctx.Err() != nil {
			return kept, dropped, sufficient, reason, nil
		}
		query := queryForTurn(sub, call)
		if call > 0 && searched[query] {
			continue
		}
		searched[query] = true
		resp, searchErr := d.searchTurn(ctx, job, sub, plan, query, candidates, scopeIDs, call)
		if searchErr != nil {
			return kept, dropped, sufficient, reason, searchErr
		}
		extra := d.selectedWorkHits(ctx, job, query, extraWorks, resp.Hits)
		resp.Hits = interleavedHits(resp.Hits, extra)
		if len(extraWorks) > 0 {
			recordExtraWorksTrace(ctx, d.Trace, d.Log, job, sub, call+1, query, extraWorks, extra)
		}
		if len(resp.Hits) == 0 && len(scopeIDs) > 0 && !strictScope {
			resp, searchErr = d.Retriever.Search(ctx, search.SearchRequest{
				Query: query, Limit: candidates, SkipRerank: d.SkipRerank,
				ProseOnly:          true,
				ExcludeDocumentIDs: d.ExcludeDocumentIDs,
				Kinds:              job.Scope.Kinds, ExcludeNews: newsExcluded(job.Scope), NewsOnly: newsOnly(job.Scope),
				PublishedAfter: job.Scope.PublishedAfter, PublishedBefore: job.Scope.PublishedBefore,
			})
			if searchErr != nil {
				return kept, dropped, sufficient, reason, searchErr
			}
		}
		if len(resp.Hits) == 0 {
			continue
		}
		for _, hit := range resp.Hits {
			if len(hit.ChunkIDs) > 0 {
				visible[hit.ChunkIDs[0]] = hit
			}
		}

		shortlistTexts := d.previewShortlist(ctx, job, sub, resp.Hits, query)

		d.Trace.record(ctx, d.Log, job.ID, TraceEvent{
			Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: call + 1, Kind: "candidates",
			Payload: map[string]any{
				"query": query, "limit": candidates, "returned": len(resp.Hits),
				"shown": traceHits(shownInShortlist(resp.Hits)),
			},
		})

		shortlist := shortlistPrompt(prompt, job, sub, method, glossary, query, resp.Hits, d.StandingQuestion, shapeFor(plan.Method).everyWorkRead)
		budget := shortlistTokens(len(shortlist))
		zero := 0.0
		shortlistStarted := time.Now().UTC()
		choice, gerr := d.Model.Generate(ctx, model.GenerateRequest{
			Messages:        []model.Message{{Role: "user", Content: shortlist}},
			MaxTokens:       budget,
			Role:            model.RoleUtility,
			AllowShort:      true,
			ReasoningEffort: model.ReasoningEffortLow,
			NoThinking:      true,
			Temperature:     &zero,
		})
		if gerr != nil {
			d.Trace.record(ctx, d.Log, job.ID, TraceEvent{
				Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: call + 1, Kind: "shortlist",
				Payload:   map[string]any{"prompt": shortlist, "error": gerr.Error()},
				StartedAt: shortlistStarted, FinishedAt: time.Now().UTC(),
			})
			return kept, dropped, sufficient, reason, gerr
		}
		if choice.FinishReason == "length" && strings.TrimSpace(choice.Text) == "" {
			d.logInfo("research_harvest", "outcome", "shortlist_retry", "job_id", job.ID.String(),
				"sub_question", sub.ID, "prompt_chars", len(shortlist),
				"max_tokens", budget,
				"reasoning_tokens", choice.Usage.ReasoningTokens)
			choice, gerr = d.Model.Generate(ctx, model.GenerateRequest{
				Messages:        []model.Message{{Role: "user", Content: shortlist}},
				MaxTokens:       budget,
				Role:            model.RoleUtility,
				AllowShort:      true,
				ReasoningEffort: model.ReasoningEffortLow,
				NoThinking:      true,
				Temperature:     &zero,
			})
			if gerr != nil {
				d.Trace.record(ctx, d.Log, job.ID, TraceEvent{
					Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: call + 1, Kind: "shortlist",
					Payload:   map[string]any{"prompt": shortlist, "retry": true, "error": gerr.Error()},
					StartedAt: shortlistStarted, FinishedAt: time.Now().UTC(),
				})
				return kept, dropped, sufficient, reason, gerr
			}
		}
		if choice.FinishReason == "length" && strings.TrimSpace(choice.Text) == "" {
			fallback := topHits(resp.Hits)
			d.logInfo("research_harvest", "outcome", "shortlist_truncated", "job_id", job.ID.String(),
				"sub_question", sub.ID, "prompt_chars", len(shortlist),
				"max_tokens", budget,
				"reasoning_tokens", choice.Usage.ReasoningTokens, "fallback", len(fallback))
			d.Trace.record(ctx, d.Log, job.ID, TraceEvent{
				Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: call + 1, Kind: "shortlist",
				Payload: map[string]any{
					"prompt": shortlist, "answer": choice.Text, "finish": choice.FinishReason,
					"usage": choice.Usage, "fallback": traceHits(fallback),
				},
				StartedAt: shortlistStarted, FinishedAt: time.Now().UTC(),
			})
			if len(fallback) > 0 {
				readKept, readDropped, verdict, readErr := readAndStore(ctx, d, prompt, job, sub, method, glossary, fallback, call+1)
				kept += readKept
				dropped += readDropped
				if readErr != nil {
					return kept, dropped, sufficient, reason, readErr
				}
				if readKept > 0 {
					allItems = append(allItems, verdict.items...)
					allAuthors = append(allAuthors, verdict.authors...)
					sufficient, reason = sufficiencyFor(sub, allItems, kept, verdict.modelSufficient, allAuthors)
				}
				if readKept > 0 && !sufficient && !extraUsed && call+1 < calls {
					extraUsed = true
					sufficient, reason = false, ""
					continue
				}
				if readKept > 0 && sufficient {
					return kept, dropped, true, "", nil
				}
			}
			continue
		}
		wanted := parseChunkIDs(choice.Text, visible)
		if shapeFor(plan.Method).everyWorkRead {
			wanted = coverEveryWork(wanted, shownInShortlist(resp.Hits))
		}
		d.Trace.record(ctx, d.Log, job.ID, TraceEvent{
			Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: call + 1, Kind: "shortlist",
			Payload: map[string]any{
				"prompt": shortlist, "answer": choice.Text, "finish": choice.FinishReason,
				"usage": choice.Usage, "chosen": traceHits(wanted),
			},
			StartedAt: shortlistStarted, FinishedAt: time.Now().UTC(),
		})
		if len(wanted) == 0 {
			d.previewPending(job, sub, shortlistTexts)
		}
		if choice.FinishReason == "length" && len(wanted) > 0 {
			d.logInfo("research_harvest", "outcome", "shortlist_salvaged", "job_id", job.ID.String(),
				"sub_question", sub.ID, "prompt_chars", len(shortlist), "max_tokens", budget,
				"completion_tokens", choice.Usage.OutputTokens,
				"reasoning_tokens", choice.Usage.ReasoningTokens, "chosen", len(wanted))
		}
		if len(wanted) == 0 {
			d.logInfo("research_harvest", "outcome", "shortlist_empty", "job_id", job.ID.String(),
				"sub_question", sub.ID, "candidates", len(resp.Hits),
				"prompt_chars", len(shortlist), "answer_runes", len([]rune(choice.Text)),
				"finish", choice.FinishReason, "max_tokens", budget,
				"completion_tokens", choice.Usage.OutputTokens,
				"reasoning_tokens", choice.Usage.ReasoningTokens,
				"answer", clip(choice.Text, 120))
			continue
		}

		readKept, droppedNow, verdict, readErr := readAndStore(ctx, d, prompt, job, sub, method, glossary, wanted, call+1)
		kept += readKept
		dropped += droppedNow
		if readErr != nil {
			return kept, dropped, false, "", readErr
		}
		if readKept > 0 {
			allItems = append(allItems, verdict.items...)
			allAuthors = append(allAuthors, verdict.authors...)
			sufficient, reason = sufficiencyFor(sub, allItems, kept, verdict.modelSufficient, allAuthors)
		}
		if readKept > 0 && !sufficient && !extraUsed && call+1 < calls {
			extraUsed = true
			sufficient, reason = false, ""
			continue
		}
		break
	}
	return kept, dropped, sufficient, reason, nil
}

func coverEveryWork(chosen, shown []search.Hit) []search.Hit {
	if len(chosen) >= maxReadPerTurn {
		return chosen
	}
	covered := make(map[int64]bool, len(chosen))
	for _, hit := range chosen {
		covered[hit.DocumentID] = true
	}
	out := chosen
	for _, hit := range shown {
		if len(out) == maxReadPerTurn {
			break
		}
		if len(hit.ChunkIDs) == 0 || covered[hit.DocumentID] {
			continue
		}
		covered[hit.DocumentID] = true
		out = append(out, hit)
	}
	return out
}

func readAndStore(ctx context.Context, d HarvestDeps, base string, job store.ResearchJob, sub SubQuestion, method string, glossary map[string]string, chosen []search.Hit, turn int) (int, int, readVerdict, error) {
	if len(chosen) == 0 {
		return 0, 0, readVerdict{}, nil
	}
	texts := d.expandChunkTexts(ctx, chosen)
	expandedChars, expandedTokens := expandedSize(texts)
	readExtra := map[string]any{
		"reading": len(chosen), "works": titlesOf(chosen),
		"expanded_chars": expandedChars, "expanded_tokens": expandedTokens,
	}
	if previews := d.Ledger.offer(chosen, texts, maxReadingPassages); len(previews) > 0 {
		readExtra["passages"] = previews
	}
	d.step(job, sub, "reading", fmt.Sprintf("Reading %d %s: %s",
		len(chosen), plural(len(chosen), "passage", "passages"), titlesOf(chosen)), readExtra)
	prompt := readPrompt(base, job, sub, method, glossary, chosen, d.StandingQuestion, texts)
	readStarted := time.Now().UTC()
	answer, err := d.Model.Generate(ctx, model.GenerateRequest{
		Messages:   []model.Message{{Role: "user", Content: prompt}},
		MaxTokens:  readTokens(len(prompt)),
		Role:       model.RoleUtility,
		AllowShort: true,
		NoThinking: true,
	})
	if err != nil {
		d.Trace.record(ctx, d.Log, job.ID, TraceEvent{
			Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: turn, Kind: "read",
			Payload:   map[string]any{"prompt": prompt, "chosen": traceHits(chosen), "error": err.Error(), "expanded_chars": expandedChars, "expanded_tokens": expandedTokens},
			StartedAt: readStarted, FinishedAt: time.Now().UTC(),
		})
		return 0, 0, readVerdict{}, err
	}
	if answer.FinishReason == "length" && strings.TrimSpace(answer.Text) == "" {
		d.logInfo("research_harvest", "outcome", "read_truncated", "job_id", job.ID.String(),
			"sub_question", sub.ID, "prompt_chars", len(prompt),
			"max_tokens", readTokens(len(prompt)),
			"reasoning_tokens", answer.Usage.ReasoningTokens)
		answer, err = d.Model.Generate(ctx, model.GenerateRequest{
			Messages:   []model.Message{{Role: "user", Content: prompt}},
			MaxTokens:  readTokens(len(prompt)) * 2,
			Role:       model.RoleUtility,
			AllowShort: true,
		})
		if err != nil {
			d.Trace.record(ctx, d.Log, job.ID, TraceEvent{
				Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: turn, Kind: "read",
				Payload:   map[string]any{"prompt": prompt, "chosen": traceHits(chosen), "retry": true, "error": err.Error(), "expanded_chars": expandedChars, "expanded_tokens": expandedTokens},
				StartedAt: readStarted, FinishedAt: time.Now().UTC(),
			})
			return 0, 0, readVerdict{}, err
		}
		if strings.TrimSpace(answer.Text) == "" {
			d.Trace.record(ctx, d.Log, job.ID, TraceEvent{
				Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: turn, Kind: "read",
				Payload: map[string]any{
					"prompt": prompt, "answer": answer.Text, "finish": answer.FinishReason,
					"usage": answer.Usage, "chosen": traceHits(chosen), "retry": true,
					"error":          "the evidence answer was cut off at the output budget",
					"expanded_chars": expandedChars, "expanded_tokens": expandedTokens,
				},
				StartedAt: readStarted, FinishedAt: time.Now().UTC(),
			})
			return 0, 0, readVerdict{}, fmt.Errorf("research: the evidence answer was cut off at the output budget; raise it")
		}
	}
	items, sufficient, _, perr := parseReadAnswer(answer.Text)
	d.Trace.record(ctx, d.Log, job.ID, TraceEvent{
		Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: turn, Kind: "read",
		Payload: map[string]any{
			"prompt": prompt, "answer": answer.Text, "finish": answer.FinishReason,
			"usage": answer.Usage, "chosen": traceHits(chosen), "parse_error": perr != nil,
			"expanded_chars": expandedChars, "expanded_tokens": expandedTokens,
		},
		StartedAt: readStarted, FinishedAt: time.Now().UTC(),
	})
	if perr != nil {
		return 0, 1, readVerdict{}, nil
	}
	kept, dropped := 0, 0
	var keptItems []evidenceItem
	var authors []string
	for _, item := range items {
		owner, ok := attributeQuote(chosen, texts, item)
		if !ok {
			dropped++
			continue
		}
		if err := d.saveKeptEvidence(ctx, job.ID, sub.ID, owner, texts); err != nil {
			return kept, dropped, readVerdict{}, err
		}
		keptItems = append(keptItems, evidenceItem{ChunkID: owner.chunkID, Quote: item.Quote, Note: item.Note})
		authors = append(authors, owner.hit.Authors...)
		authors = append(authors, owner.hit.ReproducedAuthors...)
		kept++
	}
	sufficientNow, finalReason := sufficiencyFor(sub, keptItems, kept, sufficient, authors)
	d.Trace.record(ctx, d.Log, job.ID, TraceEvent{
		Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: turn, Kind: "sufficiency",
		Payload: map[string]any{
			"kept": kept, "sufficient": sufficientNow, "reason": finalReason,
			"model_verdict": modelVerdict(sufficient),
		},
	})
	d.step(job, sub, "sufficiency", sufficiencyStatus(sufficientNow, kept, finalReason), map[string]any{
		"kept": kept, "sufficient": sufficientNow, "reason": finalReason,
	})
	d.logInfo("research_harvest", "outcome", "sufficiency", "job_id", job.ID.String(),
		"sub_question", sub.ID, "turn", turn, "kept", kept, "sufficient", sufficientNow, "reason", finalReason)
	return kept, dropped, readVerdict{items: keptItems, authors: authors, modelSufficient: sufficient}, nil
}

func modelVerdict(sufficient *bool) string {
	switch {
	case sufficient == nil:
		return "unstated"
	case *sufficient:
		return "yes"
	default:
		return "no"
	}
}

func sufficiencyStatus(sufficient bool, kept int, reason string) string {
	if sufficient {
		return fmt.Sprintf("Evidence is sufficient (%d quotes)", kept)
	}
	if reason == "" {
		return fmt.Sprintf("Evidence is thin (%d quotes)", kept)
	}
	return fmt.Sprintf("Evidence is insufficient: %s (%d quotes)", reason, kept)
}

type attributed struct {
	hit     search.Hit
	chunkID int64
	quote   string
	note    string
}

type readVerdict struct {
	items           []evidenceItem
	authors         []string
	modelSufficient *bool
}

func attributeQuote(chosen []search.Hit, texts map[int64]string, item evidenceItem) (attributed, bool) {
	owner := search.Hit{}
	var ids []int64
	for _, hit := range chosen {
		if !containsID(hit.ChunkIDs, item.ChunkID) {
			continue
		}
		owner, ids = hit, hit.ChunkIDs
		break
	}
	if owner.DocumentID == 0 && len(ids) == 0 {
		return attributed{}, false
	}
	if len(ids) == 1 {
		if !quoteIn(item.Quote, owner.Passage) && !quoteIn(item.Quote, texts[ids[0]]) {
			return attributed{}, false
		}
		return attributed{hit: owner, chunkID: ids[0], quote: item.Quote, note: item.Note}, true
	}
	for _, id := range ids {
		text, ok := texts[id]
		if !ok {
			continue
		}
		if quoteIn(item.Quote, text) {
			return attributed{hit: owner, chunkID: id, quote: item.Quote, note: item.Note}, true
		}
	}
	return attributed{}, false
}

func (d HarvestDeps) expandChunkTexts(ctx context.Context, chosen []search.Hit) map[int64]string {
	out := map[int64]string{}
	if d.Retriever == nil {
		return d.chunkTexts(ctx, chosen)
	}
	seen := map[int64]bool{}
	for _, hit := range chosen {
		for _, id := range hit.ChunkIDs {
			if seen[id] {
				continue
			}
			seen[id] = true
			unit, err := d.Retriever.Expand(ctx, id)
			if err != nil || strings.TrimSpace(unit.Text) == "" {
				continue
			}
			out[id] = unit.Text
		}
	}
	missing := make([]search.Hit, 0, len(chosen))
	for _, hit := range chosen {
		for _, id := range hit.ChunkIDs {
			if _, ok := out[id]; !ok {
				missing = append(missing, hit)
				break
			}
		}
	}
	if len(missing) > 0 && d.ChunkTexts != nil {
		for id, text := range d.chunkTexts(ctx, missing) {
			if _, ok := out[id]; !ok {
				out[id] = text
			}
		}
	}
	for _, hit := range chosen {
		if len(hit.ChunkIDs) != 1 || strings.TrimSpace(hit.Passage) == "" {
			continue
		}
		if _, ok := out[hit.ChunkIDs[0]]; !ok {
			out[hit.ChunkIDs[0]] = hit.Passage
		}
	}
	return out
}

func (d HarvestDeps) chunkTexts(ctx context.Context, chosen []search.Hit) map[int64]string {
	out := map[int64]string{}
	if d.ChunkTexts == nil {
		return out
	}
	ids := make([]int64, 0, len(chosen))
	seen := map[int64]bool{}
	for _, hit := range chosen {
		for _, id := range hit.ChunkIDs {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return out
	}
	texts, err := d.ChunkTexts(ctx, ids)
	if err != nil {
		d.logInfo("research_harvest", "outcome", "chunk_texts_failed", "error", err.Error())
		return out
	}
	return texts
}

func expandedSize(texts map[int64]string) (int, int) {
	chars, tokens := 0, 0
	for _, text := range texts {
		if strings.TrimSpace(text) == "" {
			continue
		}
		chars += len(text)
		if n, err := reading.CountTokens(text); err == nil {
			tokens += n
		}
	}
	return chars, tokens
}

func containsID(ids []int64, want int64) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

type traceHit struct {
	ChunkID    int64    `json:"chunk_id"`
	Chunks     []int64  `json:"chunks,omitempty"`
	DocumentID int64    `json:"document_id"`
	Title      string   `json:"title"`
	Section    []string `json:"section"`
	Score      float64  `json:"score"`
	Passage    string   `json:"passage"`
}

func traceHits(hits []search.Hit) []traceHit {
	out := make([]traceHit, 0, len(hits))
	for _, hit := range hits {
		if len(hit.ChunkIDs) == 0 {
			continue
		}
		out = append(out, traceHit{
			ChunkID: hit.ChunkIDs[0], Chunks: append([]int64(nil), hit.ChunkIDs...),
			DocumentID: hit.DocumentID, Title: hit.Title,
			Section: hit.SectionPath, Score: hit.Score, Passage: hit.Passage,
		})
	}
	return out
}

// topHits is the fallback shortlist: the highest-ranked candidates, up to what
// one read can take.
func topHits(hits []search.Hit) []search.Hit {
	out := make([]search.Hit, 0, maxReadPerTurn)
	for _, hit := range hits {
		if len(hit.ChunkIDs) == 0 {
			continue
		}
		out = append(out, hit)
		if len(out) == maxReadPerTurn {
			break
		}
	}
	return out
}

// shortlistTokens sizes the output budget for a shortlist call from its input.
func shortlistTokens(promptChars int) int {
	const perChar = 1
	n := 4_000 + promptChars*perChar/3
	if n > 16_000 {
		return 16_000
	}
	return n
}

// readTokens sizes the output budget for a stage-two call from its input.
func readTokens(promptChars int) int {
	n := 4_000 + promptChars/2
	if n > 16_000 {
		return 16_000
	}
	return n
}

// queryForTurn picks the search query for one turn of a sub-question.
func queryForTurn(sub SubQuestion, call int) string {
	if call < len(sub.Queries) {
		if q := strings.TrimSpace(sub.Queries[call]); q != "" {
			return q
		}
	}
	switch call % 3 {
	case 0:
		return strings.TrimSpace(sub.Text)
	case 1:
		return keywords(sub.Text)
	default:
		return keywords(sub.Queries[0])
	}
}

// queryStop is the question scaffolding a search would not phrase either.
var queryStop = map[string]bool{
	"what": true, "how": true, "why": true, "does": true, "do": true, "did": true,
	"is": true, "are": true, "was": true, "were": true, "the": true, "a": true,
	"an": true, "of": true, "in": true, "on": true, "to": true, "and": true,
	"or": true, "for": true, "with": true, "by": true, "as": true, "that": true,
	"this": true, "it": true, "its": true, "his": true, "her": true, "their": true,
	"which": true, "when": true, "where": true, "who": true, "be": true,
	"has": true, "have": true, "had": true, "from": true, "at": true, "into": true,
}

// keywords drops question scaffolding so a query is closer to how a passage
// would phrase the same idea. It never returns empty: if nothing survives, the
// original text is the query.
func keywords(text string) string {
	words := strings.Fields(strings.ToLower(text))
	kept := make([]string, 0, len(words))
	for _, word := range words {
		clean := strings.Trim(word, "?,.;:!\"'()")
		if clean == "" || queryStop[clean] {
			continue
		}
		kept = append(kept, clean)
	}
	if len(kept) == 0 {
		return strings.TrimSpace(text)
	}
	return strings.Join(kept, " ")
}

// harvestCandidates is how many ranked passages one search shows the model.
const harvestCandidates = 6

// scopedHarvestCandidates is the window when a sub-question is confined to one
// named work. Six passages of a 467-chunk book is 1.3% of it, and for a term-heavy
// query those six were the title page, contents and index.
const (
	scopedHarvestCandidates = 24
	scopedMaxToolCalls      = 6
)

// extraWorkCandidates is the window for one selected work, small enough that 32 cannot crowd out the corpus.
const extraWorkCandidates = 3

// shortlistClip is how much of each passage stage one shows.
const shortlistClip = 700

// shortlistBudget bounds the passage text in one shortlist prompt, in characters.
const shortlistBudget = 24_000

// readBudget bounds the passage text in one stage-two prompt, in characters.
const readBudget = 14_000

func shortlistPrompt(base string, job store.ResearchJob, sub SubQuestion, method string, glossary map[string]string, query string, hits []search.Hit, standing string, everyWork bool) string {
	var b strings.Builder
	b.WriteString(base)
	b.WriteString("\n\nStage 1 of 2: choose passages worth reading.\n")
	writeContext(&b, job, sub, method, glossary, standing)
	fmt.Fprintf(&b, "\nSearch results for %q:\n", query)
	shownHits := shownInShortlist(hits)
	for _, hit := range shownHits {
		section := strings.Join(hit.SectionPath, " › ")
		fmt.Fprintf(&b, "- chunk %d: %s", hit.ChunkIDs[0], hit.Title)
		if section != "" {
			fmt.Fprintf(&b, " — %s", section)
		}
		b.WriteString("\n  ")
		b.WriteString(clip(hit.Passage, shortlistClip))
		b.WriteString("\n")
	}
	if len(shownHits) < len(hits) {
		fmt.Fprintf(&b, "\n(%d further results were not shown; decide from those above.)\n", len(hits)-len(shownHits))
	}
	if everyWork {
		b.WriteString("\nThis comparison gives each work its own section, so choose at least one passage from every work above that speaks to the sub-question: a work left unread cannot be compared.\n")
	}
	b.WriteString("\nAnswer with the chunk ids worth reading in full, as a JSON array of numbers, and nothing else. Example: [12, 15]\n")
	fmt.Fprintf(&b, "Choose at most %d. Choose only passages that bear on the sub-question. If none do, answer [].\n", maxReadPerTurn)
	return b.String()
}

func shownInShortlist(hits []search.Hit) []search.Hit {
	out := make([]search.Hit, 0, len(hits))
	spent := 0
	for _, hit := range hits {
		if len(hit.ChunkIDs) == 0 {
			continue
		}
		clipText := clip(hit.Passage, shortlistClip)
		if spent+len(clipText) > shortlistBudget {
			break
		}
		spent += len(clipText)
		out = append(out, hit)
	}
	return out
}

func readPrompt(base string, job store.ResearchJob, sub SubQuestion, method string, glossary map[string]string, hits []search.Hit, standing string, texts map[int64]string) string {
	var b strings.Builder
	b.WriteString(base)
	b.WriteString("\n\nStage 2 of 2: keep what you can quote.\n")
	writeContext(&b, job, sub, method, glossary, standing)
	b.WriteString("\nPassages:\n")
	spent, shown := 0, 0
	for _, hit := range hits {
		if len(hit.ChunkIDs) == 0 {
			continue
		}
		passage := hit.Passage
		if len(hit.ChunkIDs) == 1 {
			if text := texts[hit.ChunkIDs[0]]; strings.TrimSpace(text) != "" {
				passage = text
			}
		}
		if spent+len(passage) > readBudget && shown > 0 {
			continue
		}
		spent += len(passage)
		shown++
		section := strings.Join(hit.SectionPath, " › ")
		if !labelsEveryConstituent(hit, texts) {
			writePassage(&b, hit.ChunkIDs[0], hit.Title, section, passage)
			continue
		}
		for _, id := range hit.ChunkIDs {
			writePassage(&b, id, hit.Title, section, texts[id])
		}
	}
	b.WriteString("\nAnswer with a JSON array and nothing else: [{\"chunk_id\": 12, \"quote\": \"words copied from that passage\", \"note\": \"why it matters\"}]\n")
	b.WriteString("The quote must appear word for word in the passage. If nothing answers the sub-question, answer [].\n")
	return b.String()
}

func writePassage(b *strings.Builder, id int64, title, section, text string) {
	fmt.Fprintf(b, "\n[chunk %d] %s", id, title)
	if section != "" {
		fmt.Fprintf(b, " — %s", section)
	}
	b.WriteString("\n")
	b.WriteString(text)
	b.WriteString("\n")
}

func labelsEveryConstituent(hit search.Hit, texts map[int64]string) bool {
	if len(hit.ChunkIDs) < 2 {
		return false
	}
	for _, id := range hit.ChunkIDs {
		if _, ok := texts[id]; !ok {
			return false
		}
	}
	return true
}

func writeContext(b *strings.Builder, job store.ResearchJob, sub SubQuestion, method string, glossary map[string]string, standing string) {
	b.WriteString("\nSub-question: ")
	b.WriteString(sub.Text)
	b.WriteString("\n\nThe question: ")
	b.WriteString(job.Question)
	if strings.TrimSpace(standing) != "" {
		b.WriteString("\n\nThis turn continues a finished report, and its question was: ")
		b.WriteString(standing)
		b.WriteString("\nA pronoun or a bare noun in the sub-question refers to that report's subject, not to the corpus at large.")
	}
	if len(sub.ScopeTitles) > 0 {
		b.WriteString("\n\nThese results are confined to the works you named: ")
		for i, title := range sub.ScopeTitles {
			if i > 0 {
				b.WriteString("; ")
			}
			b.WriteString("\"" + title + "\"")
		}
		b.WriteString(". A passage that states how one of them argues is on point even when it does not name the work")
		if len(sub.ScopeTitles) > 1 {
			b.WriteString(", and every one of them has to be reached: a comparison that reads only some of them has nothing to compare")
		}
		b.WriteString(".")
	}
	if method != "" {
		b.WriteString("\n\nMethod:\n")
		b.WriteString(method)
	}
	if len(glossary) == 0 {
		return
	}
	b.WriteString("\n\nTerms, in the sense this method uses:\n")
	terms := make([]string, 0, len(glossary))
	for term := range glossary {
		terms = append(terms, term)
	}
	slices.Sort(terms)
	for _, term := range terms {
		fmt.Fprintf(b, "- %s: %s\n", term, glossary[term])
	}
}

func parseChunkIDs(raw string, visible map[int64]search.Hit) []search.Hit {
	out := make([]search.Hit, 0, maxReadPerTurn)
	for _, id := range chunkIDsIn(raw) {
		if hit, ok := visible[id]; ok && len(hit.ChunkIDs) > 0 {
			out = append(out, hit)
		}
		if len(out) == maxReadPerTurn {
			break
		}
	}
	return out
}

func chunkIDsIn(raw string) []int64 {
	start := strings.Index(raw, "[")
	if start < 0 {
		return nil
	}
	body := raw[start:]
	dec := json.NewDecoder(strings.NewReader(body))
	dec.UseNumber()
	var ids []int64
	depth, key := 0, ""
	pendingKey := false
	for {
		tok, err := dec.Token()
		if err != nil {
			return ids
		}
		switch v := tok.(type) {
		case json.Delim:
			switch v {
			case '[', '{':
				depth++
				if v == '{' {
					key, pendingKey = "", true
				}
			case ']':
				depth--
				if depth == 0 {
					return ids
				}
			case '}':
				depth--
			case ',':
				if depth > 1 {
					key, pendingKey = "", true
				}
			}
		case string:
			if pendingKey {
				key = v
			}
			pendingKey = false
		case json.Number:
			named := depth == 1 || (depth == 2 && key == "chunk_id")
			key, pendingKey = "", false
			id, err := v.Int64()
			if err != nil || !named || !numberEnded(body, dec.InputOffset()) {
				continue
			}
			ids = append(ids, id)
		}
	}
}

func numberEnded(body string, offset int64) bool {
	if offset <= 0 || offset >= int64(len(body)) {
		return false
	}
	switch body[offset] {
	case ',', '}', ']', ' ', '\t', '\n', '\r':
		return true
	}
	return false
}

// maxReadPerTurn bounds stage two, so one turn cannot send a whole book.
const maxReadPerTurn = 4

type evidenceItem struct {
	ChunkID int64  `json:"chunk_id"`
	Quote   string `json:"quote"`
	Note    string `json:"note"`
}

func quoteIn(quote, passage string) bool {
	return reading.QuoteAppears(quote, passage)
}

func (d HarvestDeps) saveKeptEvidence(ctx context.Context, jobID uuid.UUID, sub string, owner attributed, texts map[int64]string) error {
	e := evidenceOf(sub, owner.hit, owner)
	passage := texts[owner.chunkID]
	if strings.TrimSpace(passage) == "" {
		passage = owner.hit.Passage
	}
	if rows, err := d.Store.ListEvidence(ctx, jobID); err == nil {
		for _, row := range rows {
			if row.SubQuestion == sub && row.ChunkID == e.ChunkID {
				e.Quote = mergeHarvestQuote(passage, row.Quote, e.Quote)
				if strings.TrimSpace(e.Note) == "" {
					e.Note = row.Note
				}
				break
			}
		}
	}
	return d.Store.SaveEvidence(ctx, jobID, e)
}

func mergeHarvestQuote(passage, previous, next string) string {
	previous = strings.TrimSpace(previous)
	next = strings.TrimSpace(next)
	if previous == "" {
		return next
	}
	if next == "" {
		return previous
	}
	if quoteIn(previous, next) {
		return next
	}
	if quoteIn(next, previous) {
		return previous
	}
	if start, end, ok := coveringSpan(passage, previous, next); ok {
		return strings.TrimSpace(passage[start:end])
	}
	return previous + " " + next
}

func coveringSpan(passage, a, b string) (int, int, bool) {
	passage = strings.TrimSpace(passage)
	if passage == "" {
		return 0, 0, false
	}
	aStart := strings.Index(passage, a)
	bStart := strings.Index(passage, b)
	if aStart < 0 || bStart < 0 {
		return 0, 0, false
	}
	start := aStart
	if bStart < start {
		start = bStart
	}
	end := aStart + len(a)
	if bEnd := bStart + len(b); bEnd > end {
		end = bEnd
	}
	return start, end, true
}

func evidenceOf(sub string, hit search.Hit, item attributed) store.Evidence {
	var published *time.Time
	if hit.PublishedAt != nil && !hit.PublishedAt.IsZero() {
		t := *hit.PublishedAt
		published = &t
	}
	return store.Evidence{
		ChunkID: item.chunkID, DocumentID: hit.DocumentID, SubQuestion: sub,
		Quote: item.quote, Note: item.note, Title: hit.Title, Kind: string(hit.Kind),
		SourceName: hit.SourceName, Authors: hit.Authors, PublishedAt: published,
		DeepLink: hit.DeepLink, SourceLink: hit.SourceLink,
		SectionPath: hit.SectionPath, Truncated: false, Locator: hit.Locator,
		ReproducedWork: hit.ReproducedWork, ReproducedAuthors: append([]string(nil), hit.ReproducedAuthors...),
	}
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func recordExtraWorksTrace(ctx context.Context, trace TraceFunc, log *slog.Logger, job store.ResearchJob, sub SubQuestion, turn int, query string, extraWorks []int64, extra []search.Hit) {
	trace.record(ctx, log, job.ID, TraceEvent{
		Stage: string(Harvesting), SubQuestionID: sub.ID, Turn: turn, Kind: "query",
		Payload: map[string]any{
			"query": query, "extra_document_ids": extraWorks,
			"returned": len(extra), "shown": traceHits(extra),
		},
	})
}
