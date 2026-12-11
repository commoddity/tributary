package store

import (
	"context"
	"fmt"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// CorpusFingerprint is a value that changes when the corpus does.
//
// The count and the newest update together, because either alone has a blind spot: a count
// misses an edit in place, and the newest update misses a deletion. One text value, so a
// caller can store and compare it without decoding a timestamp.
func (s *Store) CorpusFingerprint(ctx context.Context) (string, error) {
	fingerprint, err := db.New(s.pool).CorpusFingerprint(ctx)
	if err != nil {
		return "", fmt.Errorf("store: corpus fingerprint: %w", err)
	}
	return fingerprint, nil
}

// ReplaceSuggestions writes a whole pool for one corpus fingerprint.
//
// It replaces rather than appends, and in one transaction: a pool is generated as a batch
// and is meaningless half-written, and rows from an older fingerprint would otherwise
// accumulate for ever. `DeleteResearchSuggestions` drops every other fingerprint, so the
// table holds exactly one pool.
func (s *Store) ReplaceSuggestions(ctx context.Context, fingerprint string, questions []string) error {
	return s.WithinTx(ctx, func(q db.Querier) error {
		if err := q.DeleteResearchSuggestions(ctx, fingerprint); err != nil {
			return fmt.Errorf("store: drop stale suggestions: %w", err)
		}
		for _, question := range questions {
			if err := q.InsertResearchSuggestion(ctx, db.InsertResearchSuggestionParams{
				Question: question, Fingerprint: fingerprint,
			}); err != nil {
				return fmt.Errorf("store: insert suggestion: %w", err)
			}
		}
		return nil
	})
}

// Suggestions returns the pool stored for a fingerprint, which may be empty.
//
// An empty list is not an error: it is the state before the first generation, and the
// caller treats it as "generate one".
func (s *Store) Suggestions(ctx context.Context, fingerprint string) ([]string, error) {
	rows, err := db.New(s.pool).ListResearchSuggestions(ctx, fingerprint)
	if err != nil {
		return nil, fmt.Errorf("store: list suggestions: %w", err)
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.Question)
	}
	return out, nil
}
