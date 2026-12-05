package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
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

// harvestPromptFile is the system prompt for one sub-agent.
const harvestPromptFile = "research_harvest.prompt"

// HarvestConfig bounds one run.
type HarvestConfig struct {
	MaxToolCalls int
	MaxCalls     int
	Concurrency  int
}

// DefaultHarvest bounds a run that was not configured.
func DefaultHarvest() HarvestConfig {
	return HarvestConfig{MaxToolCalls: 8, MaxCalls: 500, Concurrency: 3}
}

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
	Gaps   []string
	Config HarvestConfig
	Log    *slog.Logger
	// Emit receives progress for the SSE stream. Nil is fine.
	Emit func(event string, detail map[string]any)
}

// TargetedHarvest runs only the gaps a self-review listed. It reuses the
// evidence table, so a chunk already kept is updated rather than duplicated.
func TargetedHarvest(ctx context.Context, job store.ResearchJob, plan Plan, gaps []string, d HarvestDeps) (int, error) {
	d.Gaps = gaps
	return Harvest(ctx, job, plan, d)
}

// Harvest runs one bounded search loop per sub-question and stores what each
// sub-agent kept. A sub-question a previous run finished is skipped, so a
// restart resumes rather than repeating.
func Harvest(ctx context.Context, job store.ResearchJob, plan Plan, d HarvestDeps) (int, error) {
	if d.Retriever == nil || d.Model == nil || d.Store == nil {
		return 0, errors.New("research: harvest is not configured")
	}
	cfg := d.Config
	if cfg.MaxToolCalls <= 0 {
		cfg = DefaultHarvest()
	}
	done := map[string]bool{}
	harvests, err := d.Store.FinishedHarvests(ctx, job.ID)
	if err != nil {
		return 0, err
	}
	for _, id := range harvests {
		done[id] = true
	}
	methodBody, glossary := "", map[string]string{}
	if d.Method != nil {
		methodBody, glossary = d.Method(plan.Method)
	}
	subs := plan.SubQuestions
	if len(d.Gaps) > 0 {
		subs = make([]SubQuestion, 0, len(d.Gaps))
		for i, gap := range d.Gaps {
			subs = append(subs, SubQuestion{ID: fmt.Sprintf("gap-%d", i+1), Text: gap, Queries: []string{gap}})
		}
	}

	g, gctx := errgroup.WithContext(ctx)
	if cfg.Concurrency > 0 {
		g.SetLimit(cfg.Concurrency)
	}
	for _, sub := range subs {
		if done[sub.ID] {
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
			if d.Log != nil {
				d.Log.Info("research_harvest", "outcome", "sub_question", "job_id", job.ID.String(),
					"sub_question", sub.ID, "kept", kept, "dropped", dropped)
			}
			if d.Emit != nil {
				d.Emit("progress", map[string]any{
					"job_id": job.ID.String(), "sub_question": sub.ID, "kept": kept, "dropped": dropped,
				})
			}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return 0, err
	}
	return d.Store.CountEvidence(ctx, job.ID)
}

// harvestOne is the bounded loop. The model asks for a search, gets a short
// ranked list, and answers with the passages it keeps.
func harvestOne(ctx context.Context, job store.ResearchJob, plan Plan, sub SubQuestion, method string, glossary map[string]string, d HarvestDeps, cfg HarvestConfig) (int, int, error) {
	prompt, err := d.Loader.Text(harvestPromptFile)
	if err != nil {
		return 0, 0, err
	}
	calls := 0
	var kept, dropped int
	visible := map[int64]search.Hit{}
	var transcript strings.Builder
	transcript.WriteString(prompt)
	transcript.WriteString("\n\nSub-question: ")
	transcript.WriteString(sub.Text)
	transcript.WriteString("\n\nThe question: ")
	transcript.WriteString(job.Question)
	if method != "" {
		transcript.WriteString("\n\nMethod:\n")
		transcript.WriteString(method)
	}
	if len(glossary) > 0 {
		transcript.WriteString("\n\nTerms, in the sense this method uses:\n")
		terms := make([]string, 0, len(glossary))
		for term := range glossary {
			terms = append(terms, term)
		}
		slices.Sort(terms)
		for _, term := range terms {
			fmt.Fprintf(&transcript, "- %s: %s\n", term, glossary[term])
		}
	}

	for calls < cfg.MaxToolCalls {
		calls++
		// Each turn lets the model ask for one more search or declare the
		// passages it keeps. A turn that keeps evidence ends the loop.
		query := sub.Queries[0]
		if calls > 1 && len(sub.Queries) >= calls {
			query = sub.Queries[calls-1]
		}
		resp, gerr := d.Retriever.Search(ctx, search.SearchRequest{Query: query, Limit: 5})
		if gerr != nil {
			return kept, dropped, gerr
		}
		for _, hit := range resp.Hits {
			if len(hit.ChunkIDs) > 0 {
				visible[hit.ChunkIDs[0]] = hit
			}
		}
		transcript.WriteString("\n\nSearch results for ")
		transcript.WriteString(query)
		transcript.WriteString(":\n")
		for _, hit := range resp.Hits {
			if len(hit.ChunkIDs) == 0 {
				continue
			}
			fmt.Fprintf(&transcript, "- chunk %d: %s\n", hit.ChunkIDs[0], clip(hit.Passage, 400))
		}
		answer, gerr := d.Model.Generate(ctx, model.GenerateRequest{
			Messages:  []model.Message{{Role: "user", Content: transcript.String()}},
			MaxTokens: 800,
			Role:      model.RoleUtility,
		})
		if gerr != nil {
			return kept, dropped, gerr
		}
		items, perr := parseEvidence(answer.Text)
		if perr != nil {
			dropped++
			continue
		}
		if len(items) == 0 {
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
		// The first turn that keeps evidence ends this sub-question.
		if kept > 0 {
			return kept, dropped, nil
		}
	}
	return kept, dropped, nil
}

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
