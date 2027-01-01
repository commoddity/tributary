package stack

import (
	"context"
	"log/slog"
	"time"

	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/logx"
	"github.com/commoddity/tributary/backend/model"
	"github.com/commoddity/tributary/backend/prompts"
	"github.com/commoddity/tributary/backend/research"
	"github.com/commoddity/tributary/backend/search"
	"github.com/commoddity/tributary/backend/usage"
)

// suggestionTemperature is warmer than planning. The pool exists to be varied, and a
// near-deterministic call would produce nearly the same fifty questions on every corpus
// change — which defeats drawing three at random from a fresh pool.
const suggestionTemperature = 0.9

// suggestionWorksLimit is how many works a comparison may draw its two from. Wider than a
// single prompt's worth of pairs so a 100-question pool has enough non-colliding pairs to
// draw from after the title-overlap and same-author refusals.
const suggestionWorksLimit = 200

// vocabularyCandidateLimit is how many curated terms may shape the suggestion prompt. The
// block shows three of them as illustrations; the rest only set its counts.
const vocabularyCandidateLimit = 24

func vocabularyShape(ctx context.Context, st *store.Store) ([]store.VocabularyCandidate, error) {
	doc, err := st.ListVocabulary(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]store.VocabularyCandidate, 0, len(doc.Terms))
	for _, t := range doc.Terms {
		if len(out) >= vocabularyCandidateLimit {
			break
		}
		out = append(out, store.VocabularyCandidate{Slug: t.Slug, Term: t.Term, Kind: t.Kind, Senses: t.Senses})
	}
	return out, nil
}

// NewSuggestionPool wires the pool of example questions the empty state draws from.
//
// A nil limiter leaves generation unmetered, which only a test or an unconfigured instance
// does: production passes the same limiter the request path uses, so the pool is charged
// against the instance cap.
func NewSuggestionPool(st *store.Store, retriever search.Retriever, chain *model.Chain, limiter *usage.Limiter, handler slog.Handler) *research.SuggestionsDeps {
	if st == nil || retriever == nil || chain == nil {
		return nil
	}
	temperature := suggestionTemperature
	log := func(msg string, args ...any) {
		logx.WithComponent(handler, "research").Info(msg, args...)
	}
	generator := suggestionGenerator(chain, limiter, &temperature, log)
	return &research.SuggestionsDeps{
		Model:  generator,
		Loader: prompts.Loader{},
		Store:  st,
		Facets: func(ctx context.Context) (search.Facets, error) {
			return retriever.ListFacets(ctx)
		},
		Works: func(ctx context.Context) ([]search.Work, error) {
			source, ok := retriever.(search.WorkSource)
			if !ok {
				return nil, nil
			}
			return source.Works(ctx, suggestionWorksLimit)
		},
		Search: func(ctx context.Context, req search.SearchRequest) (search.SearchResponse, error) {
			return retriever.Search(ctx, req)
		},
		Vocabulary: func(ctx context.Context) ([]store.VocabularyCandidate, error) {
			return vocabularyShape(ctx, st)
		},
		Log: log,
	}
}

func suggestionGenerator(chain *model.Chain, limiter *usage.Limiter, temperature *float64, log func(msg string, args ...any)) model.Model {
	sampled := model.WithSampling(chain, temperature, nil)
	if limiter == nil {
		return sampled
	}
	return meteredModel{inner: sampled, limiter: limiter, log: log}
}

// SuggestionRefresher keeps the stored pool in step with the corpus.
type SuggestionRefresher struct {
	Deps  *research.SuggestionsDeps
	Log   *slog.Logger
	Every time.Duration
	Retry time.Duration
}

// Run refreshes until ctx is done.
//
// A failure is logged and retried on the slower `Retry` interval; it never stops the loop,
// because the pool is an enhancement and the product must keep working without it.
func (r SuggestionRefresher) Run(ctx context.Context) {
	if r.Deps == nil {
		return
	}
	every := r.Every
	if every <= 0 {
		every = time.Minute
	}
	retry := r.Retry
	if retry <= 0 {
		retry = 5 * time.Minute
	}
	log := r.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}

	wait := func(d time.Duration) bool {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(d):
			return true
		}
	}

	for {
		_, err := research.EnsurePool(ctx, *r.Deps)
		next := every
		if err != nil {
			log.Warn("suggestions_refresh", "outcome", "failed", "error", err.Error())
			next = retry
		}
		if !wait(next) {
			return
		}
	}
}
