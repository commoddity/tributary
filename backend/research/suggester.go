package research

import (
	"context"
	"math/rand/v2"
)

// Suggester answers what one new chat should show.
//
// Separate from Service because it is a read path with no job behind it: the empty state
// needs three questions and nothing else, and giving it the whole job service would tie a
// first paint to the research engine's dependencies.
type Suggester struct {
	Store SuggestionStore
	// Rng is the random source, so a test can be deterministic. Nil uses the global one.
	Rng *rand.Rand
	// Pick is how many to show. Zero uses SuggestionPick.
	Pick int
}

// Suggestions returns the questions to show on a new chat.
//
// It reads the pool stored for the corpus as it is now. It deliberately does not generate:
// a generation call takes seconds, and the empty state must paint immediately. When the
// pool is empty — the first run, or a corpus that changed since the last generation — this
// returns nothing, and the view keeps its fixed copy until the background worker fills it.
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
	pool, err := s.Store.Suggestions(ctx, fingerprint)
	if err != nil {
		return nil, err
	}
	return PickSuggestions(pool, n, s.Rng), nil
}
