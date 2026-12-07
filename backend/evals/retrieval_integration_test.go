//go:build integration

package evals

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/search"
)

// TestRetrievalScoringOverSeededDocuments proves the whole retrieval path against
// a real database and a real search pipeline: gold resolves from provider and
// external id to a document, a seeded passage is actually retrieved, and the
// score reflects it.
//
// It seeds its own documents. Asserting against whatever happens to be ingested
// would pass silently on a machine without that data and would make the repo
// depend on a corpus it does not own.
func TestRetrievalScoringOverSeededDocuments(t *testing.T) {
	ctx := context.Background()
	st := openEvalDB(t)

	// The distinctive phrase is what makes this a retrieval test rather than a
	// claim about the corpus: the query contains it, and only one seeded document
	// does.
	const (
		provider = "eval-seed"
		// Both bodies clear chunk.MinProseChars: the query-time prose rule drops a
		// short chunk as a label rather than a passage, so a fixture below 120
		// characters is legitimately excluded and would make this test assert
		// against filtering rather than retrieval.
		wantedText = "The harbour tariff on copper shipments reshaped the provincial trade, and the ledger of every bonded warehouse in the district was rewritten to record it against the new schedule."
		noiseText  = "An unrelated passage about municipal drainage, the repair of roads after the spring floods, and the ordinary business of a district office in that season."
	)
	wantedID := seedEvalDoc(t, st, provider, "wanted", "Copper and the Harbour Tariff", wantedText)
	seedEvalDoc(t, st, provider, "noise", "Drainage and Roads", noiseText)

	// The fake embedder gives deterministic vectors, so the vector arm of the
	// search returns something without a paid call. The BM25 arm does the work.
	fake := embed.NewFake("eval integration")
	svc := search.New(st, fake, nil, search.Settings{
		BM25Limit: 50, VectorLimit: 50, RRFK: 60, Keep: DeepestCutoff(), MaxPerDocument: 3, MaxPerSource: 4,
		// A zero MaxQueryBytes rejects every query as too long, which reads as a
		// retrieval failure rather than a misconfigured service.
		MaxQueryBytes: 2000,
	})

	run := NewRetrievalRunner(RetrievalOptions{
		Set: Set{Name: "seeded", Questions: []Question{{
			ID: "q1", Kind: KindLookup, Class: ClassWorkInCorpus,
			Question: "What did the harbour tariff on copper shipments do?",
			Gold:     []GoldItem{{Provider: provider, ExternalID: "wanted"}},
			Notes:    "It must describe the effect on provincial trade.",
		}}},
		Retriever: svc,
		// Confine the search to the seeded provider. Without this the run measures
		// the operator's whole corpus, and a two-document fixture cannot outrank
		// thousands of real passages -- which would make this test a claim about
		// what happens to be ingested rather than about the scoring path.
		Filters: search.SearchRequest{Provider: provider},
		Resolve: func(ctx context.Context, keys []string) (map[string]DocumentRef, error) {
			out := make(map[string]DocumentRef, len(keys))
			for _, key := range keys {
				out[key] = DocumentRef{DocumentID: wantedID, Provider: provider, ExternalID: "wanted"}
			}
			return out, nil
		},
	})
	report, err := run.Run(ctx)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if report.Scores.ScoredCount != 1 {
		t.Fatalf("scored = %d, want 1", report.Scores.ScoredCount)
	}
	// The seed is distinctive enough that the gold document must be found.
	if report.Scores.Recall[5] != 1 {
		t.Fatalf("recall@5 = %v, want 1: the seeded passage was not retrieved", report.Scores.Recall[5])
	}
	if report.Scores.MRR != 1 {
		t.Fatalf("mrr = %v, want 1: the gold document should rank first", report.Scores.MRR)
	}
}

// openEvalDB opens the local database the integration suite uses.
func openEvalDB(t *testing.T) *store.Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://tributary:tributary@127.0.0.1:5432/test_evals?sslmode=disable"
	}
	st, err := store.Open(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return st
}

// seedEvalDoc creates one document with a single chunk and removes it afterwards.
func seedEvalDoc(t *testing.T, st *store.Store, provider, externalID, title, body string) int64 {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().Format("150405.000000000")
	doc := contract.Document{
		Provider:    provider,
		ExternalID:  externalID,
		Title:       title,
		Kind:        contract.KindArticle,
		Authors:     []string{"A. Writer"},
		Source:      contract.Source{ID: "src-" + suffix, Name: "Example Source", URL: "https://example.com/"},
		PublishedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		Sections: []contract.Section{{
			Path: []string{"Intro"}, Title: "Intro", Text: body, StartChar: 0, EndChar: len([]rune(body)),
		}},
	}
	sum := sha256.Sum256([]byte(body))
	zero, end := 0, len([]rune(body))
	id, err := st.CreateDocument(ctx, store.NewDocument{
		Doc: doc,
		Chunks: []chunk.Chunk{{
			Ordinal: 0, Header: "article | " + title, Text: body,
			SearchText:     "article | " + title + "\n" + body,
			TokenCount:     12,
			ContentHash:    hex.EncodeToString(sum[:]),
			ChunkerVersion: chunk.Version,
			SectionPath:    []string{"Intro"},
			SectionIndex:   &zero,
			StartChar:      &zero,
			EndChar:        &end,
		}},
	})
	if err != nil {
		t.Fatalf("seed %q: %v", title, err)
	}
	t.Cleanup(func() {
		// Children first: documents and sources reference the provider row.
		ctx := context.Background()
		for _, stmt := range []string{
			"DELETE FROM documents WHERE provider_id = (SELECT id FROM providers WHERE slug = $1)",
			"DELETE FROM sources WHERE provider_id = (SELECT id FROM providers WHERE slug = $1)",
			"DELETE FROM providers WHERE slug = $1",
		} {
			if _, err := st.ExecForTest(ctx, stmt, provider); err != nil {
				t.Errorf("discard provider %s: %v", provider, err)
			}
		}
	})
	return id
}
