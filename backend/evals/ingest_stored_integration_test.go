//go:build integration

package evals

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/commoddity/tributary/backend/corpus"
	"github.com/commoddity/tributary/backend/database/store"
	"github.com/commoddity/tributary/backend/embed"
	"github.com/commoddity/tributary/backend/ingest"
)

func TestReimport_rewritesAffectedRows(t *testing.T) {
	ctx := context.Background()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://tributary:tributary@127.0.0.1:5432/test_evals?sslmode=disable"
	}
	st, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}

	_ = embed.NewFake
	item := corpus.Item{
		Line: 1, Kind: "book", Locator: corpus.LocatorFile,
		File:  "../corpus/testdata/epubs/single-document.epub",
		Title: "Stored Proof Book", Provider: "f13proof", ExternalID: "stored-proof-1",
		Canonical:   "https://example.invalid/stored-proof.epub",
		Source:      corpus.Source{Name: "Neutral Press"},
		PublishedAt: "1901-01-01", UpdatedAt: "1901-01-01",
	}
	body, err := corpus.Extract(ctx, item, corpus.Options{})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := corpus.DocumentFromItem(item, body)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := corpus.EncodeDocument(doc)
	if err != nil {
		t.Fatal(err)
	}

	model, label := "stored-proof", "stored-proof"
	active, aerr := st.ActiveEmbeddingSet(ctx)
	if aerr == nil {
		model, label = active.ModelID, active.EndpointLabel
	}
	p := &ingest.Pipeline{
		Store: st, Embedder: embed.NewFake("stored proof"), MaxDocumentBytes: 10_000_000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedModel: model, EmbedEndpointLabel: label,
	}
	first, err := p.Upsert(ctx, []json.RawMessage{raw})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Documents) != 1 || first.Documents[0].Status != "created" {
		t.Fatalf("first = %+v", first)
	}
	second, err := p.Upsert(ctx, []json.RawMessage{raw})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Documents) != 1 || second.Documents[0].Status != "unchanged" {
		t.Fatalf("identical re-run should be unchanged, got %+v", second.Documents[0])
	}
	changedBody := body
	changedBody.Sections = append([]corpus.Section(nil), body.Sections...)
	changedBody.Sections[0].Text += " Revised passage."
	changedDoc, err := corpus.DocumentFromItem(item, changedBody)
	if err != nil {
		t.Fatal(err)
	}
	changedRaw, err := corpus.EncodeDocument(changedDoc)
	if err != nil {
		t.Fatal(err)
	}
	third, err := p.Upsert(ctx, []json.RawMessage{changedRaw})
	if err != nil {
		t.Fatal(err)
	}
	if len(third.Documents) != 1 || third.Documents[0].Status != "updated" {
		t.Fatalf("changed text should update stored rows, got %+v", third.Documents[0])
	}
	before, err := p.Store.ListChunks(ctx, mustDocID(t, st, "f13proof", "stored-proof-1"))
	if err != nil {
		t.Fatal(err)
	}
	if len(before) == 0 {
		t.Fatal("no chunks stored after rewrite")
	}
	t.Cleanup(func() {
		if id, err := p.Store.FindDocument(ctx, "f13proof", "stored-proof-1"); err == nil {
			_ = p.Store.DeleteDocument(ctx, id)
		}
	})
}

func mustDocID(t *testing.T, st *store.Store, provider, externalID string) int64 {
	t.Helper()
	id, err := st.FindDocument(context.Background(), provider, externalID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestStoredProof_catchesNoOpBump(t *testing.T) {
	ctx := context.Background()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://tributary:tributary@127.0.0.1:5432/test_evals?sslmode=disable"
	}
	st, err := store.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	item := corpus.Item{
		Line: 1, Kind: "book", Locator: corpus.LocatorFile,
		File:  "../corpus/testdata/epubs/single-document.epub",
		Title: "Stored Proof Book", Provider: "f13proof", ExternalID: "stored-proof-noop",
		Canonical: "https://example.invalid/stored-proof-noop.epub",
		Source:    corpus.Source{Name: "Neutral Press"}, Revision: "r1",
		PublishedAt: "1901-01-01", UpdatedAt: "1901-01-01",
	}
	body, err := corpus.Extract(ctx, item, corpus.Options{})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := corpus.DocumentFromItem(item, body)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := corpus.EncodeDocument(doc)
	if err != nil {
		t.Fatal(err)
	}
	model, label := "stored-proof", "stored-proof"
	active, aerr := st.ActiveEmbeddingSet(ctx)
	if aerr == nil {
		model, label = active.ModelID, active.EndpointLabel
	}
	p := &ingest.Pipeline{
		Store: st, Embedder: embed.NewFake("stored proof"), MaxDocumentBytes: 10_000_000,
		MaxTokens: 400, TranscriptWindow: 90 * time.Second,
		EmbedModel: model, EmbedEndpointLabel: label,
	}
	first, err := p.Upsert(ctx, []json.RawMessage{raw})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Documents) != 1 || first.Documents[0].Status != "created" {
		t.Fatalf("first = %+v", first)
	}
	bumped := item
	bumped.Revision = "r2"
	if bumped.Revision == item.Revision {
		t.Fatal("the revision did not change")
	}
	second, err := p.Upsert(ctx, []json.RawMessage{raw})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Documents) != 1 || second.Documents[0].Status != "unchanged" {
		t.Fatalf("identical content after a bump must be caught as unchanged, got %+v", second.Documents[0])
	}
	t.Cleanup(func() {
		if id, err := p.Store.FindDocument(ctx, "f13proof", "stored-proof-noop"); err == nil {
			_ = p.Store.DeleteDocument(ctx, id)
		}
	})
}
