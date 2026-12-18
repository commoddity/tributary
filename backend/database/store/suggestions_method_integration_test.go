//go:build integration

package store

import (
	"context"
	"testing"
)

func TestSuggestionMethodRejectsAMethodTheCheckDoesNotName(t *testing.T) {
	ctx := t.Context()
	t.Cleanup(func() {
		if _, err := testStore.pool.Exec(context.Background(), "DELETE FROM research_suggestions WHERE fingerprint = $1", "fingerprint-check"); err != nil {
			t.Errorf("discard suggestions: %v", err)
		}
	})

	_, err := testStore.pool.Exec(ctx,
		"INSERT INTO research_suggestions (question, fingerprint, method) VALUES ($1, $2, $3)",
		"An operator method's question?", "fingerprint-check", "an-operator-method")
	if err == nil {
		t.Fatal("a method the CHECK does not name was stored")
	}

	for _, method := range []string{"literature-review", "compare-sources", "build-a-timeline", "simple-retrieval"} {
		if _, err := testStore.pool.Exec(ctx,
			"INSERT INTO research_suggestions (question, fingerprint, method) VALUES ($1, $2, $3)",
			"A shipped method's question?", "fingerprint-check", method); err != nil {
			t.Fatalf("%s was refused: %v", method, err)
		}
	}
}
