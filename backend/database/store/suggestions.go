package store

import (
	"context"
	"fmt"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// Suggestion is one example question, and the works a comparison's question names.
//
// Works is empty for a survey or a timeline. The click prefills the picker from them.
type Suggestion struct {
	Question string
	Works    []string
}

// CorpusFingerprint is a value that changes when the corpus does.
func (s *Store) CorpusFingerprint(ctx context.Context) (string, error) {
	fingerprint, err := db.New(s.pool).CorpusFingerprint(ctx)
	if err != nil {
		return "", fmt.Errorf("store: corpus fingerprint: %w", err)
	}
	return fingerprint, nil
}

// ReplaceSuggestions writes one method's whole pool for a corpus fingerprint.
//
// It drops a pool stored against another corpus on the same pass, and leaves this corpus's
// other methods alone so a missing method is filled without regenerating the rest.
func (s *Store) ReplaceSuggestions(ctx context.Context, fingerprint, method string, questions []Suggestion) error {
	return s.WithinTx(ctx, func(q db.Querier) error {
		if err := q.DeleteStaleResearchSuggestions(ctx, fingerprint); err != nil {
			return fmt.Errorf("store: drop stale suggestions: %w", err)
		}
		if err := q.DeleteResearchSuggestions(ctx, db.DeleteResearchSuggestionsParams{
			Fingerprint: fingerprint, Method: method,
		}); err != nil {
			return fmt.Errorf("store: drop suggestions for %s: %w", method, err)
		}
		for _, question := range questions {
			if err := q.InsertResearchSuggestion(ctx, db.InsertResearchSuggestionParams{
				Question:    question.Question,
				Fingerprint: fingerprint,
				Method:      method,
				Works:       nonNilStrings(question.Works),
			}); err != nil {
				return fmt.Errorf("store: insert suggestion: %w", err)
			}
		}
		return nil
	})
}

// Suggestions returns every pool stored for a fingerprint, keyed by method.
//
// An empty map is not an error: it is the state before the first generation, and the caller
// treats a missing method as one to generate.
func (s *Store) Suggestions(ctx context.Context, fingerprint string) (map[string][]Suggestion, error) {
	rows, err := db.New(s.pool).ListResearchSuggestions(ctx, fingerprint)
	if err != nil {
		return nil, fmt.Errorf("store: list suggestions: %w", err)
	}
	out := make(map[string][]Suggestion, 3)
	for _, row := range rows {
		out[row.Method] = append(out[row.Method], Suggestion{
			Question: row.Question,
			Works:    row.Works,
		})
	}
	return out, nil
}
