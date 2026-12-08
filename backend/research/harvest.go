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
)

// EvidenceStore is the persistence a harvest needs.
type EvidenceStore interface {
	SaveEvidence(ctx context.Context, jobID uuid.UUID, e store.Evidence) error
	FinishHarvest(ctx context.Context, jobID uuid.UUID, subQuestion string, kept, dropped int) error
	FinishedHarvests(ctx context.Context, jobID uuid.UUID) ([]string, error)
	CountEvidence(ctx context.Context, jobID uuid.UUID) (int, error)
	ListEvidence(ctx context.Context, jobID uuid.UUID) ([]store.EvidenceRow, error)
}

// SubQuestionScope confines a sub-question's searches to the works the question
// named.
//
// It holds every work, not the first one. A plan naming two books used to scope to
// the first alone, so the second was never searched and the report could not cite
// it — the reader had approved two sources and the job silently read one. The
// search request already accepts a list of document ids; this type was the only
// thing limiting it to one.
type SubQuestionScope struct {
	// Titles are the works as the question named them, shown to the model so it
	// knows which texts it is reading.
	Titles      []string
	DocumentIDs []int64
}

// Title is the scope described for a prompt: one title, or a list when the
// question named several. Never empty, because a scope with no titles is no
// scope at all.
func (s *SubQuestionScope) Title() string {
	if s == nil || len(s.Titles) == 0 {
		return ""
	}
	return strings.Join(s.Titles, " and ")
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
//
// WallTime is 8 minutes, raised from 4 after a four-sub-question plan against two
// books needed about seven: the old cap expired with every sub-question but the
// last finished, and because the expiry lands mid-call it was reported as a model
// failure rather than as a soft close. The job then spent a retry to reach the
// same place. A cap below the normal cost of a real plan is not a bound, it is a
// fault.
//
// This is the number the evaluation stage should settle, not a judgement call:
// see the F08 note in planning/phases/INDEX.md.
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
	Method func(name string) (body string, glossary map[string]string)
	// Gaps, when set, replaces the plan's sub-questions with a targeted pass
	// for a self-review's gaps.
	Gaps []string
	// SkipRerank keeps harvest searches on fused order. See HarvestConfig.
	SkipRerank bool
	// Scope is the document a sub-question is confined to, when the question
	// named a work the corpus holds. Empty searches the whole corpus.
	//
	// Without this, a question about a book competed against every article
	// written about that book: the top hits were all commentary, the model
	// correctly found nothing quotable in them, and five of six sub-questions
	// kept no evidence at all — so the report answered "the evidence does not
	// contain..." instead of answering the question.
	Scope  *SubQuestionScope
	Config HarvestConfig
	Log    *slog.Logger
	// Emit receives progress for the SSE stream. Nil is fine.
	Emit func(event string, detail map[string]any)
}

// TargetedHarvest runs only the gaps a self-review listed. It reuses the
// evidence table, so a chunk already kept is updated rather than duplicated.
func TargetedHarvest(ctx context.Context, job store.ResearchJob, plan Plan, gaps []string, d HarvestDeps) (HarvestResult, error) {
	d.Gaps = gaps
	return Harvest(ctx, job, plan, d)
}

