package research

import (
	"context"
	"math/rand/v2"
)

// Suggester answers what one new chat should show.
type Suggester struct {
	Store SuggestionStore
	// Rng is the random source, so a test can be deterministic. Nil uses the global one.
	Rng *rand.Rand
	// Pick is how many to show. Zero uses SuggestionPick.
	Pick int
}

// Suggestions returns the questions to show on a new chat.
func (s *Suggester) Suggestions(ctx context.Context) ([]string, error) {
	n := s.Pick
	if n <= 0 {
		n = SuggestionPick
	}
	if s.Store == nil {
		return nil, nil
	}
	fingerprint, err := s.Store.CorpusFingerprint(ctx)
	if err != nil {
		return nil, err
	}
	pools, err := s.Store.Suggestions(ctx, fingerprint)
	if err != nil {
		return nil, err
	}
	pool := make([]string, 0, len(pools[methodLiteratureReview]))
	for _, suggestion := range pools[methodLiteratureReview] {
		pool = append(pool, suggestion.Question)
	}
	return PickSuggestions(pool, n, s.Rng), nil
}
