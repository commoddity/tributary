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
)

// suggestionTemperature is warmer than planning. The pool exists to be varied, and a
// near-deterministic call would produce nearly the same fifty questions on every corpus
// change — which defeats drawing three at random from a fresh pool.
const suggestionTemperature = 0.9

// NewSuggestionPool wires the pool of example questions the empty state draws from.
//
// Nil when there is no model or no corpus description: an instance that cannot generate a
// pool still opens a new chat, showing the view's fixed copy rather than an error.
func NewSuggestionPool(st *store.Store, retriever search.Retriever, chain *model.Chain, handler slog.Handler) *research.SuggestionsDeps {
	if st == nil || retriever == nil || chain == nil {
		return nil
	}
	temperature := suggestionTemperature
	return &research.SuggestionsDeps{
		Model:  model.WithSampling(chain, &temperature, nil),
		Loader: prompts.Loader{},
		Store:  st,
		Facets: func(ctx context.Context) (search.Facets, error) {
			return retriever.ListFacets(ctx)
		},
		Log: func(msg string, args ...any) {
			// The component the rest of the research log uses, so a generation failure is
			// found in the same place as a job failure.
			logx.WithComponent(handler, "research").Info(msg, args...)
		},
	}
}

// SuggestionRefresher keeps the stored pool in step with the corpus.
//
// It runs in the background because a generation call takes seconds and the empty state
// must paint immediately. Two triggers, one loop: at startup, and whenever the corpus
// fingerprint changes. The poll interval is the cost knob — every tick is one cheap
// count-and-max query on `documents`, and generation itself only happens when the value
// differs from the stored pool's.
type SuggestionRefresher struct {
	Deps *research.SuggestionsDeps
	Log  *slog.Logger
	// Every is how often the corpus is re-checked. Zero uses a minute: an import writes
	// many documents at once, and the pool being a minute stale is invisible to a reader
	// who is still signing in.
	Every time.Duration
	// Retry is how long to wait after a failed generation before trying again. Zero uses
	// five minutes, so a model outage does not become a request a second.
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

	// The first pass is immediate: on a fresh database the pool does not exist yet, and a
	// reader opening the app should not wait a full interval for examples.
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
