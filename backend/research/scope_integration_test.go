//go:build integration

package research

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/chunk"
	"github.com/commoddity/tributary/backend/contract"
	"github.com/commoddity/tributary/backend/database/store"
)

// TestResolvingAPlanScopesEveryNamedWork covers the bug this file exists for: a
// plan naming two works was scoped to one, so the report cited a single source
// while the card had promised two.
//
// It creates its own documents. The earlier version asserted against titles in the
// ingested corpus and skipped when they were absent, which is a real problem twice
// over: the test passed silently on a machine without that dataset, and the repo
// depended on what happened to be in a database. Code here must be agnostic to
// ingested content; a test is code.
func TestResolvingAPlanScopesEveryNamedWork(t *testing.T) {
	ctx := context.Background()
	st := openResearchDB(t)

	const (
		first  = "Coastal Trade and Uneven Growth"
		second = "Collected Essays on Development"
	)
	seedTestDocument(t, st, first)
	seedTestDocument(t, st, second)

	plan := Plan{Concepts: []Concept{
		{ID: "c1", Term: first, Kind: "work"},
		{ID: "c2", Term: second, Kind: "work"},
		{ID: "c3", Term: "resource extraction", Kind: "concept"},
	}}
	var resolver titleResolver = st
	scope := (&Service{}).resolveScope(ctx, resolver, plan)
	if scope == nil {
		t.Fatal("a plan naming two works was not scoped")
	}
	if len(scope.DocumentIDs) != 2 {
		t.Fatalf("scoped to %v, want both works", scope.DocumentIDs)
	}
	for _, title := range []string{first, second} {
		if !contains(scope.Titles, title) {
			t.Fatalf("scope titles = %v, missing %q", scope.Titles, title)
		}
	}
	// The ids must be the stored documents, not zeroes: the search filters on them.
	for _, id := range scope.DocumentIDs {
		if id <= 0 {
			t.Fatalf("scope ids = %v, want real document ids", scope.DocumentIDs)
		}
	}
}

// TestOneHeldWorkIsNotScoped checks the floor against the real store: a plan whose
// only held work is one book stays corpus-wide, because confining a question to a
// single book is how a reader asking about several got a report on one.
func TestOneHeldWorkIsNotScoped(t *testing.T) {
	ctx := context.Background()
	st := openResearchDB(t)

	const held = "A Single Work on Trade"
	seedTestDocument(t, st, held)

	plan := Plan{Concepts: []Concept{
		{ID: "c1", Term: held, Kind: "work"},
		{ID: "c2", Term: "A Work This Corpus Does Not Hold", Kind: "work"},
	}}
	if scope := (&Service{}).resolveScope(ctx, st, plan); scope != nil {
		t.Fatalf("scoped to %v with only one work held", scope.DocumentIDs)
	}
}

// seedTestDocument creates one article whose title is the given work title, with a
// unique external id so repeated runs cannot collide.
//
// It goes through CreateDocument, the same path ingest uses, so the row it makes
// is the row the resolver will find.
func seedTestDocument(t *testing.T, st *store.Store, title string) {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().Format("150405.000000000")
	provider := "research-scope-" + suffix
	body := "A passage about trade, growth and the terms on which they meet."
	doc := contract.Document{
		Provider:    provider,
		ExternalID:  "doc-" + suffix,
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
	// A section chunk carries its own offsets and a real sha256: the schema
	// constrains both, and a bare hash string fails the check rather than the
	// assertion under test.
	sum := sha256.Sum256([]byte(body))
	zero, end := 0, len([]rune(body))
	if _, err := st.CreateDocument(ctx, store.NewDocument{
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
	}); err != nil {
		t.Fatalf("seed %q: %v", title, err)
	}
	t.Cleanup(func() {
		// Children first: documents and sources reference the provider row, and a
		// bare provider delete fails the foreign key rather than cleaning up.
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
}