// Harvest runs one bounded research pass per sub-question and stores what each
// sub-agent kept. A sub-question a previous run finished is skipped, so a
// restart resumes rather than repeating.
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
	done := map[string]bool{}
	harvests, err := d.Store.FinishedHarvests(ctx, job.ID)
	if err != nil {
		return HarvestResult{}, err
	}
	for _, id := range harvests {
		done[id] = true
	}
	methodBody, glossary := "", map[string]string{}
	if d.Method != nil {
		methodBody, glossary = d.Method(plan.Method)
	}
	subs := plan.SubQuestions
	if d.Scope != nil {
		// Copy, so the stored plan is never mutated: the scope is derived at run
		// time and must not leak into what the reader approved.
		scoped := make([]SubQuestion, len(subs))
		copy(scoped, subs)
		for i := range scoped {
			scoped[i].Scope = d.Scope.Title()
		}
		subs = scoped
	}
	if len(d.Gaps) > 0 {
		subs = make([]SubQuestion, 0, len(d.Gaps))
		for i, gap := range d.Gaps {
			subs = append(subs, SubQuestion{
				ID: fmt.Sprintf("gap-%d", i+1), Text: gap, Queries: []string{gap},
				// A gap is already the reason: it is what the self-review said
				// the report could not answer. The rationale only has to exist,
				// because a plan-shaped sub-question is validated the same way.
				Rationale: "The self-review found the report does not answer this.",
			})
		}
	}

	// The wall-time cap is a deadline, not a hard kill: a sub-question checks it
	// between turns and closes with what it has, so a slow provider degrades
	// into a thinner report instead of a job that never finishes.
	runCtx, cancel := context.WithTimeout(ctx, cfg.WallTime)
	defer cancel()

	var mu sync.Mutex
	var out HarvestResult
	// failed names the sub-questions whose own step errored. They are recorded as
	// unanswered and the harvest carries on, so one expensive sub-question cannot
	// cost the whole report.
	var failed []string
	g, gctx := errgroup.WithContext(runCtx)
	if cfg.Concurrency > 0 {
		g.SetLimit(cfg.Concurrency)
	}
	for _, sub := range subs {
		if done[sub.ID] {
			mu.Lock()
			out.Answered = append(out.Answered, sub.ID)
			mu.Unlock()
			continue
		}
		g.Go(func() error {
			kept, dropped, herr := harvestOne(gctx, job, plan, sub, methodBody, glossary, d, cfg)
			if herr != nil {
				// A context error means the whole step is being torn down — a
				// cancel, or the wall-time cap — and that must still stop
				// everything. Anything else is one sub-question's problem: record
				// it as unanswered and let the rest of the harvest finish, so a
				// report is written from what the other sub-questions found.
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
					})
				}
				return nil
			}
			if err := d.Store.FinishHarvest(gctx, job.ID, sub.ID, kept, dropped); err != nil {
				return err
			}
			d.logInfo("research_harvest", "outcome", "sub_question", "job_id", job.ID.String(),
				"sub_question", sub.ID, "kept", kept, "dropped", dropped)
			if d.Emit != nil {
				d.Emit("progress", map[string]any{
					"job_id": job.ID.String(), "sub_question": sub.ID, "kept": kept, "dropped": dropped,
					// The text is what a person reads. The id is for the log.
					"text": sub.Text,
				})
			}
			mu.Lock()
			if kept > 0 {
				out.Answered = append(out.Answered, sub.ID)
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
	if len(failed) > 0 {
		d.logInfo("research_harvest", "outcome", "completed_with_failures", "job_id", job.ID.String(),
			"failed", len(failed), "answered", len(out.Answered), "evidence", total)
	}
	return out, nil
}

