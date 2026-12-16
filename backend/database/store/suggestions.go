package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/commoddity/tributary/backend/database/sqlc"
)

// SuggestionWork is one work a comparison pairs, with the credits the card needs to
// caption it: a title alone cannot say who wrote it or when.
type SuggestionWork struct {
	Title   string   `json:"title"`
	Authors []string `json:"authors"`
	Year    int      `json:"year"`
	Kind    string   `json:"kind"`
}

// Suggestion is one example question, and the works a comparison's question pairs.
//
// Works and Claim are empty for a survey or a timeline. Claim is the shared subject both
// works address, which proves the question belongs to its pair.
type Suggestion struct {
	Question string
	Claim    string
	Works    []SuggestionWork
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
				Claim:       claimOf(question.Claim),
				Fingerprint: fingerprint,
				Method:      method,
				Works:       nonNilStrings(workTitles(question.Works)),
			}); err != nil {
				return fmt.Errorf("store: insert suggestion: %w", err)
			}
		}
		return nil
	})
}

func claimOf(claim string) pgtype.Text {
	trimmed := strings.TrimSpace(claim)
	return pgtype.Text{String: trimmed, Valid: trimmed != ""}
}

func workTitles(works []SuggestionWork) []string {
	out := make([]string, 0, len(works))
	for _, work := range works {
		if work.Title != "" {
			out = append(out, work.Title)
		}
	}
	return out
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
		works, err := decodeSuggestionWorks(row.Works)
		if err != nil {
			return nil, fmt.Errorf("store: suggestion works: %w", err)
		}
		out[row.Method] = append(out[row.Method], Suggestion{
			Question: row.Question,
			Claim:    row.Claim,
			Works:    works,
		})
	}
	return out, nil
}

func decodeSuggestionWorks(raw string) ([]SuggestionWork, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var works []SuggestionWork
	if err := json.Unmarshal([]byte(raw), &works); err != nil {
		return nil, fmt.Errorf("store: decode works: %w", err)
	}
	return works, nil
}
