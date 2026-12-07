// Retrieval scoring: run every question's query through the search pipeline and
// score the ranked documents against gold. No answer is generated and no judgment
// is asked for, so the only cost is the retriever's own (query embedding, and a
// rerank if one is configured).
package evals

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"path/filepath"
	"sort"
	"strings"

	"github.com/commoddity/tributary/backend/search"
)

// DocumentRef is a resolved gold document: what the search returns (a document
// id) tied back to what the set wrote (a provider and external id).
type DocumentRef struct {
	DocumentID int64
	Provider   string
	ExternalID string
	// Title and Kind name the document, so a report can say which document a
	// ranking picked. A bare id leaves a failing run undiagnosable: "recall 0.33"
	// cannot be acted on, while "the top five were three chunks of one work and two
	// of an adjacent one" can.
	Title string
	Kind  string
}

// Resolver maps the gold keys a set names to the database's document ids.
//
// It is an interface rather than a store call so the retrieval loop stays pure
// and testable without a database, and so a later baseline adapter can resolve
// against a different corpus.
type Resolver func(ctx context.Context, keys []string) (map[string]DocumentRef, error)

// RetrievalOptions describes one retrieval-only run.
type RetrievalOptions struct {
	Set       Set
	Retriever search.Retriever
	Resolve   Resolver
	Log       *slog.Logger
	// Limit is how many results each query asks for. It must be at least the
	// deepest cutoff, or recall@20 reports the configured keep rather than
	// retrieval. Zero selects the deepest cutoff.
	Limit int
	// Filters narrows every query in the run, so a run can be confined to a slice
	// of the corpus. Zero value means the whole corpus.
	Filters search.SearchRequest
	// Name looks up one document's display fields. Optional; when set, a hit
	// outside the gold set is named in the report instead of appearing as a bare id,
	// which is what makes a failing ranking diagnosable.
	Name func(ctx context.Context, documentID int64) (DocumentRef, bool)
}

// RetrievalReport is the result of scoring retrieval alone.
type RetrievalReport struct {
	Set string `json:"set"`
	// Scores is the aggregate and its breakdowns.
	Scores *Scores `json:"scores"`
	// NotScoredIDs names the questions excluded, so a partial run is visible.
	NotScoredIDs []string `json:"not_scored_ids,omitempty"`
	// Questions holds each question's own result, in set order.
	Questions []RetrievalQuestion `json:"questions"`
}

// RetrievalQuestion is one question's retrieval record.
type RetrievalQuestion struct {
	ID     string      `json:"id"`
	Kind   Kind        `json:"kind"`
	Class  Class       `json:"class"`
	Scored bool        `json:"scored"`
	Query  string      `json:"query"`
	Ranked []Retrieved `json:"ranked,omitempty"`
	Gold   []GoldItem  `json:"gold,omitempty"`
	// Failure records why a question could not be scored, which keeps a missing
	// question from looking like a zero.
	Failure string `json:"failure,omitempty"`
}

// RetrievalRunner scores retrieval for a set.
type RetrievalRunner struct {
	opts RetrievalOptions
}

// NewRetrievalRunner returns a runner over one set.
func NewRetrievalRunner(opts RetrievalOptions) *RetrievalRunner {
	if opts.Limit < DeepestCutoff() {
		opts.Limit = DeepestCutoff()
	}
	return &RetrievalRunner{opts: opts}
}

