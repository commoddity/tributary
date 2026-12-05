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

	"github.com/commoddity/tributary/internal/chat"
	"github.com/commoddity/tributary/internal/model"
	"github.com/commoddity/tributary/internal/prompts"
	"github.com/commoddity/tributary/internal/search"
	"github.com/commoddity/tributary/internal/store"
)

// EvidenceStore is the persistence a harvest needs.
type EvidenceStore interface {
	SaveEvidence(ctx context.Context, jobID uuid.UUID, e store.Evidence) error
	FinishHarvest(ctx context.Context, jobID uuid.UUID, subQuestion string, kept, dropped int) error
	FinishedHarvests(ctx context.Context, jobID uuid.UUID) ([]string, error)
	CountEvidence(ctx context.Context, jobID uuid.UUID) (int, error)
	ListEvidence(ctx context.Context, jobID uuid.UUID) ([]store.EvidenceRow, error)
}

// SubQuestionScope confines a sub-question's searches to one document.
type SubQuestionScope struct {
	// Title is the work as the question named it, shown to the model so it
	// knows which text it is reading.
	Title      string
	DocumentID int64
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
	return HarvestConfig{MaxToolCalls: 3, MaxCalls: 40, Concurrency: 3, WallTime: 4 * time.Minute}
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
			scoped[i].Scope = d.Scope.Title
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
				return herr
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
	return out, nil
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
	// The sub-question is confined to the work the question named, when the
	// corpus holds it. See HarvestDeps.Scope.
	var scopeIDs []int64
	if d.Scope != nil && d.Scope.DocumentID > 0 {
		scopeIDs = []int64{d.Scope.DocumentID}
	}

	for call := 0; call < cfg.MaxToolCalls; call++ {
		if ctx.Err() != nil {
			// The wall-time cap closed the step. Keep what was found.
			return kept, dropped, nil
		}
		query := sub.Queries[0]
		if call > 0 && len(sub.Queries) > call {
			query = sub.Queries[call]
		}
		resp, gerr := d.Retriever.Search(ctx, search.SearchRequest{
			Query: query, Limit: harvestCandidates, SkipRerank: d.SkipRerank,
			DocumentIDs: scopeIDs,
		})
		if gerr != nil {
			return kept, dropped, gerr
		}
		// A scoped search that finds nothing is not the end of the search: the
		// reader's question may be about how the work is discussed, which lives
		// outside it. Fall back to the corpus once, so scoping sharpens the
		// search without capping what can be found.
		if len(resp.Hits) == 0 && len(scopeIDs) > 0 {
			resp, gerr = d.Retriever.Search(ctx, search.SearchRequest{
				Query: query, Limit: harvestCandidates, SkipRerank: d.SkipRerank,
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

		// Stage one: which of these are worth reading in full?
		shortlist := shortlistPrompt(prompt, job, sub, method, glossary, query, resp.Hits)
		choice, gerr := d.Model.Generate(ctx, model.GenerateRequest{
			Messages:  []model.Message{{Role: "user", Content: shortlist}},
			MaxTokens: 400,
			Role:      model.RoleUtility,
			// The whole answer is a list of ids, or `[]` for nothing.
			AllowShort: true,
		})
		if gerr != nil {
			return kept, dropped, gerr
		}
		wanted := parseChunkIDs(choice.Text, visible)
		if len(wanted) == 0 {
			// Nothing looked worth reading. Ask with the next query rather than
			// re-reading the same result set.
			continue
		}

		// Stage two: read those passages and quote them.
		readPrompt := readPrompt(prompt, job, sub, method, glossary, wanted)
		answer, gerr := d.Model.Generate(ctx, model.GenerateRequest{
			Messages:  []model.Message{{Role: "user", Content: readPrompt}},
			MaxTokens: 2000,
			Role:      model.RoleUtility,
			// `[]` is a valid answer meaning the passages do not bear on the
			// sub-question, and the parser checks the shape.
			AllowShort: true,
		})
		if gerr != nil {
			return kept, dropped, gerr
		}
		items, perr := parseEvidence(answer.Text)
		if perr != nil {
			dropped++
			continue
		}
		for _, item := range items {
			hit, ok := visible[item.ChunkID]
			if !ok || !quoteIn(item.Quote, hit.Passage) {
				dropped++
				continue
			}
			if err := d.Store.SaveEvidence(ctx, job.ID, evidenceOf(sub.ID, hit, item)); err != nil {
				return kept, dropped, err
			}
			kept++
		}
	}
	return kept, dropped, nil
}

// harvestCandidates is how many ranked passages one search shows the model.
const harvestCandidates = 6

// shortlistPrompt lists the candidates by title and section so the model
// chooses what to read, instead of quoting from a clip it cannot see.
func shortlistPrompt(base string, job store.ResearchJob, sub SubQuestion, method string, glossary map[string]string, query string, hits []search.Hit) string {
	var b strings.Builder
	b.WriteString(base)
	b.WriteString("\n\nStage 1 of 2: choose passages worth reading.\n")
	writeContext(&b, job, sub, method, glossary)
	fmt.Fprintf(&b, "\nSearch results for %q:\n", query)
	for _, hit := range hits {
		if len(hit.ChunkIDs) == 0 {
			continue
		}
		section := strings.Join(hit.SectionPath, " › ")
		fmt.Fprintf(&b, "- chunk %d: %s", hit.ChunkIDs[0], hit.Title)
		if section != "" {
			fmt.Fprintf(&b, " — %s", section)
		}
		b.WriteString("\n  ")
		b.WriteString(clip(hit.Passage, 240))
		b.WriteString("\n")
	}
	b.WriteString("\nAnswer with the chunk ids worth reading in full, as a JSON array of numbers, and nothing else. Example: [12, 15]\n")
	b.WriteString("Choose at most 4. Choose only passages that bear on the sub-question. If none do, answer [].\n")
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
	for _, hit := range hits {
		if len(hit.ChunkIDs) == 0 {
			continue
		}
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

func quoteIn(quote, passage string) bool {
	q := chat.NormalizeQuote(quote)
	if q == "" {
		return false
	}
	return strings.Contains(chat.NormalizeQuote(passage), q)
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
