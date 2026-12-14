package research

import (
	"context"

	"github.com/commoddity/tributary/backend/database/store"
)

// Suggester answers what one new chat should show.
//
// It reads and never generates: a first paint must not wait for a model.
type Suggester struct {
	Store SuggestionStore
}

// Suggestions returns every method's pool for the corpus as it is now.
func (s *Suggester) Suggestions(ctx context.Context) (map[string][]store.Suggestion, error) {
	if s.Store == nil {
		return nil, nil
	}
	fingerprint, err := s.Store.CorpusFingerprint(ctx)
	if err != nil {
		return nil, err
	}
	return s.Store.Suggestions(ctx, fingerprint)
}