// step reports what one sub-question is doing right now.
//
// Before this, a sub-question emitted nothing between starting and finishing, so
// a four-minute turn left the status line with nothing true to say and the reader
// watching a spinner. Everything here is a fact the code already has at that
// point — the query it is about to run, the number of passages a search returned,
// how many it is about to read — so the line describes the work rather than
// narrating it.
//
// `phase` is the machine-readable value; `text` is the sentence. Both are sent so
// the UI can style a phase without parsing English.
func (d HarvestDeps) step(job store.ResearchJob, sub SubQuestion, phase, text string, extra map[string]any) {
	if d.Emit == nil {
		return
	}
	detail := map[string]any{
		"job_id": job.ID.String(), "sub_question": sub.ID, "phase": phase, "text": text,
	}
	for key, value := range extra {
		detail[key] = value
	}
	d.Emit("progress", detail)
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

// harvestOne runs one sub-question in two stages per turn.
//
// Stage one shows the model a short list — title, section, and the opening of
// each passage — and asks which ones are worth reading. Stage two sends those
// passages in full and asks for the quotes. The split exists because the
// earlier one-shot prompt clipped every passage to 400 characters while the
// median chunk is over 1,800, so the model could not quote anything and
// answered with an empty array: the harvest stored nothing and the job spun.
func harvestOne(ctx context.Context, job store.ResearchJob, plan Plan, sub SubQuestion, method string, glossary map[string]string, d HarvestDeps, cfg HarvestConfig) (int, int, error) {
	prompt, err := d.Loader.Text(harvestPromptFile)
	if err != nil {
		return 0, 0, err
	}
	var kept, dropped int
	visible := map[int64]search.Hit{}
	searched := map[string]bool{}
	// The sub-question is confined to the work the question named, when the
	// corpus holds it. See HarvestDeps.Scope.
	var scopeIDs []int64
	if d.Scope != nil && len(d.Scope.DocumentIDs) > 0 {
		// Every work the plan named. Copy, so a caller's slice is never mutated.
		scopeIDs = append(scopeIDs, d.Scope.DocumentIDs...)
	}

	// Candidates per call, and calls per sub-question.
	//
	// A scoped sub-question reads one work, so it needs far more of it: six
	// passages out of a 467-chunk book is 1.3%, and the first six were the title
	// page, the contents and the index. Unscoped searches keep the smaller window
	// because a broad question wants breadth, not depth.
	candidates := harvestCandidates
	calls := cfg.MaxToolCalls
	if len(scopeIDs) > 0 {
		candidates = scopedHarvestCandidates
		if calls < scopedMaxToolCalls {
			calls = scopedMaxToolCalls
		}
	}
	// A sub-question that fails must not fail the job. See Harvest, which owns
	// that decision for the whole run; this function just reports what it got.

	for call := 0; call < calls; call++ {
		if ctx.Err() != nil {
			// The wall-time cap closed the step. Keep what was found.
			return kept, dropped, nil
		}
		query := queryForTurn(sub, call)
		// A turn whose query this sub-question has already searched would fetch
		// the same candidates and see the same passages again. That happened
		// whenever the planner gave one query — the common case — and it wasted
		// every turn after the first. Skipping leaves the budget for a query that
		// might find something new.
		if call > 0 && searched[query] {
			continue
		}
		searched[query] = true
		req := search.SearchRequest{
			Query: query, Limit: candidates, SkipRerank: d.SkipRerank,
			DocumentIDs: scopeIDs,
			// Research wants passages a reader could cite, so the index and
			// contents are excluded: they name every term a query contains and
			// can never answer one.
			ProseOnly: true,
		}
		if len(scopeIDs) > 0 {
			// The reader asked about this work, so the per-document cap is the
			// wrong tool: it exists to stop a broad query being filled by one
			// article's near-duplicates.
			req.MaxPerDocument = search.MaxPerDocumentUnlimited
		}
		d.step(job, sub, "searching", fmt.Sprintf("Searching for “%s”", clip(query, 70)), map[string]any{
			"query": query, "turn": call + 1,
		})
		resp, gerr := d.Retriever.Search(ctx, req)
		if gerr != nil {
			return kept, dropped, gerr
		}
		// A scoped search that finds nothing is not the end of the search: the
		// reader's question may be about how the work is discussed, which lives
		// outside it. Fall back to the corpus once, so scoping sharpens the
		// search without capping what can be found.
		if len(resp.Hits) == 0 && len(scopeIDs) > 0 {
			resp, gerr = d.Retriever.Search(ctx, search.SearchRequest{
				Query: query, Limit: candidates, SkipRerank: d.SkipRerank,
				ProseOnly: true,
			})
			if gerr != nil {
				return kept, dropped, gerr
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

		d.step(job, sub, "shortlisting", fmt.Sprintf(
			"Found %d passages; choosing which are worth reading in full", len(resp.Hits),
		), map[string]any{"found": len(resp.Hits), "query": query})

		// Stage one: which of these are worth reading in full?
		shortlist := shortlistPrompt(prompt, job, sub, method, glossary, query, resp.Hits)
		choice, gerr := d.Model.Generate(ctx, model.GenerateRequest{
			Messages: []model.Message{{Role: "user", Content: shortlist}},
			// The answer is a short list of ids, but the budget is for reasoning,
			// not for the answer. A reasoning model given 400 tokens spent all of
			// them thinking and returned nothing, with finish reason "length" —
			// so every sub-question kept zero passages and the whole job failed
			// with no_evidence. The same trap hit the planner and the writer.
			//
			// A flat 4,000 still truncated on some sub-questions, so the budget
			// scales with the input: a longer shortlist is a harder judgement and
			// this model's thinking grows with what it is asked to weigh.
			MaxTokens: shortlistTokens(len(shortlist)),
			Role:      model.RoleUtility,
			// The whole answer is a list of ids, or `[]` for nothing.
			AllowShort: true,
		})
		if gerr != nil {
			return kept, dropped, gerr
		}
		// A truncated shortlist is not "nothing is relevant", and it is not a verdict
		// either: the model was still reasoning when it hit the ceiling. Measured across
		// two runs, every truncation had reasoning_tokens exactly equal to max_tokens, so
		// the budget — not the judgement — was the limit. Retry once with double, the same
		// way stage two does, because falling back to the top hits silently substitutes
		// search order for the judgement this call exists to make.
		if choice.FinishReason == "length" && strings.TrimSpace(choice.Text) == "" {
			d.logInfo("research_harvest", "outcome", "shortlist_retry", "job_id", job.ID.String(),
				"sub_question", sub.ID, "prompt_chars", len(shortlist),
				"max_tokens", shortlistTokens(len(shortlist)),
				"reasoning_tokens", choice.Usage.ReasoningTokens)
			choice, gerr = d.Model.Generate(ctx, model.GenerateRequest{
				Messages:   []model.Message{{Role: "user", Content: shortlist}},
				MaxTokens:  shortlistTokens(len(shortlist)) * 2,
				Role:       model.RoleUtility,
				AllowShort: true,
			})
			if gerr != nil {
				return kept, dropped, gerr
			}
		}
		if choice.FinishReason == "length" && strings.TrimSpace(choice.Text) == "" {
			// Still truncated at double the budget, so read the highest-ranked
			// candidates rather than losing the sub-question: the search already
			// ordered them, the top few are the best available guess, and an empty
			// answer here becomes a missing section in the report.
			fallback := topHits(resp.Hits)
			d.logInfo("research_harvest", "outcome", "shortlist_truncated", "job_id", job.ID.String(),
				"sub_question", sub.ID, "prompt_chars", len(shortlist),
				"max_tokens", shortlistTokens(len(shortlist))*2,
				"reasoning_tokens", choice.Usage.ReasoningTokens, "fallback", len(fallback))
			if len(fallback) > 0 {
				readKept, readDropped, readErr := readAndStore(ctx, d, prompt, job, sub, method, glossary, fallback)
				kept += readKept
				dropped += readDropped
				if readErr != nil {
					return kept, dropped, readErr
				}
			}
			continue
		}
		wanted := parseChunkIDs(choice.Text, visible)
		if len(wanted) == 0 {
			// Nothing looked worth reading. Ask with the next query rather than
			// re-reading the same result set.
			//
			// Log the shape of the answer and what the provider charged for it,
			// never the prompt: a shortlist that returns `[]` for every
			// sub-question looks identical to a model that ran out of output
			// budget while thinking, and that ambiguity cost several debugging
			// rounds where sub-questions kept nothing with no error anywhere.
			d.logInfo("research_harvest", "outcome", "shortlist_empty", "job_id", job.ID.String(),
				"sub_question", sub.ID, "candidates", len(resp.Hits),
				"prompt_chars", len(shortlist), "answer_runes", len([]rune(choice.Text)),
				"finish", choice.FinishReason, "max_tokens", 4000,
				"completion_tokens", choice.Usage.OutputTokens,
				"reasoning_tokens", choice.Usage.ReasoningTokens,
				"answer", clip(choice.Text, 120))
			continue
		}

		// Stage two: read those passages and quote them.
		readKept, droppedNow, readErr := readAndStore(ctx, d, prompt, job, sub, method, glossary, wanted)
		kept += readKept
		dropped += droppedNow
		if readErr != nil {
			return kept, dropped, readErr
		}
	}
	return kept, dropped, nil
}

// readAndStore is stage two: send the chosen passages whole and keep the quotes
// that check out.
//
// It is a function because two paths reach it — the model's shortlist, and the
// ranked fallback when the shortlist ran out of budget. The quote check must be
// identical on both or the fallback would store passages the normal path
// rejects.
func readAndStore(ctx context.Context, d HarvestDeps, base string, job store.ResearchJob, sub SubQuestion, method string, glossary map[string]string, chosen []search.Hit) (int, int, error) {
	if len(chosen) == 0 {
		return 0, 0, nil
	}
	// Named by title, because "reading 4 passages" says nothing a reader can
	// check. The titles are the works, which is what they are deciding about.
	d.step(job, sub, "reading", fmt.Sprintf("Reading %d %s: %s",
		len(chosen), plural(len(chosen), "passage", "passages"), titlesOf(chosen)),
		map[string]any{"reading": len(chosen), "works": titlesOf(chosen)})
	prompt := readPrompt(base, job, sub, method, glossary, chosen)
	answer, err := d.Model.Generate(ctx, model.GenerateRequest{
		Messages: []model.Message{{Role: "user", Content: prompt}},
		// Whole passages, and the answer is a JSON array of quotes that must be
		// copied exactly — so the budget is for the quotes plus reasoning.
		MaxTokens: readTokens(len(prompt)),
		Role:      model.RoleUtility,
		// `[]` is a valid answer meaning the passages do not bear on the
		// sub-question, and the parser checks the shape.
		AllowShort: true,
	})
	if err != nil {
		return 0, 0, err
	}
	if answer.FinishReason == "length" && strings.TrimSpace(answer.Text) == "" {
		// Retry once with a larger budget, because the alternative is losing
		// every passage this turn read. This is the last place a budget error is
		// allowed to be silent: the caller records the sub-question as unanswered
		// rather than failing the job.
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
			return 0, 0, err
		}
		if strings.TrimSpace(answer.Text) == "" {
			return 0, 0, fmt.Errorf("research: the evidence answer was cut off at the output budget; raise it")
		}
	}
	items, perr := parseEvidence(answer.Text)
	if perr != nil {
		return 0, 1, nil
	}
	kept, dropped := 0, 0
	byID := make(map[int64]search.Hit, len(chosen))
	for _, hit := range chosen {
		if len(hit.ChunkIDs) > 0 {
			byID[hit.ChunkIDs[0]] = hit
		}
	}
	for _, item := range items {
		hit, ok := byID[item.ChunkID]
		if !ok || !quoteIn(item.Quote, hit.Passage) {
			dropped++
			continue
		}
		if err := d.Store.SaveEvidence(ctx, job.ID, evidenceOf(sub.ID, hit, item)); err != nil {
			return kept, dropped, err
		}
		kept++
	}
	return kept, dropped, nil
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
//
// The floor covers the instructions; the ceiling stops one call being
// unbounded. The ratio exists because this model thinks in proportion to what it
// is asked to weigh, and a flat number that worked for six candidates truncated
// for seventeen.
func shortlistTokens(promptChars int) int {
	const perChar = 1 // about one output token of thinking per input character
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
//
// A plan usually gives one query, so the old code searched that same query on
// every turn and spent the whole budget re-reading one result set. Later turns
// now vary the approach: the planner's own queries first, then the sub-question
// in its own words, then a version with the stop words and question scaffolding
// removed. They are different strings over the same intent, which is what makes
// a second turn worth the call.
func queryForTurn(sub SubQuestion, call int) string {
	if call < len(sub.Queries) {
		if q := strings.TrimSpace(sub.Queries[call]); q != "" {
			return q
		}
	}
	// Past the planner's queries: widen the words rather than repeat them.
	switch call % 3 {
	case 0:
		return strings.TrimSpace(sub.Text)
	case 1:
		return keywords(sub.Text)
	default:
		// The planner's first query without its scaffolding words, which pulls a
		// different candidate set out of BM25 for the same intent.
		return keywords(sub.Queries[0])
	}
}

// keywords drops question scaffolding so a query is closer to how a passage
// would phrase the same idea. It never returns empty: if nothing survives, the
// original text is the query.
func keywords(text string) string {
	stop := map[string]bool{
		"what": true, "how": true, "why": true, "does": true, "do": true, "did": true,
		"is": true, "are": true, "was": true, "were": true, "the": true, "a": true,
		"an": true, "of": true, "in": true, "on": true, "to": true, "and": true,
		"or": true, "for": true, "with": true, "by": true, "as": true, "that": true,
		"this": true, "it": true, "its": true, "his": true, "her": true, "their": true,
		"which": true, "when": true, "where": true, "who": true, "be": true,
		"has": true, "have": true, "had": true, "from": true, "at": true, "into": true,
	}
	words := strings.Fields(strings.ToLower(text))
	kept := make([]string, 0, len(words))
	for _, word := range words {
		clean := strings.Trim(word, "?,.;:!\"'()")
		if clean == "" || stop[clean] {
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
// named work.
//
// Six passages of a 467-chunk book is 1.3% of it, and the first six for a
// term-heavy query were the title page, the contents and the index. A question
// about a book has to be able to read a meaningful slice of that book.
//
// These numbers are a first correction, not a settled answer. How wide the
// window should be against the cost of a long prompt, and how many turns a
// sub-question should get, are questions for the evaluation stage rather than
// judgement calls here: see the F08 note in planning/phases/INDEX.md. Raising
// them is cheap to try and easy to overfit, so the values are named constants in
// one place.
const (
	scopedHarvestCandidates = 24
	scopedMaxToolCalls      = 6
)

// shortlistClip is how much of each passage stage one shows.
//
// The median chunk in this corpus is about 1,800 characters, so a 240-character
// clip was 13% of the text: an index entry and an argument passage look equally
// uninformative in that much, and the model was being asked to judge what to
// read from a fragment. 700 is still a clip, but it contains a paragraph's
// subject and at least one claim.
const shortlistClip = 700

// shortlistBudget bounds the passage text in one shortlist prompt, in
// characters.
//
// A candidate *count* is the wrong bound, because chunks vary hugely: 24
// candidates of the median length is about 44,000 characters, roughly 10,000
// tokens, which is too much for a utility call to reason over — a real job
// truncated its answer at the output budget because the input left no room to
// think. Twenty short candidates and four long ones cost very different amounts,
// and only a character budget controls the cost.
//
// 12,000 characters is about 3,000 tokens of passage: enough for six to eight
// median chunks with their opening paragraphs, which is what a judgement needs.
const shortlistBudget = 12_000

// readBudget bounds the passage text in one stage-two prompt, in characters.
//
// Stage two sends passages whole, because the quote check compares the model's
// quote against the stored text and a clipped passage cannot be quoted. Four
// median chunks is about 7,200 characters, but four long ones measured 20,601 —
// and that was enough for a reasoning model to spend its entire 6,000-token
// budget thinking and return nothing. The budget bounds the input so there is
// room left to answer.
//
// A passage that does not fit is skipped rather than clipped: a clipped passage
// would fail the quote check and be counted as a drop, which is a worse outcome
// than not reading it.
const readBudget = 14_000

// shortlistPrompt lists the candidates by title and section so the model
// chooses what to read, instead of quoting from a clip it cannot see.
//
// The passage text is bounded by shortlistBudget, not by a candidate count: the
// number of candidates that fit depends entirely on how long they are, and an
// unbounded prompt left a real job unable to answer at all. Candidates that do
// not fit are not shown, which is honest — the search still ranked them, and the
// next turn asks with the next query.
func shortlistPrompt(base string, job store.ResearchJob, sub SubQuestion, method string, glossary map[string]string, query string, hits []search.Hit) string {
	var b strings.Builder
	b.WriteString(base)
	b.WriteString("\n\nStage 1 of 2: choose passages worth reading.\n")
	writeContext(&b, job, sub, method, glossary)
	fmt.Fprintf(&b, "\nSearch results for %q:\n", query)
	spent, shown := 0, 0
	for _, hit := range hits {
		if len(hit.ChunkIDs) == 0 {
			continue
		}
		clipText := clip(hit.Passage, shortlistClip)
		if spent+len(clipText) > shortlistBudget {
			break
		}
		spent += len(clipText)
		shown++
		section := strings.Join(hit.SectionPath, " › ")
		fmt.Fprintf(&b, "- chunk %d: %s", hit.ChunkIDs[0], hit.Title)
		if section != "" {
			// The section is how a reader tells a chapter from an index entry, so
			// the model needs it too.
			fmt.Fprintf(&b, " — %s", section)
		}
		b.WriteString("\n  ")
		b.WriteString(clipText)
		b.WriteString("\n")
	}
	if shown < len(hits) {
		// Saying so lets the model judge from what it has rather than infer that
		// the list ended.
		fmt.Fprintf(&b, "\n(%d further results were not shown; decide from those above.)\n", len(hits)-shown)
	}
	b.WriteString("\nAnswer with the chunk ids worth reading in full, as a JSON array of numbers, and nothing else. Example: [12, 15]\n")
	fmt.Fprintf(&b, "Choose at most %d. Choose only passages that bear on the sub-question. If none do, answer [].\n", maxReadPerTurn)
	return b.String()
}

// readPrompt sends the chosen passages whole, so every quote comes from text
// the model actually read.
func readPrompt(base string, job store.ResearchJob, sub SubQuestion, method string, glossary map[string]string, hits []search.Hit) string {
	var b strings.Builder
	b.WriteString(base)
	b.WriteString("\n\nStage 2 of 2: keep what you can quote.\n")
	writeContext(&b, job, sub, method, glossary)
	b.WriteString("\nPassages:\n")
	spent, shown := 0, 0
	for _, hit := range hits {
		if len(hit.ChunkIDs) == 0 {
			continue
		}
		// Whole passages only, and only as many as fit readBudget. A clip would
		// fail the quote check, and an unbounded prompt left a reasoning model
		// with no budget left to answer in — it spent 6,000 tokens thinking and
		// returned nothing.
		if spent+len(hit.Passage) > readBudget && shown > 0 {
			continue
		}
		spent += len(hit.Passage)
		shown++
		section := strings.Join(hit.SectionPath, " › ")
		fmt.Fprintf(&b, "\n[chunk %d] %s", hit.ChunkIDs[0], hit.Title)
		if section != "" {
			fmt.Fprintf(&b, " — %s", section)
		}
		b.WriteString("\n")
		b.WriteString(hit.Passage)
		b.WriteString("\n")
	}
	b.WriteString("\nAnswer with a JSON array and nothing else: [{\"chunk_id\": 12, \"quote\": \"words copied from that passage\", \"note\": \"why it matters\"}]\n")
	b.WriteString("The quote must appear word for word in the passage. If nothing answers the sub-question, answer [].\n")
	return b.String()
}

func writeContext(b *strings.Builder, job store.ResearchJob, sub SubQuestion, method string, glossary map[string]string) {
	b.WriteString("\nSub-question: ")
	b.WriteString(sub.Text)
	b.WriteString("\n\nThe question: ")
	b.WriteString(job.Question)
	// Naming the work is what keeps the model from judging a passage harshly
	// for not being "about" the book: it is from the book, and that is the
	// scope the reader asked for.
	if sub.Scope != "" {
		b.WriteString("\n\nThese results are confined to the work \"")
		b.WriteString(sub.Scope)
		b.WriteString("\". A passage that states how that work argues is on point even when it does not name the work.")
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

// parseChunkIDs reads the shortlist answer. Ids the search did not return are
// ignored, so the model cannot introduce a passage.
func parseChunkIDs(raw string, visible map[int64]search.Hit) []search.Hit {
	start := strings.Index(raw, "[")
	end := strings.LastIndex(raw, "]")
	if start < 0 || end <= start {
		return nil
	}
	var ids []int64
	if err := json.Unmarshal([]byte(raw[start:end+1]), &ids); err != nil {
		return nil
	}
	out := make([]search.Hit, 0, len(ids))
	for _, id := range ids {
		if hit, ok := visible[id]; ok && len(hit.ChunkIDs) > 0 {
			out = append(out, hit)
		}
		if len(out) == maxReadPerTurn {
			break
		}
	}
	return out
}

// maxReadPerTurn bounds stage two, so one turn cannot send a whole book.
//
// Four, not eight. Stage two must send passages *whole*, because the quote check
// compares the model's quote against the stored text; eight median chunks is
// about 14,000 characters of prompt, and a real job truncated its answer at the
// output budget with that much input. The shortlist budget already shows the
// model more candidates than it can read in one turn, which is the trade worth
// making: cheap wide look, then a narrow read of the best of it.
//
// Like the candidate window this is a first estimate to be settled by
// evaluation, not a measured optimum.
const maxReadPerTurn = 4

// parseEvidence reads the model's JSON array. An answer that is not the array
// is a dropped turn, not a fatal error, because the loop is bounded anyway.
func parseEvidence(raw string) ([]evidenceItem, error) {
	start := strings.Index(raw, "[")
	end := strings.LastIndex(raw, "]")
	if start < 0 || end <= start {
		return nil, errors.New("research: no evidence array")
	}
	var items []evidenceItem
	if err := json.Unmarshal([]byte(raw[start:end+1]), &items); err != nil {
		return nil, err
	}
	out := items[:0]
	for _, item := range items {
		if item.ChunkID > 0 && strings.TrimSpace(item.Quote) != "" {
			out = append(out, item)
		}
	}
	return out, nil
}

type evidenceItem struct {
	ChunkID int64  `json:"chunk_id"`
	Quote   string `json:"quote"`
	Note    string `json:"note"`
}

// quoteIn reports whether a harvested quotation genuinely appears in its chunk.
//
// This is the check that decides whether a sub-question kept usable evidence, so a false
// negative silently discards a correct quotation and reports the question as unanswered. It
// used to compare NormalizeQuote outputs with strings.Contains, which folds case, whitespace
// and quote variants but not punctuation: a model writing "…higher unity," for a passage
// reading "…higher unity." failed, and the evidence was dropped. The loose comparison exists
// so a representation difference cannot cost a citation; it still requires every word in
// order, so it cannot accept a different sentence.
func quoteIn(quote, passage string) bool {
	return reading.QuoteAppears(quote, passage)
}

func evidenceOf(sub string, hit search.Hit, item evidenceItem) store.Evidence {
	var published *time.Time
	if !hit.PublishedAt.IsZero() {
		t := hit.PublishedAt
		published = &t
	}
	return store.Evidence{
		ChunkID: item.ChunkID, DocumentID: hit.DocumentID, SubQuestion: sub,
		Quote: item.Quote, Note: item.Note, Title: hit.Title, Kind: string(hit.Kind),
		SourceName: hit.SourceName, Authors: hit.Authors, PublishedAt: published,
		DeepLink: hit.DeepLink, SourceLink: hit.SourceLink,
		SectionPath: hit.SectionPath, Truncated: false, Locator: hit.Locator,
	}
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