// Run scores retrieval for every question that has something to find.
func (r *RetrievalRunner) Run(ctx context.Context) (*RetrievalReport, error) {
	report := &RetrievalReport{Set: r.opts.Set.Name}
	ranked := make(map[string][]Retrieved, len(r.opts.Set.Questions))
	for _, q := range r.opts.Set.Questions {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		rec := RetrievalQuestion{ID: q.ID, Kind: q.Kind, Class: q.Class, Query: q.Question, Gold: q.Gold}
		if !q.Answerable() || len(q.Gold) == 0 {
			report.NotScoredIDs = append(report.NotScoredIDs, q.ID)
			report.Questions = append(report.Questions, rec)
			continue
		}
		refs, err := r.resolve(ctx, q)
		if err != nil {
			rec.Failure = err.Error()
			report.NotScoredIDs = append(report.NotScoredIDs, q.ID)
			report.Questions = append(report.Questions, rec)
			continue
		}
		items, err := r.retrieve(ctx, q.Question, refs)
		if err != nil {
			rec.Failure = err.Error()
			report.NotScoredIDs = append(report.NotScoredIDs, q.ID)
			report.Questions = append(report.Questions, rec)
			continue
		}
		rec.Scored = true
		rec.Ranked = items
		ranked[q.ID] = items
		report.Questions = append(report.Questions, rec)
	}
	report.Scores = ScoreQuestions(r.opts.Set.Questions, ranked)
	// The score already knew which questions it excluded; reuse its count rather
	// than maintaining two tallies that can disagree.
	sort.Strings(report.NotScoredIDs)
	return report, nil
}

// resolve turns a question's gold keys into document ids.
func (r *RetrievalRunner) resolve(ctx context.Context, q Question) (map[string]DocumentRef, error) {
	if r.opts.Resolve == nil {
		return nil, fmt.Errorf("evals: retrieval scoring needs a document resolver")
	}
	keys := make([]string, 0, len(q.Gold))
	for _, g := range q.Gold {
		keys = append(keys, DocumentKey(g.Provider, g.ExternalID))
	}
	refs, err := r.opts.Resolve(ctx, keys)
	if err != nil {
		return nil, fmt.Errorf("evals: resolve gold: %w", err)
	}
	return refs, nil
}

// retrieve runs one query and maps the hits to the metric view.
//
// ProseOnly is set because an index or contents section names every term a
// question could contain and answers none of them, which flatters recall for
// exactly the term-heavy questions a reader asks.
func (r *RetrievalRunner) retrieve(ctx context.Context, question string, refs map[string]DocumentRef) ([]Retrieved, error) {
	req := r.opts.Filters
	req.Query = question
	req.Limit = r.opts.Limit
	req.ProseOnly = true
	resp, err := r.opts.Retriever.Search(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("evals: search: %w", err)
	}
	out := make([]Retrieved, 0, len(resp.Hits))
	byID := make(map[int64]DocumentRef, len(refs))
	for _, ref := range refs {
		byID[ref.DocumentID] = ref
	}
	for _, h := range resp.Hits {
		// DocumentID is the only field that identifies a hit. Hit.Provider echoes
		// the request's provider filter and Hit.Source is a source slug, so
		// neither names the gold item this hit belongs to.
		item := Retrieved{DocumentID: h.DocumentID, Title: h.Title, Kind: string(h.Kind)}
		if r.opts.Name != nil {
			if named, ok := r.opts.Name(ctx, h.DocumentID); ok {
				item.Title = named.Title
				item.Kind = named.Kind
			}
		}
		if ref, ok := byID[h.DocumentID]; ok {
			item.Provider = ref.Provider
			item.ExternalID = ref.ExternalID
			item.Title = ref.Title
			item.Kind = ref.Kind
		}
		ordinal := h.Ordinal
		item.ChunkOrdinal = &ordinal
		out = append(out, item)
	}
	return out, nil
}

// DocumentKey is the lookup key for a gold item.
func DocumentKey(provider, externalID string) string {
	return strings.TrimSpace(provider) + "/" + strings.TrimSpace(externalID)
}

// DeepestCutoff is the deepest recall depth the report shows. A retrieval request
// must ask for at least this many results, or recall@20 reports the configured
// keep instead of retrieval.
func DeepestCutoff() int {
	max := 0
	for _, k := range Cutoffs {
		if k > max {
			max = k
		}
	}
	return max
}

// HashFilePath identifies a set by content-free path hash, so a report can name
// which set it measured without recording where a private set lives.
func HashFilePath(path string) string {
	sum := sha256.Sum256([]byte(filepath.Clean(path)))
	return hex.EncodeToString(sum[:8])
}
