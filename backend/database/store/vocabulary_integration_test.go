//go:build integration

package store

import (
	"context"
	"testing"
)

func cleanupVocabulary(t *testing.T, ctx context.Context) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = testStore.pool.Exec(ctx, "DELETE FROM vocabulary_terms WHERE slug LIKE 'it-vocab-%'")
	})
}

func TestVocabularyImportIsIdempotentAndMatchesBySense(t *testing.T) {
	ctx := t.Context()
	cleanupVocabulary(t, ctx)

	doc := VocabularyDocument{
		Terms: []VocabularyTerm{
			{
				Slug: "it-vocab-zephyr", Term: "itvocabzephyr", Kind: "concept",
				Senses: []VocabularySense{
					{Label: "gentle breeze", Gloss: "mild wind", Sense: "a mild westward wind", Period: "ancient"},
					{Label: "swift wind", Gloss: "strong gust", Sense: "a strong cold crosswind", Disambiguation: "not the mild sense"},
				},
			},
			{
				Slug: "it-vocab-halcyon", Term: "itvocabhalcyon", Kind: "period",
				Senses: []VocabularySense{{Label: "calm age", Gloss: "quiet era", Sense: "a calm interval"}},
			},
		},
		Relations: []VocabularyRelation{
			{From: "it-vocab-zephyr", Predicate: "mediates", To: "it-vocab-halcyon", Why: "the wind marks the quiet era"},
		},
	}
	first, err := testStore.ImportVocabulary(ctx, doc)
	if err != nil {
		t.Fatalf("import vocabulary: %v", err)
	}
	if first.Terms != 2 || first.Relations != 1 {
		t.Fatalf("first import = %+v, want 2 terms and 1 relation", first)
	}

	doc2 := doc
	doc2.Terms[0].Senses = doc2.Terms[0].Senses[:1]
	second, err := testStore.ImportVocabulary(ctx, doc2)
	if err != nil {
		t.Fatalf("re-import vocabulary: %v", err)
	}
	if second.Terms != 2 {
		t.Fatalf("second import = %+v", second)
	}

	listed, err := testStore.ListVocabulary(ctx)
	if err != nil {
		t.Fatalf("list vocabulary: %v", err)
	}
	senses := 0
	for _, term := range listed.Terms {
		if term.Slug == "it-vocab-zephyr" {
			senses = len(term.Senses)
		}
	}
	if senses != 1 {
		t.Fatalf("zephyr senses = %d after re-import, want 1", senses)
	}

	matched, err := testStore.MatchVocabulary(ctx, "What did itvocabzephyr mean in its sense?", 5)
	if err != nil {
		t.Fatalf("match vocabulary: %v", err)
	}
	if len(matched) == 0 {
		t.Fatal("no vocabulary candidate matched the question")
	}
	found := false
	for _, c := range matched {
		if c.Slug == "it-vocab-zephyr" {
			found = true
		}
	}
	if !found {
		t.Fatalf("zephyr not in candidates: %+v", matched)
	}

	if _, err := testStore.MatchVocabulary(ctx, "", 5); err != nil {
		t.Fatalf("empty question: %v", err)
	}
}

func TestVocabularyMatchIsBounded(t *testing.T) {
	ctx := t.Context()
	cleanupVocabulary(t, ctx)
	terms := make([]VocabularyTerm, 0, 8)
	for i := 0; i < 8; i++ {
		terms = append(terms, VocabularyTerm{
			Slug: "it-vocab-" + string(rune('a'+i)), Term: "itvocabshared", Kind: "concept",
			Senses: []VocabularySense{{Label: "one", Gloss: "g", Sense: "itvocabshared sense"}},
		})
	}
	if _, err := testStore.ImportVocabulary(ctx, VocabularyDocument{Terms: terms}); err != nil {
		t.Fatalf("import: %v", err)
	}
	matched, err := testStore.MatchVocabulary(ctx, "itvocabshared", 3)
	if err != nil {
		t.Fatalf("match: %v", err)
	}
	if len(matched) > 3 {
		t.Fatalf("matched %d candidates, want at most 3", len(matched))
	}
}
